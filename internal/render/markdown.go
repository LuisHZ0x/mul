package render

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/glamour"
)

const (
	// DefaultWidth is used when the caller does not know the terminal width yet.
	DefaultWidth = 80
	// MinWidth prevents degenerate wrapping on extremely narrow viewports.
	MinWidth = 20

	maxCachedRenderers = 8
)

// Options controls how Markdown content is rendered for the terminal.
type Options struct {
	// Width is the target word-wrap width in columns. Values <= 0 use DefaultWidth.
	Width int
	// Style selects a Glamour style name or JSON path (e.g. "dark", "light", "notty").
	// When empty, ResolveStyle() is used without probing the TTY via OSC 11.
	Style string
}

type rendererKey struct {
	style string
	width int
}

var (
	cacheMu       sync.Mutex
	rendererCache = make(map[rendererKey]*glamour.TermRenderer)
)

// Markdown renders raw Markdown text into terminal-styled output wrapped to width.
func Markdown(content string, width int) (string, error) {
	return MarkdownWithOptions(content, Options{Width: width})
}

// MarkdownWithOptions renders raw Markdown text using explicit rendering options.
// Underlying Glamour renderers are cached by (style, width) to avoid rebuilding
// the parser and highlighter on every render.
func MarkdownWithOptions(content string, opts Options) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", nil
	}

	wrapWidth := normalizeWidth(opts.Width)
	style := strings.TrimSpace(opts.Style)
	if style == "" || strings.EqualFold(style, "auto") {
		style = ResolveStyle()
	}

	cacheMu.Lock()
	defer cacheMu.Unlock()

	renderer, err := getOrCreateRendererLocked(style, wrapWidth)
	if err != nil {
		return "", err
	}

	rendered, err := renderer.Render(content)
	if err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	return strings.TrimRight(rendered, "\n"), nil
}

// ResolveStyle picks a Glamour style purely from environment variables so it
// never issues blocking OSC 11 terminal queries while Bubble Tea owns stdin.
func ResolveStyle() string {
	if envStyle := strings.TrimSpace(os.Getenv("GLAMOUR_STYLE")); envStyle != "" && !strings.EqualFold(envStyle, "auto") {
		return envStyle
	}
	if bg, ok := parseColorFGBG(os.Getenv("COLORFGBG")); ok {
		if !isDarkANSI(bg) {
			return "light"
		}
		return "dark"
	}
	return "dark"
}

func getOrCreateRendererLocked(style string, wrapWidth int) (*glamour.TermRenderer, error) {
	key := rendererKey{style: style, width: wrapWidth}
	if cached, ok := rendererCache[key]; ok {
		return cached, nil
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStylePath(style),
		glamour.WithWordWrap(wrapWidth),
	)
	if err != nil {
		return nil, fmt.Errorf("create markdown renderer: %w", err)
	}

	if len(rendererCache) >= maxCachedRenderers {
		clear(rendererCache)
	}
	rendererCache[key] = renderer
	return renderer, nil
}

func parseColorFGBG(val string) (int, bool) {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0, false
	}
	parts := strings.Split(val, ";")
	last := strings.TrimSpace(parts[len(parts)-1])
	n, err := strconv.Atoi(last)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func isDarkANSI(bg int) bool {
	return bg <= 6 || bg == 8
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
