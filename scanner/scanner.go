package scanner

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hxadogar/syncpair/hasher"
	"github.com/hxadogar/syncpair/manifest"
)

const ignoreFileName = ".syncpairignore"

type Options struct {
	Patterns []string
}

func ScanDir(root string) (map[string]manifest.Entry, error) {
	patterns, err := loadIgnorePatterns(root)
	if err != nil {
		return nil, err
	}

	state := make(map[string]manifest.Entry)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if path == root {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if shouldIgnore(rel, patterns) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		hash, err := hasher.FileSHA256(path)
		if err != nil {
			return err
		}

		state[rel] = manifest.Entry{
			Path:    rel,
			Hash:    hash,
			Size:    info.Size(),
			Mode:    info.Mode(),
			ModTime: info.ModTime().UTC().Truncate(time.Second),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return state, nil
}

func loadIgnorePatterns(root string) ([]string, error) {
	patterns := []string{".syncpair", ".git"}
	path := filepath.Join(root, ignoreFileName)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return patterns, nil
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, filepath.ToSlash(line))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return patterns, nil
}

func shouldIgnore(path string, patterns []string) bool {
	for _, pattern := range patterns {
		pattern = filepath.ToSlash(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}

		if strings.HasSuffix(pattern, "/") {
			pattern = strings.TrimSuffix(pattern, "/")
		}

		if path == pattern || strings.HasPrefix(path, pattern+"/") {
			return true
		}

		match, err := filepath.Match(pattern, path)
		if err == nil && match {
			return true
		}

		baseMatch, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && baseMatch {
			return true
		}
	}
	return false
}
