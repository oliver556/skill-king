// REQ-008: 受管 Skill 目录级三方合并更新与冲突保护
package skills

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type SkillFileChangeKind string

const (
	SkillFileAdded    SkillFileChangeKind = "added"
	SkillFileModified SkillFileChangeKind = "modified"
	SkillFileDeleted  SkillFileChangeKind = "deleted"
	SkillFileConflict SkillFileChangeKind = "conflict"
)

type SkillFileChange struct {
	Path string              `json:"path"`
	Kind SkillFileChangeKind `json:"kind"`
}

type DirectoryMergeResult struct {
	Changes   []SkillFileChange
	Conflicts []SkillFileChange
}

type mergeFile struct {
	data []byte
	mode os.FileMode
}

func MergeSkillDirectories(
	ctx context.Context,
	basePath string,
	localPath string,
	incomingPath string,
	outputPath string,
) (DirectoryMergeResult, error) {
	base, err := inventoryMergeDirectory(basePath)
	if err != nil {
		return DirectoryMergeResult{}, fmt.Errorf("inventory base: %w", err)
	}
	local, err := inventoryMergeDirectory(localPath)
	if err != nil {
		return DirectoryMergeResult{}, fmt.Errorf("inventory local: %w", err)
	}
	incoming, err := inventoryMergeDirectory(incomingPath)
	if err != nil {
		return DirectoryMergeResult{}, fmt.Errorf("inventory incoming: %w", err)
	}
	if err := os.RemoveAll(outputPath); err != nil {
		return DirectoryMergeResult{}, fmt.Errorf("reset merge output: %w", err)
	}
	if err := os.MkdirAll(outputPath, 0o755); err != nil {
		return DirectoryMergeResult{}, fmt.Errorf("create merge output: %w", err)
	}

	paths := mergePaths(base, local, incoming)
	result := DirectoryMergeResult{Changes: []SkillFileChange{}, Conflicts: []SkillFileChange{}}
	for _, relativePath := range paths {
		baseFile, baseOK := base[relativePath]
		localFile, localOK := local[relativePath]
		incomingFile, incomingOK := incoming[relativePath]
		localChanged := !sameMergeFile(baseFile, baseOK, localFile, localOK)
		incomingChanged := !sameMergeFile(baseFile, baseOK, incomingFile, incomingOK)

		switch {
		case !incomingChanged:
			if localOK {
				err = writeMergeFile(outputPath, relativePath, localFile)
			}
		case !localChanged || sameMergeFile(localFile, localOK, incomingFile, incomingOK):
			if incomingOK {
				err = writeMergeFile(outputPath, relativePath, incomingFile)
			}
			result.Changes = append(result.Changes, SkillFileChange{Path: relativePath, Kind: mergeChangeKind(localOK, incomingOK)})
		case baseOK && localOK && incomingOK && isMergeText(baseFile.data) && isMergeText(localFile.data) && isMergeText(incomingFile.data):
			var merged []byte
			merged, err = mergeTextFile(ctx, baseFile.data, localFile.data, incomingFile.data)
			if errors.Is(err, errMergeConflict) {
				change := SkillFileChange{Path: relativePath, Kind: SkillFileConflict}
				result.Changes = append(result.Changes, change)
				result.Conflicts = append(result.Conflicts, change)
				err = writeMergeFile(outputPath, relativePath, localFile)
			} else if err == nil {
				err = writeMergeFile(outputPath, relativePath, mergeFile{data: merged, mode: localFile.mode})
				result.Changes = append(result.Changes, SkillFileChange{Path: relativePath, Kind: SkillFileModified})
			}
		default:
			change := SkillFileChange{Path: relativePath, Kind: SkillFileConflict}
			result.Changes = append(result.Changes, change)
			result.Conflicts = append(result.Conflicts, change)
			if localOK {
				err = writeMergeFile(outputPath, relativePath, localFile)
			}
		}
		if err != nil {
			return DirectoryMergeResult{}, fmt.Errorf("merge %q: %w", relativePath, err)
		}
	}
	return result, nil
}

func inventoryMergeDirectory(root string) (map[string]mergeFile, error) {
	files := map[string]mergeFile{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported file type: %q", relativePath)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(relativePath)] = mergeFile{data: data, mode: info.Mode().Perm()}
		return nil
	})
	return files, err
}

func mergePaths(inventories ...map[string]mergeFile) []string {
	seen := map[string]struct{}{}
	for _, inventory := range inventories {
		for path := range inventory {
			seen[path] = struct{}{}
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func sameMergeFile(left mergeFile, leftOK bool, right mergeFile, rightOK bool) bool {
	return leftOK == rightOK && (!leftOK || bytes.Equal(left.data, right.data))
}

func mergeChangeKind(localOK, incomingOK bool) SkillFileChangeKind {
	switch {
	case !localOK && incomingOK:
		return SkillFileAdded
	case localOK && !incomingOK:
		return SkillFileDeleted
	default:
		return SkillFileModified
	}
}

func writeMergeFile(root, relativePath string, file mergeFile) error {
	cleanPath := filepath.Clean(filepath.FromSlash(relativePath))
	if cleanPath == "." || filepath.IsAbs(cleanPath) || cleanPath == ".." || strings.HasPrefix(cleanPath, ".."+string(filepath.Separator)) {
		return fmt.Errorf("unsafe relative path %q", relativePath)
	}
	targetPath := filepath.Join(root, cleanPath)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	mode := file.mode
	if mode == 0 {
		mode = 0o644
	}
	return os.WriteFile(targetPath, file.data, mode)
}

func isMergeText(data []byte) bool {
	return !bytes.ContainsRune(data, 0)
}

var errMergeConflict = errors.New("text merge conflict")

func mergeTextFile(ctx context.Context, base, local, incoming []byte) ([]byte, error) {
	temporaryDir, err := os.MkdirTemp("", "skill-king-merge-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temporaryDir)
	paths := []string{
		filepath.Join(temporaryDir, "local"),
		filepath.Join(temporaryDir, "base"),
		filepath.Join(temporaryDir, "incoming"),
	}
	for index, data := range [][]byte{local, base, incoming} {
		if err := os.WriteFile(paths[index], data, 0o600); err != nil {
			return nil, err
		}
	}
	command := exec.CommandContext(ctx, "git", "merge-file", "-p", paths[0], paths[1], paths[2])
	output, err := command.Output()
	if err == nil {
		return output, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		return nil, errMergeConflict
	}
	return nil, fmt.Errorf("git merge-file: %w", err)
}
