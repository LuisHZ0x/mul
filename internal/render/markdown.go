package render

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
)

const (
	// DefaultWidth is used when the caller does not know the terminal width yet.
	DefaultWidth = 80
	// MinWidth prevents degenerate wrapping on extremely narrow viewports.
	MinWidth = 20
)

// Options controls how Markdown content is rendered for the terminal.
type Options struct {
	// Width is the target word-wrap width in columns. Values <= 0 use DefaultWidth.
	Width int
	// Style selects a Glamour standard style (e.g. "dark", "light", "notty").
	// When empty, Glamour's environment/auto style detection is used.
	Style string
}

// Markdown renders raw Markdown text into terminal-styled output wrapped to width.
func Markdown(content string, width int) (string, error) {
	return MarkdownWithOptions(content, Options{Width: width})
}

// MarkdownWithOptions renders raw Markdown text using explicit rendering options.
func MarkdownWithOptions(content string, opts Options) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", nil
	}

	wrapWidth := normalizeWidth(opts.Width)

	termOpts := []glamour.TermRendererOption{
		glamour.WithWordWrap(wrapWidth),
	}
	if opts.Style != "" {
		termOpts = append(termOpts, glamour.WithStandardStyle(opts.Style))
	} else {
		termOpts = append(termOpts, glamour.WithEnvironmentConfig())
	}

	renderer, err := glamour.NewTermRenderer(termOpts...)
	if err != nil {
		return "", fmt.Errorf("create markdown renderer: %w", err)
	}

	rendered, err := renderer.Render(content)
	if err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	return strings.TrimRight(rendered, "\n"), nil
}

func normalizeWidth(width int) int {
	if width <= 0 {
		return DefaultWidth
	}
	if width < MinWidth {
		return MinWidth
	}
	return width
}
