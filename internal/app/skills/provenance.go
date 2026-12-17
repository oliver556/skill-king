// REQ-006: 多管理器 Skill 来源归因与证据链解析
package skills

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

type ProvenanceOptions struct {
	HomeDir string
}

type SkillProvenanceResolver struct {
	adapters []provenanceAdapter
}

type provenanceAdapter interface {
	Resolve(root string, parsed ParsedSkill) (domain.SkillProvenance, bool, []domain.SkillDiagnostic)
}

type intrinsicProvenanceAdapter struct{}

// NewSkillProvenanceResolver creates one resolver for an entire scan so Git and Plugin evidence caches are reused.
func NewSkillProvenanceResolver(options ProvenanceOptions) *SkillProvenanceResolver {
	homeDir := options.HomeDir
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	return &SkillProvenanceResolver{
		adapters: []provenanceAdapter{
			intrinsicProvenanceAdapter{},
			newGitProvenanceAdapter(),
			newPluginProvenanceAdapter(),
			newSkillManagerProvenanceAdapter(homeDir),
			newCCSwitchProvenanceAdapter(homeDir),
		},
	}
}

// ResolveSkillProvenance is a one-off convenience wrapper. Scan integrations should reuse NewSkillProvenanceResolver.
func ResolveSkillProvenance(options ProvenanceOptions, root string, parsed ParsedSkill) (
	domain.SkillProvenance,
	[]domain.SkillDiagnostic,
) {
	return NewSkillProvenanceResolver(options).Resolve(root, parsed)
}

func (resolver *SkillProvenanceResolver) Resolve(
	root string,
	parsed ParsedSkill,
) (domain.SkillProvenance, []domain.SkillDiagnostic) {
	var evidence []domain.SkillProvenance
	var diagnostics []domain.SkillDiagnostic
	unsafeSourcePath := false
	for _, adapter := range resolver.adapters {
		resolved, ok, adapterDiagnostics := adapter.Resolve(root, parsed)
		diagnostics = append(diagnostics, adapterDiagnostics...)
		if ok && !validProvenanceSourcePath(resolved.SourcePath) {
			unsafeSourcePath = true
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				root,
				fmt.Errorf("source evidence contains a traversal path segment"),
			))
			continue
		}
		if ok && resolved.KnownRepository() {
			evidence = append(evidence, resolved)
		}
	}

	if unsafeSourcePath || hasProvenanceDiagnostic(diagnostics, "source_evidence_conflict") {
		return unknownProvenance(), diagnostics
	}
	resolved, ok, diagnostics := combineAdapterEvidence(root, evidence, diagnostics)
	if !ok {
		return unknownProvenance(), diagnostics
	}
	resolved.SourceURL = buildGitHubSourceURL(resolved.RepositoryURL, resolved.Revision, resolved.SourcePath)
	return resolved, diagnostics
}

func (intrinsicProvenanceAdapter) Resolve(
	root string,
	parsed ParsedSkill,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	var candidates []domain.SkillProvenance
	var diagnostics []domain.SkillDiagnostic

	locator := strings.TrimSpace(parsed.SourceLocator)
	isGitHubLocator := strings.EqualFold(strings.TrimSpace(parsed.SourceKind), "github") ||
		strings.HasPrefix(strings.ToLower(locator), "github:")
	if locator != "" && isGitHubLocator {
		candidate, ok := provenanceFromGitHubLocator(locator)
		if !ok {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				parsed.Document.Path,
				fmt.Errorf("intrinsic GitHub source locator is invalid"),
			))
		} else {
			candidates = append(candidates, candidate)
		}
	}

	repository := strings.TrimSpace(parsed.RepositoryURL)
	if repository != "" {
		candidate, ok := provenanceFromGitHubReference(
			repository,
			domain.ProvenanceKindGitHub,
			domain.SourceEvidenceSkillMetadata,
		)
		if !ok {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				parsed.Document.Path,
				fmt.Errorf("intrinsic repository metadata is not a valid GitHub repository"),
			))
		} else {
			candidates = append(candidates, candidate)
		}
	}

	return combineAdapterEvidence(root, candidates, diagnostics)
}

func provenanceFromGitHubLocator(locator string) (domain.SkillProvenance, bool) {
	value := strings.TrimSpace(locator)
	if strings.HasPrefix(strings.ToLower(value), "github:") {
		value = value[len("github:"):]
	}
	parts := splitRepositoryPath(value)
	if len(parts) < 2 {
		return domain.SkillProvenance{}, false
	}

	repository := "https://github.com/" + parts[0] + "/" + strings.TrimSuffix(parts[1], ".git")
	provenance, ok := provenanceFromGitHubReference(
		repository,
		domain.ProvenanceKindGitHub,
		domain.SourceEvidenceSkillMetadata,
	)
	if !ok {
		return domain.SkillProvenance{}, false
	}
	if len(parts) > 2 {
		provenance.SourcePath = strings.Join(parts[2:], "/")
	}
	return provenance, true
}

func provenanceFromGitHubReference(
	reference string,
	kind domain.ProvenanceKind,
	evidenceKind domain.SourceEvidenceKind,
) (domain.SkillProvenance, bool) {
	owner, repository, ok := normalizeGitHubReference(reference, false)
	if !ok {
		return domain.SkillProvenance{}, false
	}
	label := owner + "/" + repository
	return domain.SkillProvenance{
		Kind:            kind,
		RepositoryID:    "github:" + label,
		RepositoryLabel: label,
		RepositoryURL:   "https://github.com/" + label,
		EvidenceKind:    evidenceKind,
	}, true
}

func normalizeGitHubReference(reference string, requireHTTPS bool) (string, string, bool) {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return "", "", false
	}

	lower := strings.ToLower(reference)
	if strings.HasPrefix(lower, "git@github.com:") {
		if requireHTTPS {
			return "", "", false
		}
		return normalizeGitHubPath(reference[len("git@github.com:"):])
	}

	parsed, err := url.Parse(reference)
	if err != nil || parsed.IsAbs() == false || !strings.EqualFold(parsed.Hostname(), "github.com") ||
		parsed.Port() != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", "", false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https":
		if parsed.User != nil {
			return "", "", false
		}
	case "ssh":
		if requireHTTPS || parsed.User == nil || parsed.User.Username() != "git" {
			return "", "", false
		}
	default:
		return "", "", false
	}
	return normalizeGitHubPath(parsed.Path)
}

func normalizeGitHubPath(path string) (string, string, bool) {
	parts := splitRepositoryPath(path)
	if len(parts) != 2 {
		return "", "", false
	}
	repository := trimGitSuffix(parts[1])
	if !validRepositoryPart(parts[0]) || !validRepositoryPart(repository) {
		return "", "", false
	}
	return parts[0], repository, true
}

func splitRepositoryPath(path string) []string {
	rawParts := strings.Split(strings.Trim(path, "/"), "/")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func validRepositoryPart(part string) bool {
	if part == "" || part == "." || part == ".." {
		return false
	}
	for _, character := range part {
		isLetter := character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z'
		isDigit := character >= '0' && character <= '9'
		if !isLetter && !isDigit && character != '-' && character != '_' && character != '.' {
			return false
		}
	}
	return true
}

func trimGitSuffix(repository string) string {
	if len(repository) >= len(".git") && strings.EqualFold(repository[len(repository)-len(".git"):], ".git") {
		return repository[:len(repository)-len(".git")]
	}
	return repository
}

func combineAdapterEvidence(
	root string,
	candidates []domain.SkillProvenance,
	diagnostics []domain.SkillDiagnostic,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	if len(candidates) == 0 {
		return domain.SkillProvenance{}, false, diagnostics
	}
	combined := candidates[0]
	for _, candidate := range candidates[1:] {
		conflictField := conflictingProvenanceField(combined, candidate)
		if conflictField != "" {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_conflict",
				root,
				provenanceConflictError(combined, candidate, conflictField),
			))
			return domain.SkillProvenance{}, false, diagnostics
		}
		combined = enrichProvenance(combined, candidate)
	}
	return combined, true, diagnostics
}

func conflictingProvenanceField(first, second domain.SkillProvenance) string {
	if !strings.EqualFold(first.RepositoryID, second.RepositoryID) {
		return "repositoryId"
	}
	caseInsensitiveFields := []struct {
		name   string
		first  string
		second string
	}{
		{name: "repositoryLabel", first: first.RepositoryLabel, second: second.RepositoryLabel},
		{name: "repositoryUrl", first: strings.TrimSuffix(first.RepositoryURL, "/"), second: strings.TrimSuffix(second.RepositoryURL, "/")},
	}
	for _, field := range caseInsensitiveFields {
		if field.first != "" && field.second != "" && !strings.EqualFold(field.first, field.second) {
			return field.name
		}
	}
	caseSensitiveFields := []struct {
		name   string
		first  string
		second string
	}{
		{name: "revision", first: first.Revision, second: second.Revision},
		{name: "sourcePath", first: first.SourcePath, second: second.SourcePath},
		{name: "sourceUrl", first: first.SourceURL, second: second.SourceURL},
	}
	for _, field := range caseSensitiveFields {
		if field.first != "" && field.second != "" && field.first != field.second {
			return field.name
		}
	}
	return ""
}

func provenanceConflictError(first, second domain.SkillProvenance, field string) error {
	return fmt.Errorf(
		"authoritative source evidence conflict on %s: %s (%s) != %s (%s)",
		field,
		first.RepositoryID,
		first.EvidenceKind,
		second.RepositoryID,
		second.EvidenceKind,
	)
}

func enrichProvenance(primary, secondary domain.SkillProvenance) domain.SkillProvenance {
	if primary.RepositoryLabel == "" {
		primary.RepositoryLabel = secondary.RepositoryLabel
	}
	if primary.RepositoryURL == "" {
		primary.RepositoryURL = secondary.RepositoryURL
	}
	if primary.Revision == "" {
		primary.Revision = secondary.Revision
	}
	if primary.SourcePath == "" {
		primary.SourcePath = secondary.SourcePath
	}
	if primary.SourceURL == "" {
		primary.SourceURL = secondary.SourceURL
	}
	return primary
}

func buildGitHubSourceURL(repositoryURL, revision, sourcePath string) string {
	if repositoryURL == "" || revision == "" || sourcePath == "" ||
		!validProvenanceSourcePath(sourcePath) {
		return ""
	}
	pathParts := strings.Split(sourcePath, "/")
	escapedParts := make([]string, 0, len(pathParts))
	for _, part := range pathParts {
		if part != "" && part != "." {
			escapedParts = append(escapedParts, url.PathEscape(part))
		}
	}
	if len(escapedParts) == 0 {
		return ""
	}
	return strings.TrimSuffix(repositoryURL, "/") + "/tree/" +
		url.PathEscape(revision) + "/" + strings.Join(escapedParts, "/")
}

func validProvenanceSourcePath(sourcePath string) bool {
	if sourcePath == "" {
		return true
	}
	if strings.HasPrefix(sourcePath, "/") || strings.Contains(sourcePath, `\`) {
		return false
	}
	for _, part := range strings.Split(sourcePath, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func readBoundedRegularFile(path string, maxSize int64, boundary string) ([]byte, error) {
	canonicalBoundary, err := canonicalizeRegularFileBoundary(boundary)
	if err != nil {
		return nil, err
	}
	preOpenInfo, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !preOpenInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("file must be a regular file")
	}
	if preOpenInfo.Size() > maxSize {
		return nil, fmt.Errorf("file exceeds %d byte size limit", maxSize)
	}

	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if canonicalBoundary != "" && !pathWithinRoot(canonicalBoundary, realPath) {
		return nil, fmt.Errorf("file resolves outside allowed boundary")
	}
	targetInfo, err := os.Stat(realPath)
	if err != nil {
		return nil, err
	}
	if err := validateSameFileIdentity(preOpenInfo, targetInfo); err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !openedInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("opened file must be a regular file")
	}
	if openedInfo.Size() > maxSize {
		return nil, fmt.Errorf("opened file exceeds %d byte size limit", maxSize)
	}
	if err := validateSameFileIdentity(targetInfo, openedInfo); err != nil {
		return nil, err
	}

	openedRealPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if canonicalBoundary != "" && !pathWithinRoot(canonicalBoundary, openedRealPath) {
		return nil, fmt.Errorf("opened file resolves outside allowed boundary")
	}
	openedTargetInfo, err := os.Stat(openedRealPath)
	if err != nil {
		return nil, err
	}
	if err := validateSameFileIdentity(openedInfo, openedTargetInfo); err != nil {
		return nil, err
	}

	raw, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxSize {
		return nil, fmt.Errorf("file exceeds %d byte size limit", maxSize)
	}
	return raw, nil
}

func canonicalizeRegularFileBoundary(boundary string) (string, error) {
	if boundary == "" {
		return "", nil
	}
	realBoundary, err := filepath.EvalSymlinks(boundary)
	if err != nil {
		return "", fmt.Errorf("resolving allowed boundary: %w", err)
	}
	realBoundary, err = filepath.Abs(realBoundary)
	if err != nil {
		return "", fmt.Errorf("resolving allowed boundary: %w", err)
	}
	info, err := os.Stat(realBoundary)
	if err != nil {
		return "", fmt.Errorf("resolving allowed boundary: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("allowed boundary must be a directory")
	}
	return filepath.Clean(realBoundary), nil
}

func validateSameFileIdentity(expected, actual os.FileInfo) error {
	if !os.SameFile(expected, actual) {
		return fmt.Errorf("file changed during secure open")
	}
	return nil
}

func unknownProvenance() domain.SkillProvenance {
	return domain.SkillProvenance{Kind: domain.ProvenanceKindLocalUnknown}
}

func provenanceDiagnostic(code, path string, err error) domain.SkillDiagnostic {
	return domain.SkillDiagnostic{
		Code:        code,
		Severity:    domain.DiagnosticSeverityWarning,
		Message:     err.Error(),
		Recoverable: true,
		Path:        path,
	}
}

func hasProvenanceDiagnostic(diagnostics []domain.SkillDiagnostic, code string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
