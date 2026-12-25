package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) renderCurrentDocument(wrapWidth int) {
	if strings.TrimSpace(m.rawContent) == "" {
		m.rendered = ""
		m.renderedWidth = wrapWidth
		if m.readOnly {
			m.viewport.SetContent("")
		} else {
			m.viewport.SetContent(styleMuted.Render("  Empty file — press 'e' to start writing."))
		}
		return
	}

	out, err := m.renderFn(m.rawContent, wrapWidth)
	if err != nil {
		// Fall back gracefully to raw content rather than crashing the TUI.
		m.rendered = m.rawContent
		m.renderedWidth = wrapWidth
		m.viewport.SetContent(m.rawContent)
		m.setStatus("Render fallback: "+err.Error(), true)
		return
	}

	m.rendered = out
	m.renderedWidth = wrapWidth
	m.viewport.SetContent(out)
}

func (m Model) updateRead(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "b":
		if m.canReturnToList {
			m.mode = ModeList
			return m, nil
		}
		return m, nil

	case "esc":
		if m.canReturnToList {
			m.mode = ModeList
			return m, nil
		}
		if m.readOnly {
			return m, tea.Quit
		}
		return m, nil

	case "e":
		if m.readOnly {
			m.setStatus("Read-only view: editing is disabled", false)
			return m, nil
		}
		m.setStatus("Editor mode will be wired in Phase 4", false)
		return m, nil

	case "g", "home":
		m.viewport.GotoTop()
		return m, nil

	case "G", "end":
		m.viewport.GotoBottom()
		return m, nil
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) viewRead() string {
	return m.viewport.View()
}
