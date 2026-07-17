package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func HashMarketplaceSkillDirectory(root string) (string, error) {
	files := make([]string, 0)
	err := filepath.WalkDir(root, func(filePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported marketplace file type: %s", filePath)
		}
		files = append(files, filePath)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	hash := sha256.New()
	for _, filePath := range files {
		relative, err := filepath.Rel(root, filePath)
		if err != nil {
			return "", err
		}
		content, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		writeMarketplaceHashField(hash, filepath.ToSlash(relative))
		writeMarketplaceHashField(hash, string(content))
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

func writeMarketplaceHashField(writer io.Writer, value string) {
	_, _ = fmt.Fprintf(writer, "%d:", len(value))
	_, _ = io.WriteString(writer, value)
}
