package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entry represents a Markdown file discovered in a directory.
type Entry struct {
	Name string
	Path string
}

// IsMarkdownFile reports whether a filename uses a standard Markdown extension.
func IsMarkdownFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// ListMarkdown returns all non-directory Markdown files directly inside dir,
// sorted alphabetically (case-insensitive, with exact-name tie-breaking).
func ListMarkdown(dir string) ([]Entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list markdown files in %q: %w", dir, err)
	}

	entries := make([]Entry, 0)
	for _, de := range dirEntries {
		if de.IsDir() {
			continue
		}
		if !IsMarkdownFile(de.Name()) {
			continue
		}
		entries = append(entries, Entry{
			Name: de.Name(),
			Path: filepath.Join(dir, de.Name()),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		li := strings.ToLower(entries[i].Name)
		lj := strings.ToLower(entries[j].Name)
		if li != lj {
			return li < lj
		}
		return entries[i].Name < entries[j].Name
	})

	return entries, nil
}

// Read loads a UTF-8 file from disk. If the file does not exist yet, it returns
// an empty string, exists=false, and a nil error so callers can prepare a new document.
func Read(path string) (content string, exists bool, err error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("stat %q: %w", path, err)
	}
	if info.IsDir() {
		return "", false, fmt.Errorf("read %q: path is a directory", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", false, fmt.Errorf("read %q: %w", path, err)
	}

	return string(data), true, nil
}

// Save writes content to path atomically via a temporary file in the same
// directory followed by os.Rename. Existing file permissions are preserved.
func Save(path string, content string) error {
	perm := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		if info.IsDir() {
			return fmt.Errorf("save %q: path is a directory", path)
		}
		perm = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat %q: %w", path, err)
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".mul-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in %q: %w", dir, err)
	}
	tmpPath := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := tmp.WriteString(content); err != nil {
		cleanup()
		return fmt.Errorf("write temp file for %q: %w", path, err)
	}
	if err := tmp.Chmod(perm); err != nil {
		cleanup()
		return fmt.Errorf("set permissions on %q: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sync temp file for %q: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file for %q: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace %q: %w", path, err)
	}

	return nil
}
