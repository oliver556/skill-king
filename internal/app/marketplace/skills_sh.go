package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultSkillsShBaseURL = "https://skills.sh"

const skillsShPopularSnapshotTTL = time.Hour

var (
	githubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)
	githubRepoPattern  = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
	githubSourceLink   = regexp.MustCompile(`https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/(?:tree|blob)/[^\s"'<>\\]+`)
)

type SkillsShAdapter struct {
	client            *http.Client
	baseURL           string
	now               func() time.Time
	popularMu         sync.Mutex
	popularSnapshot   []CatalogItem
	popularSnapshotAt time.Time
}

type skillsShPayloadItem struct {
	Source      string          `json:"source"`
	SkillID     string          `json:"skillId"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Installs    json.RawMessage `json:"installs"`
}

type skillsShDetailMetadata struct {
	Type        string `json:"@type"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Interaction struct {
		UserInteractionCount int64 `json:"userInteractionCount"`
	} `json:"interactionStatistic"`
}

func NewSkillsShAdapter(client *http.Client, baseURL string) *SkillsShAdapter {
	if client == nil {
		client = http.DefaultClient
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultSkillsShBaseURL
	}
	return &SkillsShAdapter{client: client, baseURL: baseURL, now: time.Now}
}

func (a *SkillsShAdapter) Popular(ctx context.Context, request PageRequest) (CatalogPage, error) {
	request = normalizePageRequest(request)
	items, err := a.popularItems(ctx)
	if err != nil {
		return CatalogPage{}, err
	}
	page := a.page(items, request, false)
	a.hydrateDescriptions(ctx, &page)
	return page, nil
}

func (a *SkillsShAdapter) popularItems(ctx context.Context) ([]CatalogItem, error) {
	a.popularMu.Lock()
	defer a.popularMu.Unlock()
	now := a.now().UTC()
	if len(a.popularSnapshot) > 0 && now.Sub(a.popularSnapshotAt) >= 0 && now.Sub(a.popularSnapshotAt) < skillsShPopularSnapshotTTL {
		return a.popularSnapshot, nil
	}
	body, err := a.get(ctx, "/", "load skills.sh popular catalog")
	if err != nil {
		return nil, err
	}
	items, err := parseSkillsShHomepage(body)
	if err != nil {
		return nil, &UpstreamError{Operation: "parse skills.sh popular catalog", URL: a.baseURL, Err: err}
	}
	a.popularSnapshot = a.normalizeCatalogURLs(items)
	a.popularSnapshotAt = now
	return a.popularSnapshot, nil
}

func (a *SkillsShAdapter) Search(ctx context.Context, query string, request PageRequest) (CatalogPage, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < 2 {
		return CatalogPage{}, fmt.Errorf("enter at least 2 characters to search skills.sh")
	}
	request = normalizePageRequest(request)
	fetchLimit := request.Offset + request.Limit
	items, err := a.searchCandidates(ctx, query, fetchLimit)
	if err != nil {
		return CatalogPage{}, err
	}
	page := a.page(items, request, len(items) >= fetchLimit)
	a.hydrateDescriptions(ctx, &page)
	return page, nil
}

func (a *SkillsShAdapter) searchCandidates(ctx context.Context, query string, limit int) ([]CatalogItem, error) {
	values := url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}
	body, err := a.get(ctx, "/api/search?"+values.Encode(), "search skills.sh")
	if err != nil {
		return nil, err
	}
	var payload struct {
		Skills json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, &UpstreamError{Operation: "parse skills.sh search", URL: a.baseURL, Err: err}
	}
	var rawItems []skillsShPayloadItem
	if len(payload.Skills) == 0 || json.Unmarshal(payload.Skills, &rawItems) != nil {
		return nil, &UpstreamError{Operation: "parse skills.sh search", URL: a.baseURL, Err: fmt.Errorf("skills must be an array")}
	}
	return a.normalizeCatalogURLs(normalizeSkillsShItems(rawItems)), nil
}

func (a *SkillsShAdapter) hydrateDescriptions(ctx context.Context, page *CatalogPage) {
	const maxConcurrent = 6
	semaphore := make(chan struct{}, maxConcurrent)
	var group sync.WaitGroup
	for index := range page.Items {
		if page.Items[index].Description != "" {
			continue
		}
		page.Items[index].Description = "Skill from " + page.Items[index].Repository + "."
		group.Add(1)
		go func(index int) {
			defer group.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			path := "/" + page.Items[index].Repository + "/" + url.PathEscape(page.Items[index].SkillID)
			body, err := a.get(ctx, path, "load skills.sh Skill metadata")
			if err != nil {
				return
			}
			if description := parseSkillsShDescription(body); description != "" {
				page.Items[index].Description = description
			}
		}(index)
	}
	group.Wait()
}

func parseSkillsShDescription(document []byte) string {
	return parseSkillsShDetailMetadata(document).Description
}

func parseSkillsShDetailMetadata(document []byte) skillsShDetailMetadata {
	const opening = `<script type="application/ld+json">`
	remaining := string(document)
	for {
		start := strings.Index(remaining, opening)
		if start < 0 {
			return skillsShDetailMetadata{}
		}
		remaining = remaining[start+len(opening):]
		end := strings.Index(remaining, "</script>")
		if end < 0 {
			return skillsShDetailMetadata{}
		}
		var metadata skillsShDetailMetadata
		if json.Unmarshal([]byte(remaining[:end]), &metadata) == nil &&
			metadata.Type == "SoftwareApplication" {
			metadata.Name = strings.TrimSpace(html.UnescapeString(metadata.Name))
			metadata.Description = strings.TrimSpace(html.UnescapeString(metadata.Description))
			return metadata
		}
		remaining = remaining[end+len("</script>"):]
	}
}

func (a *SkillsShAdapter) FindItem(ctx context.Context, itemID string) (CatalogItem, error) {
	const prefix = "skillssh:"
	if !strings.HasPrefix(itemID, prefix) {
		return CatalogItem{}, ErrMarketplaceItemNotFound
	}
	value := strings.TrimPrefix(itemID, prefix)
	separator := strings.LastIndex(value, ":")
	if separator <= 0 || separator == len(value)-1 {
		return CatalogItem{}, ErrMarketplaceItemNotFound
	}
	repository, ok := normalizeGitHubRepository(value[:separator])
	skillID := value[separator+1:]
	if !ok || strings.ContainsAny(skillID, "/\\") {
		return CatalogItem{}, ErrMarketplaceItemNotFound
	}
	detailPath := "/" + repository + "/" + url.PathEscape(skillID)
	body, err := a.get(ctx, detailPath, "load skills.sh Skill source metadata")
	if err != nil {
		var upstream *UpstreamError
		if AsUpstreamError(err, &upstream) && upstream.StatusCode == http.StatusNotFound {
			return CatalogItem{}, ErrMarketplaceItemNotFound
		}
		return CatalogItem{}, err
	}
	metadata := parseSkillsShDetailMetadata(body)
	name := metadata.Name
	if name == "" {
		name = skillID
	}
	return CatalogItem{
		ID: itemID, Name: name, Description: metadata.Description,
		Repository: repository, RepositoryURL: "https://github.com/" + repository,
		SkillID: skillID, CatalogURL: a.baseURL + detailPath, CatalogSource: "skills.sh",
		Installs: max(metadata.Interaction.UserInteractionCount, 0), TrustLevel: TrustIndexed,
		ResolutionStatus: ResolutionUnresolved, ScanStatus: ScanNotScanned,
		SourcePathHint: parseSkillsShSourcePath(body, repository, skillID),
	}, nil
}

func parseSkillsShSourcePath(document []byte, repository, skillID string) string {
	treePaths := map[string]struct{}{}
	blobPaths := map[string]struct{}{}
	for _, rawLink := range githubSourceLink.FindAllString(html.UnescapeString(string(document)), -1) {
		parsed, err := url.Parse(rawLink)
		if err != nil {
			continue
		}
		segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(segments) < 6 || !strings.EqualFold(segments[0]+"/"+segments[1], repository) {
			continue
		}
		mode := segments[2]
		sourceSegments := segments[4:]
		candidate := ""
		switch mode {
		case "tree":
			candidate = strings.Join(sourceSegments, "/")
		case "blob":
			for index := len(sourceSegments) - 2; index >= 0; index-- {
				if sourceSegments[index] == skillID {
					candidate = strings.Join(sourceSegments[:index+1], "/")
					break
				}
			}
		}
		if !validSkillsShSourcePath(candidate, skillID) {
			continue
		}
		if mode == "tree" {
			treePaths[candidate] = struct{}{}
		} else {
			blobPaths[candidate] = struct{}{}
		}
	}
	if candidate, ok := onlySourcePath(treePaths); ok {
		return candidate
	}
	if len(treePaths) != 0 {
		return ""
	}
	candidate, _ := onlySourcePath(blobPaths)
	return candidate
}

func validSkillsShSourcePath(candidate, skillID string) bool {
	if candidate == "" || strings.HasPrefix(candidate, "/") || path.Clean(candidate) != candidate {
		return false
	}
	for _, segment := range strings.Split(candidate, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return path.Base(candidate) == skillID
}

func onlySourcePath(paths map[string]struct{}) (string, bool) {
	if len(paths) != 1 {
		return "", false
	}
	for candidate := range paths {
		return candidate, true
	}
	return "", false
}

func (a *SkillsShAdapter) page(items []CatalogItem, request PageRequest, maybeMore bool) CatalogPage {
	start := min(request.Offset, len(items))
	end := min(start+request.Limit, len(items))
	hasMore := end < len(items) || maybeMore
	var nextOffset *int
	if hasMore && end > start {
		next := end
		nextOffset = &next
	}
	pageItems := append([]CatalogItem(nil), items[start:end]...)
	return CatalogPage{
		Items: pageItems, NextOffset: nextOffset, HasMore: hasMore,
		FetchedAt: a.now().UTC(), CacheStatus: CacheFresh,
	}
}

func (a *SkillsShAdapter) get(ctx context.Context, path, operation string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json, text/html;q=0.9")
	request.Header.Set("User-Agent", "skill-king/0.1")
	response, err := a.client.Do(request)
	if err != nil {
		return nil, &UpstreamError{Operation: operation, URL: request.URL.String(), Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, &UpstreamError{Operation: operation, URL: request.URL.String(), StatusCode: response.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return nil, &UpstreamError{Operation: operation, URL: request.URL.String(), Err: err}
	}
	return body, nil
}

func parseSkillsShHomepage(document []byte) ([]CatalogItem, error) {
	text := string(document)
	marker := strings.Index(text, "initialSkills")
	if marker < 0 {
		return nil, fmt.Errorf("initialSkills payload missing")
	}
	start := strings.Index(text[marker:], "[")
	if start < 0 {
		return nil, fmt.Errorf("initialSkills array missing")
	}
	start += marker
	raw, err := extractJSONArray(text[start:])
	if err != nil {
		return nil, err
	}
	var items []skillsShPayloadItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		decoded, decodeErr := strconv.Unquote(`"` + raw + `"`)
		if decodeErr != nil || json.Unmarshal([]byte(decoded), &items) != nil {
			return nil, fmt.Errorf("decode initialSkills: %w", err)
		}
	}
	return normalizeSkillsShItems(items), nil
}

func extractJSONArray(input string) (string, error) {
	depth := 0
	for index, char := range input {
		switch char {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return input[:index+1], nil
			}
		}
	}
	return "", fmt.Errorf("unterminated initialSkills array")
}

func normalizeSkillsShItems(rawItems []skillsShPayloadItem) []CatalogItem {
	items := make([]CatalogItem, 0, len(rawItems))
	for _, raw := range rawItems {
		repository, ok := normalizeGitHubRepository(raw.Source)
		skillID := strings.TrimSpace(raw.SkillID)
		if !ok || skillID == "" || strings.ContainsAny(skillID, "/\\") {
			continue
		}
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			name = skillID
		}
		items = append(items, CatalogItem{
			ID: "skillssh:" + repository + ":" + skillID, Name: name,
			Description: strings.TrimSpace(raw.Description), Repository: repository,
			RepositoryURL: "https://github.com/" + repository, SkillID: skillID,
			CatalogURL:    defaultSkillsShBaseURL + "/" + repository + "/" + url.PathEscape(skillID),
			CatalogSource: "skills.sh", Installs: parseInstallCount(raw.Installs),
			TrustLevel: TrustIndexed, ResolutionStatus: ResolutionUnresolved, ScanStatus: ScanNotScanned,
		})
	}
	return items
}

func (a *SkillsShAdapter) normalizeCatalogURLs(items []CatalogItem) []CatalogItem {
	for index := range items {
		items[index].CatalogURL = a.baseURL + "/" + items[index].Repository + "/" + url.PathEscape(items[index].SkillID)
	}
	return items
}

func normalizeGitHubRepository(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if strings.Count(value, "/") != 1 {
		return "", false
	}
	owner, repository, _ := strings.Cut(value, "/")
	if !githubOwnerPattern.MatchString(owner) || !githubRepoPattern.MatchString(repository) || strings.HasPrefix(repository, ".") {
		return "", false
	}
	return owner + "/" + repository, true
}

func parseInstallCount(raw json.RawMessage) int64 {
	var number int64
	if json.Unmarshal(raw, &number) == nil {
		return max(number, 0)
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		parsed, _ := strconv.ParseInt(text, 10, 64)
		return max(parsed, 0)
	}
	return 0
}
