package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultSkillsShBaseURL = "https://skills.sh"

var (
	githubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)
	githubRepoPattern  = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
)

type SkillsShAdapter struct {
	client  *http.Client
	baseURL string
	now     func() time.Time
}

type skillsShPayloadItem struct {
	Source      string          `json:"source"`
	SkillID     string          `json:"skillId"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Installs    json.RawMessage `json:"installs"`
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
	body, err := a.get(ctx, "/", "load skills.sh popular catalog")
	if err != nil {
		return CatalogPage{}, err
	}
	items, err := parseSkillsShHomepage(body)
	if err != nil {
		return CatalogPage{}, &UpstreamError{Operation: "parse skills.sh popular catalog", URL: a.baseURL, Err: err}
	}
	page := a.page(a.normalizeCatalogURLs(items), request, false)
	a.hydrateDescriptions(ctx, &page)
	return page, nil
}

func (a *SkillsShAdapter) Search(ctx context.Context, query string, request PageRequest) (CatalogPage, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < 2 {
		return CatalogPage{}, fmt.Errorf("enter at least 2 characters to search skills.sh")
	}
	request = normalizePageRequest(request)
	fetchLimit := request.Offset + request.Limit
	values := url.Values{"q": {query}, "limit": {strconv.Itoa(fetchLimit)}}
	body, err := a.get(ctx, "/api/search?"+values.Encode(), "search skills.sh")
	if err != nil {
		return CatalogPage{}, err
	}
	var payload struct {
		Skills json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return CatalogPage{}, &UpstreamError{Operation: "parse skills.sh search", URL: a.baseURL, Err: err}
	}
	var rawItems []skillsShPayloadItem
	if len(payload.Skills) == 0 || json.Unmarshal(payload.Skills, &rawItems) != nil {
		return CatalogPage{}, &UpstreamError{Operation: "parse skills.sh search", URL: a.baseURL, Err: fmt.Errorf("skills must be an array")}
	}
	page := a.page(a.normalizeCatalogURLs(normalizeSkillsShItems(rawItems)), request, len(rawItems) >= fetchLimit)
	a.hydrateDescriptions(ctx, &page)
	return page, nil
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
	const opening = `<script type="application/ld+json">`
	remaining := string(document)
	for {
		start := strings.Index(remaining, opening)
		if start < 0 {
			return ""
		}
		remaining = remaining[start+len(opening):]
		end := strings.Index(remaining, "</script>")
		if end < 0 {
			return ""
		}
		var metadata struct {
			Type        string `json:"@type"`
			Description string `json:"description"`
		}
		if json.Unmarshal([]byte(remaining[:end]), &metadata) == nil &&
			metadata.Type == "SoftwareApplication" {
			return strings.TrimSpace(html.UnescapeString(metadata.Description))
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
	page, err := a.Search(ctx, skillID, PageRequest{Limit: 60})
	if err != nil {
		return CatalogItem{}, err
	}
	for _, item := range page.Items {
		if item.Repository == repository && item.SkillID == skillID {
			return item, nil
		}
	}
	return CatalogItem{}, ErrMarketplaceItemNotFound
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
	return CatalogPage{
		Items: items[start:end], NextOffset: nextOffset, HasMore: hasMore,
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
