package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"mul/internal/render"
	"mul/internal/suggest"
)

func newEditorModel() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = "Write Markdown here... (type / for syntax snippets)"
	ta.Prompt = ""
	ta.ShowLineNumbers = true
	ta.CharLimit = 0
	ta.MaxHeight = 0
	ta.MaxWidth = 0
	ta.SetWidth(render.DefaultWidth)
	ta.SetHeight(defaultViewportHeight)
	return ta
}

func (m *Model) enterEditMode() tea.Cmd {
	m.mode = ModeEdit
	m.dirty = false
	m.confirmDiscard = false
	m.suggestions = suggest.Result{}
	m.suggestIndex = 0

	m.editor.SetValue(m.rawContent)
	m.moveEditorCursorTo(0, 0)
	m.resizeEditor()
	return m.editor.Focus()
}

func (m *Model) exitEditMode() {
	m.editor.Blur()
	m.mode = ModeRead
	m.dirty = false
	m.confirmDiscard = false
	m.suggestions = suggest.Result{}
	m.suggestIndex = 0
	if wrapWidth := m.markdownWrapWidth(); m.renderedWidth != wrapWidth {
		m.renderCurrentDocument(wrapWidth)
	}
}

func (m Model) hasSuggestions() bool {
	return len(m.suggestions.Items) > 0
}

func (m *Model) resizeEditor() {
	edWidth := m.width
	if edWidth <= 0 {
		edWidth = render.DefaultWidth
	}
	edHeight := m.contentHeight()
	if m.mode == ModeEdit && m.hasSuggestions() && edHeight > 1 {
		// Reserve 1 row directly above the status bar for the fixed suggestion strip.
		edHeight--
	}
	m.editor.SetWidth(edWidth)
	m.editor.SetHeight(edHeight)
}

func (m Model) updateEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key != "esc" {
		m.confirmDiscard = false
	}

	switch key {
	case "esc":
		if !m.dirty {
			m.exitEditMode()
			return m, nil
		}
		if !m.confirmDiscard {
			m.confirmDiscard = true
			m.setStatus("Unsaved changes — press Esc again to discard or Ctrl+S to save", false)
			return m, nil
		}
		m.exitEditMode()
		m.setStatus("Changes discarded", false)
		return m, nil

	case "ctrl+s":
		content := m.editor.Value()
		if err := m.saveFn(m.filePath, content); err != nil {
			m.setStatus("Save failed: "+err.Error(), true)
			return m, nil
		}
		m.rawContent = content
		m.dirty = false
		m.confirmDiscard = false
		m.renderCurrentDocument(m.markdownWrapWidth())
		m.setStatus("Saved "+m.title, false)
		return m, nil

	case "ctrl+n":
		if m.hasSuggestions() {
			m.suggestIndex = (m.suggestIndex + 1) % len(m.suggestions.Items)
			return m, nil
		}

	case "ctrl+p":
		if m.hasSuggestions() {
			m.suggestIndex--
			if m.suggestIndex < 0 {
				m.suggestIndex = len(m.suggestions.Items) - 1
			}
			return m, nil
		}

	case "tab":
		if m.hasSuggestions() {
			m.acceptSuggestion()
			return m, nil
		}
	}

	hadSuggestions := m.hasSuggestions()

	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	val := m.editor.Value()
	m.dirty = val != m.rawContent
	m.refreshSuggestions(val)
	if m.hasSuggestions() != hadSuggestions {
		m.resizeEditor()
	}
	return m, cmd
}

func (m *Model) refreshSuggestions(content string) {
	if m.suggester == nil {
		return
	}

	line, ok := lineAt(content, m.editor.Line())
	if !ok {
		m.suggestions = suggest.Result{}
		m.suggestIndex = 0
		return
	}

	info := m.editor.LineInfo()
	col := info.StartColumn + info.CharOffset
	res := m.suggester.Match(line, col)

	if res.Query != m.suggestions.Query || len(res.Items) != len(m.suggestions.Items) {
		m.suggestIndex = 0
	} else if m.suggestIndex >= len(res.Items) {
		m.suggestIndex = 0
	}
	m.suggestions = res
}

func lineAt(s string, row int) (string, bool) {
	if row < 0 {
		return "", false
	}
	start := 0
	for current := 0; current < row; current++ {
		idx := strings.IndexByte(s[start:], '\n')
		if idx < 0 {
			return "", false
		}
		start += idx + 1
	}
	if end := strings.IndexByte(s[start:], '\n'); end >= 0 {
		return s[start : start+end], true
	}
	return s[start:], true
}

func (m *Model) acceptSuggestion() {
	if !m.hasSuggestions() {
		return
	}

	lines := strings.Split(m.editor.Value(), "\n")
	row := m.editor.Line()
	if row < 0 || row >= len(lines) {
		return
	}

	chosen := m.suggestions.Items[m.suggestIndex]
	newLine, newCol, ok := suggest.Apply(lines[row], m.suggestions, m.suggestIndex)
	if !ok {
		return
	}

	lines[row] = newLine
	updated := strings.Join(lines, "\n")
	m.editor.SetValue(updated)

	targetRow, targetCol := targetCursorAfterInsert(row, newCol, chosen.Insert)
	m.moveEditorCursorTo(targetRow, targetCol)

	m.dirty = m.editor.Value() != m.rawContent
	m.suggestions = suggest.Result{}
	m.suggestIndex = 0
	m.resizeEditor()
}

func targetCursorAfterInsert(row, endCol int, inserted string) (int, int) {
	parts := strings.Split(inserted, "\n")
	if len(parts) == 1 {
		return row, endCol
	}
	// For 3-line fenced templates like "```\n\n```", place the cursor inside the empty middle line.
	if len(parts) == 3 && parts[1] == "" {
		return row + 1, 0
	}
	lastLine := parts[len(parts)-1]
	return row + len(parts) - 1, utf8.RuneCountInString(lastLine)
}

func (m *Model) moveEditorCursorTo(targetRow, targetCol int) {
	if targetRow < 0 {
		targetRow = 0
	}
	maxRow := m.editor.LineCount() - 1
	if maxRow < 0 {
		maxRow = 0
	}
	if targetRow > maxRow {
		targetRow = maxRow
	}

	for m.editor.Line() > targetRow {
		m.editor.CursorUp()
	}
	for m.editor.Line() < targetRow {
		m.editor.CursorDown()
	}
	m.editor.SetCursor(targetCol)
}

func (m Model) viewEdit() string {
	view := m.editor.View()
	if !m.hasSuggestions() {
		return view
	}
	return view + "\n" + m.renderSuggestionBar()
}

func (m Model) renderSuggestionBar() string {
	const maxVisibleItems = 5

	items := m.suggestions.Items
	start := 0
	if m.suggestIndex >= maxVisibleItems {
		start = m.suggestIndex - maxVisibleItems + 1
	}
	end := start + maxVisibleItems
	if end > len(items) {
		end = len(items)
	}

	label := styleSuggestLabel.Render("SNIPPETS")
	counter := ""
	if len(items) > maxVisibleItems {
		counter = styleSuggestHint.Render(fmt.Sprintf("(%d/%d)", m.suggestIndex+1, len(items)))
	}

	budget := m.width
	parts := []string{label}
	used := lipgloss.Width(label)
	if counter != "" {
		used += lipgloss.Width(counter) + 1
	}

	for i := start; i < end; i++ {
		s := items[i]
		chipText := fmt.Sprintf("%s %s", s.Trigger, s.Label)
		var chip string
		if i == m.suggestIndex {
			chip = styleSuggestActive.Render(chipText)
		} else {
			chip = styleSuggestItem.Render(chipText)
		}

		chipW := lipgloss.Width(chip) + 1
		if budget > 0 && i > start && used+chipW > budget {
			break
		}
		parts = append(parts, chip)
		used += chipW
	}

	if counter != "" {
		parts = append(parts, counter)
	}

	row := strings.Join(parts, " ")
	if m.width > 0 {
		gap := m.width - lipgloss.Width(row)
		if gap > 0 {
			row += styleSuggestBar.Render(strings.Repeat(" ", gap))
		}
		return styleSuggestBar.MaxWidth(m.width).MaxHeight(1).Render(row)
	}
	return styleSuggestBar.Render(row)
}
