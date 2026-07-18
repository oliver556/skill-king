package marketplace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
)

type catalogMatchStageResult struct {
	resolved ResolvedSkill
	path     string
	err      error
}

type catalogMatchStager struct {
	results map[string]catalogMatchStageResult
}

func (stager catalogMatchStager) Stage(
	_ context.Context,
	item CatalogItem,
	_ string,
) (ResolvedSkill, string, error) {
	result := stager.results[item.Repository+":"+item.SkillID]
	return result.resolved, result.path, result.err
}

func TestVerifiedCatalogMatcherRejectsHighCoverageMirrorWithoutContentMatch(t *testing.T) {
	local := writeCatalogMatchSkill(t, "brainstorming", "original")
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{"brainstorming": {
			{Repository: "api/git", SkillID: "brainstorming"},
			{Repository: "obra/superpowers", SkillID: "brainstorming"},
		}},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"api/git:brainstorming":          stagedCatalogMatchSkill(t, "brainstorming", "mirror changed"),
			"obra/superpowers:brainstorming": stagedCatalogMatchSkill(t, "brainstorming", "original"),
		}},
	)

	matches, err := matcher.Match(context.Background(), []appskills.CatalogMatchInput{{
		ID: "brainstorming", Name: "brainstorming", ContentHash: appskills.ParseSkillDirectory(local).ContentHash,
	}})
	if err != nil {
		t.Fatal(err)
	}
	match, ok := matches["brainstorming"]
	if !ok || match.RepositoryLabel != "obra/superpowers" || match.SourcePath != "skills/brainstorming" {
		t.Fatalf("match = %#v, ok = %v", match, ok)
	}
}

func TestVerifiedCatalogMatcherKeepsIdenticalMirrorsUnknown(t *testing.T) {
	local := writeCatalogMatchSkill(t, "brainstorming", "same")
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{"brainstorming": {
			{Repository: "api/git", SkillID: "brainstorming"},
			{Repository: "obra/superpowers", SkillID: "brainstorming"},
		}},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"api/git:brainstorming":          stagedCatalogMatchSkill(t, "brainstorming", "same"),
			"obra/superpowers:brainstorming": stagedCatalogMatchSkill(t, "brainstorming", "same"),
		}},
	)

	matches, err := matcher.Match(context.Background(), []appskills.CatalogMatchInput{{
		ID: "brainstorming", Name: "brainstorming", ContentHash: appskills.ParseSkillDirectory(local).ContentHash,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("matches = %#v, want ambiguous source to remain unknown", matches)
	}
}

func TestVerifiedCatalogMatcherGroupsVersionDriftedSiblingsUsingDirectRepositoryAnchor(t *testing.T) {
	anchored := writeCatalogMatchSkill(t, "brainstorming", "old local version")
	if err := os.MkdirAll(filepath.Join(anchored, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(anchored, "scripts", "frame.html"),
		[]byte(`<a href="https://github.com/obra/superpowers">Superpowers</a>`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	sibling := writeCatalogMatchSkill(t, "test-driven-development", "old local version")
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{
			"brainstorming":           {{Repository: "obra/superpowers", SkillID: "brainstorming"}},
			"test-driven-development": {{Repository: "obra/superpowers", SkillID: "test-driven-development"}},
		},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"obra/superpowers:brainstorming":           stagedCatalogMatchSkill(t, "brainstorming", "new upstream version"),
			"obra/superpowers:test-driven-development": stagedCatalogMatchSkill(t, "test-driven-development", "new upstream version"),
		}},
	)

	matches, err := matcher.Match(context.Background(), []appskills.CatalogMatchInput{
		{ID: "brainstorming", Name: "brainstorming", RootPath: anchored, ContentHash: appskills.ParseSkillDirectory(anchored).ContentHash},
		{ID: "tdd", Name: "test-driven-development", RootPath: sibling, ContentHash: appskills.ParseSkillDirectory(sibling).ContentHash},
	})
	if err != nil {
		t.Fatal(err)
	}
	if matches["brainstorming"].RepositoryLabel != "obra/superpowers" || matches["tdd"].RepositoryLabel != "obra/superpowers" {
		t.Fatalf("matches = %#v, want both version-drifted Skills grouped by anchored repository", matches)
	}
	if matches["brainstorming"].Revision != "" || matches["tdd"].Revision != "" {
		t.Fatalf("matches = %#v, version-drifted provenance must not claim current revision", matches)
	}
}

func TestVerifiedCatalogMatcherDoesNotPropagateUnanchoredRepositoryCoverage(t *testing.T) {
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{
			"one": {{Repository: "api/git", SkillID: "one"}},
			"two": {{Repository: "api/git", SkillID: "two"}},
		},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"api/git:one": stagedCatalogMatchSkill(t, "one", "upstream one"),
			"api/git:two": stagedCatalogMatchSkill(t, "two", "upstream two"),
		}},
	)

	matches, err := matcher.Match(context.Background(), []appskills.CatalogMatchInput{
		{ID: "one", Name: "one", ContentHash: "different-one"},
		{ID: "two", Name: "two", ContentHash: "different-two"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("matches = %#v, unanchored coverage must remain unknown", matches)
	}
}

func TestVerifiedCatalogMatcherKeepsDirectAnchorWhenUnrelatedCandidateCannotResolve(t *testing.T) {
	local := writeCatalogMatchSkill(t, "caveman", "old local version")
	if err := os.WriteFile(
		filepath.Join(local, "README.md"),
		[]byte("Project: https://github.com/JuliusBrussee/caveman\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{"caveman": {
			{Repository: "JuliusBrussee/caveman", SkillID: "caveman"},
			{Repository: "other/broken", SkillID: "caveman"},
		}},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"JuliusBrussee/caveman:caveman": stagedCatalogMatchSkill(t, "caveman", "new upstream version"),
			"other/broken:caveman":          {err: errors.New("ambiguous Skill path")},
		}},
	)

	matches, err := matcher.Match(context.Background(), []appskills.CatalogMatchInput{{
		ID: "caveman", Name: "caveman", RootPath: local, ContentHash: appskills.ParseSkillDirectory(local).ContentHash,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if matches["caveman"].RepositoryLabel != "JuliusBrussee/caveman" {
		t.Fatalf("matches = %#v, want direct repository anchor", matches)
	}
}

func TestVerifiedCatalogMatcherDoesNotCommitPartialResultsAfterCancellation(t *testing.T) {
	matcher := newVerifiedCatalogMatcherForTest(
		map[string][]CatalogItem{"one": {{Repository: "acme/skills", SkillID: "one"}}},
		catalogMatchStager{results: map[string]catalogMatchStageResult{
			"acme/skills:one": {err: context.Canceled},
		}},
	)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	matches, err := matcher.Match(ctx, []appskills.CatalogMatchInput{{ID: "one", Name: "one", ContentHash: "hash"}})
	if !errors.Is(err, context.Canceled) || len(matches) != 0 {
		t.Fatalf("Match() = %#v, %v; want no partial matches and context.Canceled", matches, err)
	}
}

func newVerifiedCatalogMatcherForTest(
	candidates map[string][]CatalogItem,
	stager catalogMatchStager,
) *VerifiedCatalogMatcher {
	return &VerifiedCatalogMatcher{
		search: func(_ context.Context, name string) ([]CatalogItem, error) { return candidates[name], nil },
		stager: stager, stagingRoot: filepath.Join(os.TempDir(), "skill-king-catalog-match-tests"),
	}
}

func writeCatalogMatchSkill(t *testing.T, name, body string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: "+name+"\n---\n"+body+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func stagedCatalogMatchSkill(t *testing.T, name, body string) catalogMatchStageResult {
	t.Helper()
	path := writeCatalogMatchSkill(t, name, body)
	return catalogMatchStageResult{
		resolved: ResolvedSkill{
			Repository: "placeholder", Revision: strings.Repeat("a", 40),
			SourcePath: "skills/" + name, SourceURL: "https://github.com/placeholder/tree/" + strings.Repeat("a", 40) + "/skills/" + name,
		},
		path: path,
	}
}
