package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func typeText(m Model, text string) Model {
	for _, r := range text {
		var msg tea.KeyMsg
		if r == '\n' {
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		} else {
			msg = keyRune(r)
		}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func TestEditSaveAndReturnToRead(t *testing.T) {
	var savedPath, savedContent string

	m := NewModel(Config{
		InitialMode: ModeRead,
		FilePath:    "/tmp/notes.md",
		Title:       "notes.md",
		RawContent:  "",
		RenderFunc:  stubRender,
		SaveFunc: func(path, content string) error {
			savedPath = path
			savedContent = content
			return nil
		},
	})

	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)

	// Enter edit mode.
	next, _ = m.Update(keyRune('e'))
	m = next.(Model)
	if m.Mode() != ModeEdit {
		t.Fatalf("mode after 'e' = %v, want ModeEdit", m.Mode())
	}
	if m.Dirty() {
		t.Fatal("expected clean editor upon entering ModeEdit")
	}

	// Type new Markdown text.
	m = typeText(m, "Hello world")
	if !m.Dirty() {
		t.Fatal("expected Dirty() == true after typing")
	}
	if !strings.Contains(m.View(), "notes.md *") {
		t.Errorf("expected dirty indicator in status bar:\n%s", m.View())
	}

	// Save with Ctrl+S.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if savedPath != "/tmp/notes.md" || savedContent != "Hello world" {
		t.Fatalf("saved = (%q, %q), want (%q, %q)", savedPath, savedContent, "/tmp/notes.md", "Hello world")
	}
	if m.Dirty() {
		t.Fatal("expected Dirty() == false after successful save")
	}
	if !strings.Contains(m.StatusMessage(), "Saved notes.md") {
		t.Errorf("statusMsg = %q, want Saved confirmation", m.StatusMessage())
	}

	// Clean Esc returns directly to ModeRead with updated render.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.Mode() != ModeRead {
		t.Fatalf("mode after clean Esc = %v, want ModeRead", m.Mode())
	}
	if !strings.Contains(m.View(), "RENDERED:Hello world") {
		t.Errorf("ModeRead missing updated rendered content:\n%s", m.View())
	}
}

func TestEditSaveErrorPreservesDirtyState(t *testing.T) {
	m := NewModel(Config{
		InitialMode: ModeRead,
		FilePath:    "/tmp/readonly.md",
		Title:       "readonly.md",
		RawContent:  "initial",
		RenderFunc:  stubRender,
		SaveFunc: func(string, string) error {
			return errors.New("disk full")
		},
	})

	next, _ := m.Update(keyRune('e'))
	m = next.(Model)
	m = typeText(m, "!")

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if m.Mode() != ModeEdit {
		t.Fatalf("mode = %v, want ModeEdit", m.Mode())
	}
	if !m.Dirty() {
		t.Fatal("expected Dirty() == true after failed save")
	}
	if !strings.Contains(m.StatusMessage(), "disk full") {
		t.Errorf("statusMsg = %q, want disk full", m.StatusMessage())
	}
}

func TestEditDirtyDoubleEscDiscardGuard(t *testing.T) {
	m := NewModel(Config{
		InitialMode: ModeRead,
		FilePath:    "/tmp/notes.md",
		Title:       "notes.md",
		RawContent:  "original",
		RenderFunc:  stubRender,
	})

	next, _ := m.Update(keyRune('e'))
	m = next.(Model)
	m = typeText(m, " edited")

	// First Esc warns without leaving edit mode.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.Mode() != ModeEdit {
		t.Fatalf("mode after first dirty Esc = %v, want ModeEdit", m.Mode())
	}
	if !strings.Contains(m.StatusMessage(), "Unsaved changes") {
		t.Errorf("statusMsg = %q, want unsaved changes warning", m.StatusMessage())
	}

	// Typing another character cancels the pending discard confirmation.
	m = typeText(m, "!")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.Mode() != ModeEdit {
		t.Fatalf("expected Esc after typing to warn again, not discard immediately")
	}

	// Second consecutive Esc discards changes and restores original content in ModeRead.
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.Mode() != ModeRead {
		t.Fatalf("mode after second consecutive Esc = %v, want ModeRead", m.Mode())
	}
	if !strings.Contains(m.View(), "RENDERED:original") {
		t.Errorf("expected original content after discard:\n%s", m.View())
	}
}

func TestEditAutocompleteCycleAndInsert(t *testing.T) {
	t.Run("slash trigger cycles with Ctrl+N/Ctrl+P and inserts on Tab", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeRead,
			FilePath:    "/tmp/doc.md",
			Title:       "doc.md",
			RenderFunc:  stubRender,
		})

		next, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
		m = next.(Model)
		next, _ = m.Update(keyRune('e'))
		m = next.(Model)

		// Type "/h" -> matches /h1, /h2, /h3, /hr.
		m = typeText(m, "/h")
		if !m.hasSuggestions() {
			t.Fatal("expected active suggestions for /h")
		}
		if !strings.Contains(m.View(), "SNIPPETS") {
			t.Errorf("expected fixed SNIPPETS bar in edit view:\n%s", m.View())
		}

		// Cycle forward (/h2), backward (/h1), forward (/h2).
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
		m = next.(Model)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
		m = next.(Model)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
		m = next.(Model)

		// Accept /h2 with Tab, then continue typing heading text.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = next.(Model)
		if m.hasSuggestions() {
			t.Fatal("expected suggestions to clear after Tab acceptance")
		}

		m = typeText(m, "Section")
		if got := m.EditorValue(); got != "## Section" {
			t.Fatalf("EditorValue() = %q, want %q", got, "## Section")
		}
	})

	t.Run("code block snippet positions cursor inside fenced block", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeRead,
			FilePath:    "/tmp/doc.md",
			Title:       "doc.md",
			RenderFunc:  stubRender,
		})

		next, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
		m = next.(Model)
		next, _ = m.Update(keyRune('e'))
		m = next.(Model)

		m = typeText(m, "/code")
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = next.(Model)

		m = typeText(m, "fmt.Println()")
		want := "```\nfmt.Println()\n```"
		if got := m.EditorValue(); got != want {
			t.Fatalf("EditorValue() = %q, want %q", got, want)
		}
	})

	t.Run("Enter inserts newline normally even while suggestions are visible", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeRead,
			FilePath:    "/tmp/doc.md",
			Title:       "doc.md",
			RenderFunc:  stubRender,
		})

		next, _ := m.Update(keyRune('e'))
		m = next.(Model)
		m = typeText(m, "#")
		if !m.hasSuggestions() {
			t.Fatal("expected passive suggestions for line-start #")
		}

		// Enter must NOT accept the suggestion; it must create a newline.
		m = typeText(m, "\nnext")
		if got := m.EditorValue(); got != "#\nnext" {
			t.Fatalf("EditorValue() = %q, want %q", got, "#\nnext")
		}
	})

	t.Run("URL containing slash does not open suggestion bar", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeRead,
			FilePath:    "/tmp/doc.md",
			Title:       "doc.md",
			RenderFunc:  stubRender,
		})

		next, _ := m.Update(keyRune('e'))
		m = next.(Model)
		m = typeText(m, "https://example.com/code")
		if m.hasSuggestions() {
			t.Fatalf("expected no suggestions for URL, got %+v", m.suggestions.Items)
		}
	})
}

func TestLineAt(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		row    int
		want   string
		wantOK bool
	}{
		{name: "single line row 0", text: "hello", row: 0, want: "hello", wantOK: true},
		{name: "empty text row 0", text: "", row: 0, want: "", wantOK: true},
		{name: "middle line", text: "a\nb\nc", row: 1, want: "b", wantOK: true},
		{name: "last line", text: "a\nb\nc", row: 2, want: "c", wantOK: true},
		{name: "trailing empty line", text: "a\n", row: 1, want: "", wantOK: true},
		{name: "negative row", text: "a\nb", row: -1, want: "", wantOK: false},
		{name: "out of range row", text: "a\nb", row: 3, want: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := lineAt(tt.text, tt.row)
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("lineAt(%q, %d) = (%q, %v), want (%q, %v)", tt.text, tt.row, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestInitialSizeAvoidsDoubleStartupRender(t *testing.T) {
	calls := 0
	m := NewModel(Config{
		InitialMode:   ModeRead,
		InitialWidth:  120,
		InitialHeight: 40,
		Title:         "README.md",
		RawContent:    "# Fast startup",
		RenderFunc: func(content string, _ int) (string, error) {
			calls++
			return content, nil
		},
	})

	if calls != 1 {
		t.Fatalf("initial render calls = %d, want 1", calls)
	}

	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(Model)
	if calls != 1 {
		t.Fatalf("render calls after matching WindowSizeMsg = %d, want 1", calls)
	}
}

func TestExitEditWithoutChangesSkipsRerender(t *testing.T) {
	calls := 0
	m := NewModel(Config{
		InitialMode:   ModeRead,
		InitialWidth:  100,
		InitialHeight: 30,
		FilePath:      "/tmp/doc.md",
		Title:         "doc.md",
		RawContent:    "# Stable",
		RenderFunc: func(content string, _ int) (string, error) {
			calls++
			return content, nil
		},
	})

	next, _ := m.Update(keyRune('e'))
	m = next.(Model)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)

	if m.Mode() != ModeRead {
		t.Fatalf("mode = %v, want ModeRead", m.Mode())
	}
	if calls != 1 {
		t.Fatalf("render calls after clean edit exit = %d, want 1", calls)
	}
}

func BenchmarkEditKeystroke(b *testing.B) {
	content := strings.Repeat("A markdown line with **bold** and `code`.\n", 200)
	m := NewModel(Config{
		InitialMode:   ModeRead,
		InitialWidth:  100,
		InitialHeight: 30,
		FilePath:      "/tmp/large.md",
		Title:         "large.md",
		RawContent:    content,
		RenderFunc:    stubRender,
	})
	next, _ := m.Update(keyRune('e'))
	m = next.(Model)

	key := keyRune('x')
	b.ResetTimer()
	for b.Loop() {
		updated, _ := m.Update(key)
		m = updated.(Model)
	}
}
