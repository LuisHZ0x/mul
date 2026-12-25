package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsMarkdownFile(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     bool
	}{
		{name: "lowercase md", filename: "README.md", want: true},
		{name: "uppercase MD", filename: "NOTES.MD", want: true},
		{name: "markdown extension", filename: "guide.markdown", want: true},
		{name: "plain text", filename: "notes.txt", want: false},
		{name: "no extension", filename: "Makefile", want: false},
		{name: "go source", filename: "main.go", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMarkdownFile(tt.filename); got != tt.want {
				t.Fatalf("IsMarkdownFile(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}

func TestListMarkdown(t *testing.T) {
	t.Run("lists and sorts only flat markdown files", func(t *testing.T) {
		dir := t.TempDir()

		writeTestFile(t, filepath.Join(dir, "zeta.md"), "# Z")
		writeTestFile(t, filepath.Join(dir, "Alpha.md"), "# A")
		writeTestFile(t, filepath.Join(dir, "beta.markdown"), "# B")
		writeTestFile(t, filepath.Join(dir, "ignore.txt"), "plain")

		// Directories—even ones ending in .md—must be skipped.
		if err := os.Mkdir(filepath.Join(dir, "nested.md"), 0o755); err != nil {
			t.Fatalf("mkdir nested.md: %v", err)
		}
		writeTestFile(t, filepath.Join(dir, "nested.md", "deep.md"), "# Deep")

		entries, err := ListMarkdown(dir)
		if err != nil {
			t.Fatalf("ListMarkdown() unexpected error: %v", err)
		}

		wantNames := []string{"Alpha.md", "beta.markdown", "zeta.md"}
		if len(entries) != len(wantNames) {
			t.Fatalf("got %d entries (%+v), want %d", len(entries), entries, len(wantNames))
		}
		for i, want := range wantNames {
			if entries[i].Name != want {
				t.Errorf("entries[%d].Name = %q, want %q", i, entries[i].Name, want)
			}
			wantPath := filepath.Join(dir, want)
			if entries[i].Path != wantPath {
				t.Errorf("entries[%d].Path = %q, want %q", i, entries[i].Path, wantPath)
			}
		}
	})

	t.Run("empty directory returns empty slice", func(t *testing.T) {
		dir := t.TempDir()

		entries, err := ListMarkdown(dir)
		if err != nil {
			t.Fatalf("ListMarkdown() unexpected error: %v", err)
		}
		if len(entries) != 0 {
			t.Fatalf("got %d entries, want 0", len(entries))
		}
	})

	t.Run("missing directory returns error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "does-not-exist")

		if _, err := ListMarkdown(missing); err == nil {
			t.Fatal("ListMarkdown() expected error for missing directory, got nil")
		}
	})
}

func TestRead(t *testing.T) {
	t.Run("reads existing utf8 file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "notes.md")
		want := "# Notes\n\nCafé and rocket 🚀\n"
		writeTestFile(t, path, want)

		got, exists, err := Read(path)
		if err != nil {
			t.Fatalf("Read() unexpected error: %v", err)
		}
		if !exists {
			t.Fatal("Read() exists = false, want true")
		}
		if got != want {
			t.Fatalf("Read() = %q, want %q", got, want)
		}
	})

	t.Run("missing file returns empty content and exists false", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "new.md")

		got, exists, err := Read(path)
		if err != nil {
			t.Fatalf("Read() unexpected error: %v", err)
		}
		if exists {
			t.Fatal("Read() exists = true, want false")
		}
		if got != "" {
			t.Fatalf("Read() = %q, want empty string", got)
		}
	})

	t.Run("directory path returns error", func(t *testing.T) {
		dir := t.TempDir()

		if _, _, err := Read(dir); err == nil {
			t.Fatal("Read() expected error for directory path, got nil")
		}
	})
}

func TestSave(t *testing.T) {
	t.Run("creates new file atomically without leaving temp files", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "created.md")
		want := "# Hello mul\n"

		if err := Save(path, want); err != nil {
			t.Fatalf("Save() unexpected error: %v", err)
		}

		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read saved file: %v", err)
		}
		if string(got) != want {
			t.Fatalf("saved content = %q, want %q", string(got), want)
		}

		dirEntries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("readdir: %v", err)
		}
		for _, de := range dirEntries {
			if strings.HasPrefix(de.Name(), ".mul-") {
				t.Errorf("leftover temp file found: %s", de.Name())
			}
		}
	})

	t.Run("overwrites existing file preserving permissions", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "secret.md")
		if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
			t.Fatalf("write initial file: %v", err)
		}

		if err := Save(path, "updated"); err != nil {
			t.Fatalf("Save() unexpected error: %v", err)
		}

		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat saved file: %v", err)
		}
		if gotPerm := info.Mode().Perm(); gotPerm != 0o600 {
			t.Errorf("permissions = %o, want 600", gotPerm)
		}

		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read saved file: %v", err)
		}
		if string(got) != "updated" {
			t.Fatalf("saved content = %q, want %q", string(got), "updated")
		}
	})

	t.Run("rejects directory path", func(t *testing.T) {
		dir := t.TempDir()

		if err := Save(dir, "content"); err == nil {
			t.Fatal("Save() expected error for directory target, got nil")
		}
	})

	t.Run("rejects missing parent directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing", "note.md")

		if err := Save(path, "content"); err == nil {
			t.Fatal("Save() expected error for missing parent dir, got nil")
		}
	})
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %q: %v", path, err)
	}
}
