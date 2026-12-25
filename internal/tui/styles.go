package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	styleSelectedItem = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("57")).
				Padding(0, 1)

	styleNormalItem = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	styleMuted = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))

	styleBadgeList = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("232")).
			Background(lipgloss.Color("117")).
			Padding(0, 1)

	styleBadgeRead = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("232")).
			Background(lipgloss.Color("114")).
			Padding(0, 1)

	styleBadgeDoc = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("232")).
			Background(lipgloss.Color("183")).
			Padding(0, 1)

	styleBadgeEdit = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("232")).
			Background(lipgloss.Color("215")).
			Padding(0, 1)

	styleStatusBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("236"))

	styleStatusTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("255")).
				Background(lipgloss.Color("236")).
				Padding(0, 1)

	styleStatusHint = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	styleStatusNotice = lipgloss.NewStyle().
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("236")).
				Padding(0, 1)

	styleStatusError = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("203")).
				Background(lipgloss.Color("236")).
				Padding(0, 1)

	styleSuggestBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("235"))

	styleSuggestLabel = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("117")).
				Background(lipgloss.Color("235")).
				Padding(0, 1)

	styleSuggestActive = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("232")).
				Background(lipgloss.Color("215")).
				Padding(0, 1)

	styleSuggestItem = lipgloss.NewStyle().
				Foreground(lipgloss.Color("250")).
				Background(lipgloss.Color("235")).
				Padding(0, 1)

	styleSuggestHint = lipgloss.NewStyle().
				Foreground(lipgloss.Color("244")).
				Background(lipgloss.Color("235")).
				Padding(0, 1)
)

func (m Model) renderStatusBar() string {
	var badge string
	var title string
	var hints string

	switch m.mode {
	case ModeList:
		badge = styleBadgeList.Render("LIST")
		title = m.dir
		hints = "↑/↓ move · enter open · q quit"
	case ModeRead:
		if m.readOnly {
			badge = styleBadgeDoc.Render("DOC")
			hints = fmt.Sprintf("%3.0f%% · ↑/↓ scroll · q/esc quit", m.viewport.ScrollPercent()*100)
		} else {
			badge = styleBadgeRead.Render("READ")
			base := fmt.Sprintf("%3.0f%% · ↑/↓ scroll · e edit", m.viewport.ScrollPercent()*100)
			if m.canReturnToList {
				base += " · b list"
			}
			hints = base + " · q quit"
		}
		title = m.title
	case ModeEdit:
		badge = styleBadgeEdit.Render("EDIT")
		title = m.title
		if m.dirty {
			title += " *"
		}
		if m.hasSuggestions() {
			hints = "tab insert · ctrl+n/p cycle · ctrl+s save · esc back"
		} else {
			hints = "ctrl+s save · / snippets · esc back"
		}
	}

	left := badge + styleStatusTitle.Render(title)

	var right string
	if m.statusMsg != "" {
		if m.statusIsErr {
			right = styleStatusError.Render(m.statusMsg)
		} else {
			right = styleStatusNotice.Render(m.statusMsg)
		}
	} else {
		right = styleStatusHint.Render(hints)
	}

	width := m.width
	if width <= 0 {
		return left + " " + right
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return styleStatusBar.Width(width).Render(left + " " + right)
	}

	filler := styleStatusBar.Render(strings.Repeat(" ", gap))
	return left + filler + right
}
