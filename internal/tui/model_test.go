package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"mul/internal/files"
)

func stubRender(content string, _ int) (string, error) {
	return "RENDERED:" + content, nil
}

func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestListNavigationAndOpenFlow(t *testing.T) {
	entries := []files.Entry{
		{Name: "alpha.md", Path: "/tmp/alpha.md"},
		{Name: "beta.md", Path: "/tmp/beta.md"},
		{Name: "gamma.md", Path: "/tmp/gamma.md"},
	}

	readStub := func(path string) (string, bool, error) {
		switch path {
		case "/tmp/beta.md":
			return "# Beta", true, nil
		default:
			return "", false, errors.New("unexpected path")
		}
	}

	m := NewModel(Config{
		InitialMode: ModeList,
		Dir:         "/tmp",
		Entries:     entries,
		RenderFunc:  stubRender,
		ReadFunc:    readStub,
	})

	// Resize first so viewport and list height are initialized.
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)

	// Move down to beta.md and press Enter.
	next, _ = m.Update(keyRune('j'))
	m = next.(Model)
	if m.listIndex != 1 {
		t.Fatalf("listIndex after j = %d, want 1", m.listIndex)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.Mode() != ModeRead {
		t.Fatalf("mode after enter = %v, want ModeRead", m.Mode())
	}
	if m.Title() != "beta.md" {
		t.Fatalf("title = %q, want %q", m.Title(), "beta.md")
	}
	if !strings.Contains(m.View(), "RENDERED:# Beta") {
		t.Errorf("view missing rendered document:\n%s", m.View())
	}

	// Return to list with 'b'.
	next, _ = m.Update(keyRune('b'))
	m = next.(Model)
	if m.Mode() != ModeList {
		t.Fatalf("mode after b = %v, want ModeList", m.Mode())
	}

	// Jump to bottom ('G') and back to top ('g').
	next, _ = m.Update(keyRune('G'))
	m = next.(Model)
	if m.listIndex != 2 {
		t.Fatalf("listIndex after G = %d, want 2", m.listIndex)
	}
	next, _ = m.Update(keyRune('g'))
	m = next.(Model)
	if m.listIndex != 0 {
		t.Fatalf("listIndex after g = %d, want 0", m.listIndex)
	}
}

func TestListErrorAndEmptyStates(t *testing.T) {
	t.Run("enter on empty list stays in ModeList", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeList,
			Dir:         "/empty",
			RenderFunc:  stubRender,
		})

		next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = next.(Model)
		if cmd != nil {
			t.Fatalf("expected nil cmd on empty enter")
		}
		if m.Mode() != ModeList {
			t.Fatalf("mode = %v, want ModeList", m.Mode())
		}
		if !strings.Contains(m.View(), "No .md files found") {
			t.Errorf("expected empty-state message in view:\n%s", m.View())
		}
	})

	t.Run("read error reports status and stays in ModeList", func(t *testing.T) {
		m := NewModel(Config{
			InitialMode: ModeList,
			Dir:         "/tmp",
			Entries:     []files.Entry{{Name: "broken.md", Path: "/tmp/broken.md"}},
			RenderFunc:  stubRender,
			ReadFunc: func(string) (string, bool, error) {
				return "", false, errors.New("permission denied")
			},
		})

		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = next.(Model)
		if m.Mode() != ModeList {
			t.Fatalf("mode = %v, want ModeList", m.Mode())
		}
		if !strings.Contains(m.StatusMessage(), "permission denied") {
			t.Fatalf("statusMsg = %q, want permission denied", m.StatusMessage())
		}
	})
}

func TestReadOnlyMarkDocBehavior(t *testing.T) {
	m := NewModel(Config{
		InitialMode: ModeRead,
		Title:       "mark-doc",
		RawContent:  "# Guide",
		ReadOnly:    true,
		RenderFunc:  stubRender,
	})

	// Pressing 'e' must be blocked in read-only mode.
	next, cmd := m.Update(keyRune('e'))
	m = next.(Model)
	if cmd != nil {
		t.Fatal("expected nil cmd on 'e' in read-only mode")
	}
	if m.Mode() != ModeRead {
		t.Fatalf("mode = %v, want ModeRead", m.Mode())
	}
	if !strings.Contains(m.StatusMessage(), "Read-only") {
		t.Errorf("statusMsg = %q, want Read-only notice", m.StatusMessage())
	}

	// Pressing Esc quits when in standalone read-only mark-doc view.
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("expected quit cmd on Esc in read-only mark-doc")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg from Esc cmd")
	}
}

func TestResizeRerendersOnlyWhenWidthChanges(t *testing.T) {
	calls := 0
	countingRender := func(content string, _ int) (string, error) {
		calls++
		return content, nil
	}

	m := NewModel(Config{
		InitialMode: ModeRead,
		Title:       "notes.md",
		RawContent:  "# Notes",
		RenderFunc:  countingRender,
	})
	if calls != 1 {
		t.Fatalf("initial render calls = %d, want 1", calls)
	}

	// First resize to width 100 -> wrapWidth 98 (different from DefaultWidth 80).
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	if calls != 2 {
		t.Fatalf("render calls after width change = %d, want 2", calls)
	}

	// Height-only resize keeps wrapWidth 98 -> must not re-render.
	next, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = next.(Model)
	if calls != 2 {
		t.Fatalf("render calls after height-only resize = %d, want 2", calls)
	}
}

func TestRenderFallbackAndQuitKeys(t *testing.T) {
	m := NewModel(Config{
		InitialMode: ModeRead,
		Title:       "notes.md",
		RawContent:  "# Raw Fallback",
		RenderFunc: func(string, int) (string, error) {
			return "", errors.New("boom")
		},
	})

	if !strings.Contains(m.View(), "# Raw Fallback") {
		t.Errorf("expected raw fallback content in view:\n%s", m.View())
	}
	if !strings.Contains(m.StatusMessage(), "boom") {
		t.Errorf("expected render error in status message, got %q", m.StatusMessage())
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected quit cmd on Ctrl+C")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg on Ctrl+C")
	}
}
