package marketplace

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
)

const catalogMatchCandidateLimit = 100

var githubRepositoryHint = regexp.MustCompile(`(?i)https://github\.com/([a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?)/([a-z0-9_.-]{1,100})`)

type catalogSkillStager interface {
	Stage(context.Context, CatalogItem, string) (ResolvedSkill, string, error)
}

type VerifiedCatalogMatcher struct {
	search      func(context.Context, string) ([]CatalogItem, error)
	stager      catalogSkillStager
	stagingRoot string
}

type catalogCandidateVerification struct {
	match        appskills.CatalogMatch
	contentMatch bool
	directHint   bool
}

type catalogInputVerification struct {
	candidates         map[string]catalogCandidateVerification
	failedRepositories map[string]struct{}
	directHints        map[string]struct{}
}

func NewVerifiedCatalogMatcher(
	catalog *SkillsShAdapter,
	stager catalogSkillStager,
	stagingRoot string,
) *VerifiedCatalogMatcher {
	matcher := &VerifiedCatalogMatcher{stager: stager, stagingRoot: stagingRoot}
	if catalog != nil {
		matcher.search = func(ctx context.Context, name string) ([]CatalogItem, error) {
			return catalog.searchCandidates(ctx, name, catalogMatchCandidateLimit)
		}
	}
	return matcher
}

func (matcher *VerifiedCatalogMatcher) Match(
	ctx context.Context,
	inputs []appskills.CatalogMatchInput,
) (map[string]appskills.CatalogMatch, error) {
	matches := make(map[string]appskills.CatalogMatch)
	if matcher == nil || matcher.search == nil || matcher.stager == nil || strings.TrimSpace(matcher.stagingRoot) == "" {
		return matches, nil
	}
	ctx = newRepositorySyncSessionContext(ctx)
	verifiedByInput := make(map[string]catalogInputVerification, len(inputs))
	anchoredRepositories := map[string]struct{}{}
	for _, input := range inputs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		verified, err := matcher.verifyCandidates(ctx, input)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			continue
		}
		verifiedByInput[input.ID] = verified
		for repository, candidate := range verified.candidates {
			if candidate.contentMatch || candidate.directHint {
				anchoredRepositories[repository] = struct{}{}
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, input := range inputs {
		verification := verifiedByInput[input.ID]
		direct := selectCatalogCandidate(verification.candidates, func(candidate catalogCandidateVerification) bool {
			return candidate.directHint
		})
		if direct != nil && !setsIntersect(verification.failedRepositories, verification.directHints) {
			matches[input.ID] = catalogCandidateMatch(*direct)
			continue
		}
		if setsIntersect(verification.failedRepositories, anchoredRepositories) {
			continue
		}
		anchored := selectCatalogCandidate(verification.candidates, func(candidate catalogCandidateVerification) bool {
			_, ok := anchoredRepositories[strings.ToLower(candidate.match.RepositoryLabel)]
			return ok
		})
		if anchored != nil {
			matches[input.ID] = catalogCandidateMatch(*anchored)
		}
	}
	return matches, nil
}

func (matcher *VerifiedCatalogMatcher) verifyCandidates(
	ctx context.Context,
	input appskills.CatalogMatchInput,
) (catalogInputVerification, error) {
	verification := catalogInputVerification{
		candidates:         map[string]catalogCandidateVerification{},
		failedRepositories: map[string]struct{}{},
		directHints:        map[string]struct{}{},
	}
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.ContentHash) == "" {
		return verification, nil
	}
	items, err := matcher.search(ctx, input.Name)
	if err != nil {
		return catalogInputVerification{}, err
	}
	hints := repositoryHints(catalogMatchText(input))
	verification.directHints = hints
	items = exactCatalogCandidates(input, items, hints)
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return catalogInputVerification{}, err
		}
		repository, repositoryOK := normalizeGitHubRepository(item.Repository)
		key := strings.ToLower(repository)
		resolved, stagedPath, stageErr := matcher.stager.Stage(ctx, item, matcher.stagingRoot)
		if stagedPath != "" {
			defer os.RemoveAll(stagedPath)
		}
		if stageErr != nil {
			if errors.Is(stageErr, context.Canceled) || errors.Is(stageErr, context.DeadlineExceeded) {
				return catalogInputVerification{}, stageErr
			}
			if repositoryOK {
				verification.failedRepositories[key] = struct{}{}
			}
			continue
		}
		parsed := appskills.ParseSkillDirectory(stagedPath)
		if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 ||
			!strings.EqualFold(strings.TrimSpace(parsed.Name), strings.TrimSpace(input.Name)) {
			continue
		}
		revision := strings.TrimSpace(resolved.Revision)
		sourcePath := strings.TrimSpace(strings.ReplaceAll(resolved.SourcePath, `\`, "/"))
		if !repositoryOK || !validRevision(revision) || sourcePath == "" {
			continue
		}
		verification.candidates[key] = catalogCandidateVerification{
			match: appskills.CatalogMatch{
				RepositoryID:    "github:" + repository,
				RepositoryLabel: repository,
				RepositoryURL:   "https://github.com/" + repository,
				Revision:        revision,
				SourcePath:      sourcePath,
				SourceURL:       "https://github.com/" + repository + "/tree/" + revision + "/" + sourcePath,
			},
			contentMatch: parsed.ContentHash == input.ContentHash,
			directHint:   hasRepositoryHint(hints, key),
		}
	}
	return verification, nil
}

func exactCatalogCandidates(
	input appskills.CatalogMatchInput,
	items []CatalogItem,
	hints map[string]struct{},
) []CatalogItem {
	byRepository := make(map[string]CatalogItem)
	for _, item := range items {
		if !strings.EqualFold(strings.TrimSpace(item.SkillID), strings.TrimSpace(input.Name)) {
			continue
		}
		repository, ok := normalizeGitHubRepository(item.Repository)
		if !ok {
			continue
		}
		item.Repository = repository
		byRepository[strings.ToLower(repository)] = item
	}
	for repository := range hints {
		if _, exists := byRepository[repository]; exists {
			continue
		}
		byRepository[repository] = CatalogItem{Repository: repository, SkillID: input.Name}
	}
	result := make([]CatalogItem, 0, len(byRepository))
	for _, item := range byRepository {
		result = append(result, item)
	}
	return result
}

func selectCatalogCandidate(
	candidates map[string]catalogCandidateVerification,
	include func(catalogCandidateVerification) bool,
) *catalogCandidateVerification {
	var selected *catalogCandidateVerification
	for _, candidate := range candidates {
		if !include(candidate) {
			continue
		}
		if selected != nil {
			return nil
		}
		copy := candidate
		selected = &copy
	}
	return selected
}

func catalogCandidateMatch(candidate catalogCandidateVerification) appskills.CatalogMatch {
	if candidate.contentMatch {
		return candidate.match
	}
	return appskills.CatalogMatch{
		RepositoryID: candidate.match.RepositoryID, RepositoryLabel: candidate.match.RepositoryLabel,
		RepositoryURL: candidate.match.RepositoryURL,
	}
}

func hasRepositoryHint(hints map[string]struct{}, repository string) bool {
	_, ok := hints[strings.ToLower(repository)]
	return ok
}

func setsIntersect(left, right map[string]struct{}) bool {
	for value := range left {
		if _, ok := right[value]; ok {
			return true
		}
	}
	return false
}

func catalogMatchText(input appskills.CatalogMatchInput) string {
	const maxBytes = 2 << 20
	parts := []string{input.DocumentRaw}
	remaining := int64(maxBytes - len(input.DocumentRaw))
	if strings.TrimSpace(input.RootPath) == "" || remaining <= 0 {
		return input.DocumentRaw
	}
	_ = filepath.WalkDir(input.RootPath, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || remaining <= 0 || entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		content, _ := io.ReadAll(io.LimitReader(file, min(remaining, 512<<10)))
		_ = file.Close()
		remaining -= int64(len(content))
		parts = append(parts, string(content))
		return nil
	})
	return strings.Join(parts, "\n")
}

func repositoryHints(text string) map[string]struct{} {
	hints := map[string]struct{}{}
	for _, match := range githubRepositoryHint.FindAllStringSubmatch(text, -1) {
		repository, ok := normalizeGitHubRepository(match[1] + "/" + strings.TrimSuffix(match[2], ".git"))
		if ok {
			hints[strings.ToLower(repository)] = struct{}{}
		}
	}
	return hints
}
