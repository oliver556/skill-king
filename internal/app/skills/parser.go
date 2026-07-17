package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
	"gopkg.in/yaml.v3"
)

type Diagnostic = domain.SkillDiagnostic

type ParsedSkill struct {
	Name          string
	Description   string
	Version       string
	SourceKind    string
	SourceLocator string
	RepositoryURL string
	ContentHash   string
	Document      domain.SkillDocument
	Diagnostics   []domain.SkillDiagnostic
}

type skillFrontmatter struct {
	Name          string `yaml:"name"`
	Description   string `yaml:"description"`
	Version       string `yaml:"version"`
	SourceKind    string `yaml:"source_kind"`
	SourceLocator string `yaml:"source_locator"`
	Repository    string `yaml:"repository"`
	GitHub        string `yaml:"github"`
}

func ParseSkillDirectory(root string) ParsedSkill {
	result := ParsedSkill{
		Document: domain.SkillDocument{Path: filepath.Join(root, "SKILL.md")},
	}

	documentPath, err := resolveSkillDocument(root, result.Document.Path)
	if err != nil {
		code := "skill_document_unreadable"
		if os.IsNotExist(err) {
			code = "skill_document_missing"
		}
		if documentPath == "" && !os.IsNotExist(err) {
			code = "skill_document_outside_root"
		}
		result.Diagnostics = append(result.Diagnostics, skillDiagnostic(code, result.Document.Path, err))
	} else {
		raw, readErr := os.ReadFile(documentPath)
		if readErr != nil {
			result.Diagnostics = append(result.Diagnostics, skillDiagnostic("skill_document_unreadable", result.Document.Path, readErr))
		} else {
			result.Document.Raw = string(raw)
			frontmatter, parseErr := parseSkillFrontmatter(result.Document.Raw)
			if parseErr != nil {
				result.Diagnostics = append(result.Diagnostics, skillDiagnostic("skill_frontmatter_invalid", result.Document.Path, parseErr))
			} else if strings.TrimSpace(frontmatter.Name) == "" {
				result.Diagnostics = append(result.Diagnostics, skillDiagnostic(
					"skill_frontmatter_missing_name",
					result.Document.Path,
					fmt.Errorf("frontmatter field name is required"),
				))
			} else {
				result.Name = frontmatter.Name
				result.Description = frontmatter.Description
				result.Version = frontmatter.Version
				result.SourceKind = frontmatter.SourceKind
				result.SourceLocator = frontmatter.SourceLocator
				result.RepositoryURL = frontmatter.Repository
				if result.RepositoryURL == "" {
					result.RepositoryURL = frontmatter.GitHub
				}
				result.Document.Parsed = true
			}
		}
	}

	hash, diagnostics := hashSkillDirectory(root)
	result.ContentHash = hash
	result.Diagnostics = append(result.Diagnostics, diagnostics...)
	return result
}

func resolveSkillDocument(root, documentPath string) (string, error) {
	if _, err := os.Lstat(documentPath); err != nil {
		return documentPath, err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return documentPath, err
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return documentPath, err
	}
	realDocument, err := filepath.EvalSymlinks(documentPath)
	if err != nil {
		return documentPath, err
	}
	if !pathWithinRoot(realRoot, realDocument) {
		return "", fmt.Errorf("SKILL.md resolves outside skill root")
	}
	return realDocument, nil
}

func parseSkillFrontmatter(raw string) (skillFrontmatter, error) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return skillFrontmatter{}, fmt.Errorf("SKILL.md must start with YAML frontmatter")
	}
	remainder := normalized[len("---\n"):]
	end := strings.Index(remainder, "\n---")
	if end < 0 || (len(remainder) > end+4 && remainder[end+4] != '\n') {
		return skillFrontmatter{}, fmt.Errorf("YAML frontmatter closing delimiter is missing")
	}

	var frontmatter skillFrontmatter
	if err := yaml.Unmarshal([]byte(remainder[:end]), &frontmatter); err != nil {
		return skillFrontmatter{}, fmt.Errorf("parse YAML frontmatter: %w", err)
	}
	return frontmatter, nil
}

func hashSkillDirectory(root string) (string, []domain.SkillDiagnostic) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", []domain.SkillDiagnostic{skillDiagnostic("skill_directory_unreadable", root, err)}
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return "", []domain.SkillDiagnostic{skillDiagnostic("skill_directory_unreadable", root, err)}
	}

	var paths []string
	var diagnostics []domain.SkillDiagnostic
	err = filepath.WalkDir(realRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			diagnostics = append(diagnostics, skillDiagnostic("skill_entry_unreadable", path, walkErr))
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		diagnostics = append(diagnostics, skillDiagnostic("skill_directory_unreadable", root, err))
		return "", diagnostics
	}
	sort.Strings(paths)

	hash := sha256.New()
	for _, path := range paths {
		rel, relErr := filepath.Rel(realRoot, path)
		if relErr != nil {
			diagnostics = append(diagnostics, skillDiagnostic("skill_entry_unreadable", path, relErr))
			continue
		}
		info, statErr := os.Lstat(path)
		if statErr != nil {
			diagnostics = append(diagnostics, skillDiagnostic("skill_entry_unreadable", path, statErr))
			continue
		}
		writeHashField(hash, filepath.ToSlash(rel))
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			writeHashField(hash, "symlink")
			target, readErr := os.Readlink(path)
			if readErr != nil {
				diagnostics = append(diagnostics, skillDiagnostic("skill_symlink_unreadable", path, readErr))
				continue
			}
			writeHashField(hash, target)
			resolved, resolveErr := filepath.EvalSymlinks(path)
			if resolveErr != nil {
				diagnostics = append(diagnostics, skillDiagnostic("skill_symlink_broken", path, resolveErr))
				continue
			}
			if !pathWithinRoot(realRoot, resolved) {
				diagnostics = append(diagnostics, skillDiagnostic(
					"skill_symlink_outside_root",
					path,
					fmt.Errorf("symlink target %q escapes skill root", target),
				))
			}
		case info.IsDir():
			writeHashField(hash, "directory")
		case info.Mode().IsRegular():
			writeHashField(hash, "file")
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				diagnostics = append(diagnostics, skillDiagnostic("skill_entry_unreadable", path, readErr))
				continue
			}
			writeHashField(hash, string(content))
		default:
			writeHashField(hash, info.Mode().Type().String())
		}
	}
	if len(diagnostics) != 0 {
		return "", diagnostics
	}
	return hex.EncodeToString(hash.Sum(nil)), diagnostics
}

func pathWithinRoot(root, candidate string) bool {
	absCandidate, err := filepath.Abs(candidate)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, absCandidate)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func writeHashField(hash interface{ Write([]byte) (int, error) }, value string) {
	_, _ = hash.Write([]byte(fmt.Sprintf("%d:", len(value))))
	_, _ = hash.Write([]byte(value))
}

func skillDiagnostic(code, path string, err error) domain.SkillDiagnostic {
	return domain.SkillDiagnostic{
		Code:        code,
		Severity:    domain.DiagnosticSeverityWarning,
		Message:     err.Error(),
		Recoverable: true,
		Path:        path,
	}
}
