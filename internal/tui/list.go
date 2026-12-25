package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "up", "k":
		if m.listIndex > 0 {
			m.listIndex--
			m.ensureListCursorVisible()
		}
		return m, nil

	case "down", "j":
		if m.listIndex < len(m.entries)-1 {
			m.listIndex++
			m.ensureListCursorVisible()
		}
		return m, nil

	case "g", "home":
		m.listIndex = 0
		m.listOffset = 0
		return m, nil

	case "G", "end":
		if len(m.entries) > 0 {
			m.listIndex = len(m.entries) - 1
			m.ensureListCursorVisible()
		}
		return m, nil

	case "enter":
		if len(m.entries) == 0 {
			return m, nil
		}
		entry := m.entries[m.listIndex]
		content, _, err := m.readFn(entry.Path)
		if err != nil {
			m.setStatus("Failed to open "+entry.Name+": "+err.Error(), true)
			return m, nil
		}
		m.filePath = entry.Path
		m.title = entry.Name
		m.rawContent = content
		m.readOnly = false
		m.canReturnToList = true
		m.mode = ModeRead
		m.renderCurrentDocument(m.markdownWrapWidth())
		m.viewport.GotoTop()
		return m, nil
	}

	return m, nil
}

func (m *Model) ensureListCursorVisible() {
	visible := m.listVisibleRows()
	if m.listIndex < m.listOffset {
		m.listOffset = m.listIndex
	}
	if m.listIndex >= m.listOffset+visible {
		m.listOffset = m.listIndex - visible + 1
	}
	if m.listOffset < 0 {
		m.listOffset = 0
	}
}

func (m Model) listVisibleRows() int {
	// Reserve 2 rows inside the list area for header + blank spacer line.
	rows := m.contentHeight() - 2
	if rows < 1 {
		return 1
	}
	return rows
}

func (m Model) viewList() string {
	totalHeight := m.contentHeight()

	headerText := fmt.Sprintf("mul — %s (%d markdown files)", m.dir, len(m.entries))
	header := styleHeader.Render(headerText)
	if m.width > 0 {
		header = styleHeader.Width(m.width).Render(headerText)
	}

	lines := make([]string, 0, totalHeight)
	lines = append(lines, header, "")

	if len(m.entries) == 0 {
		lines = append(lines, styleMuted.Render("  No .md files found in this directory."))
		lines = append(lines, styleMuted.Render("  Tip: run `mul notes.md` to create a new file, or `mul --mark-doc` for syntax help."))
	} else {
		visible := m.listVisibleRows()
		end := m.listOffset + visible
		if end > len(m.entries) {
			end = len(m.entries)
		}

		for i := m.listOffset; i < end; i++ {
			entry := m.entries[i]
			if i == m.listIndex {
				line := "▸ " + entry.Name
				if m.width > 0 {
					lines = append(lines, styleSelectedItem.Width(m.width).Render(line))
				} else {
					lines = append(lines, styleSelectedItem.Render(line))
				}
			} else {
				lines = append(lines, styleNormalItem.Render("  "+entry.Name))
			}
		}
	}

	for len(lines) < totalHeight {
		lines = append(lines, "")
	}
	if len(lines) > totalHeight {
		lines = lines[:totalHeight]
	}

	return strings.Join(lines, "\n")
}
