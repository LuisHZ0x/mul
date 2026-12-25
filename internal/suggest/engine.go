package suggest

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Result holds the active suggestion matches and the rune range in the current
// line that accepting a suggestion should replace.
type Result struct {
	Query        string
	ReplaceStart int
	ReplaceEnd   int
	Items        []Snippet
}

// Engine evaluates editor line state against a static catalog of snippets.
type Engine struct {
	catalog []Snippet
}

// NewEngine creates a suggestion engine backed by the default Markdown catalog.
func NewEngine() *Engine {
	return NewEngineWithCatalog(DefaultCatalog())
}

// NewEngineWithCatalog creates a suggestion engine with a custom snippet list.
func NewEngineWithCatalog(catalog []Snippet) *Engine {
	copied := make([]Snippet, len(catalog))
	copy(copied, catalog)
	return &Engine{catalog: copied}
}

// Match inspects line up to cursorCol (a rune offset) and returns any matching
// syntax suggestions. Slash triggers work at line start or after whitespace;
// Markdown symbol prefixes match only at the start of a line.
func (e *Engine) Match(line string, cursorCol int) Result {
	runes := []rune(line)
	if cursorCol < 0 {
		cursorCol = 0
	}
	if cursorCol > len(runes) {
		cursorCol = len(runes)
	}
	if cursorCol == 0 {
		return Result{}
	}

	before := runes[:cursorCol]

	// 1. Check for a slash trigger token at line start or after whitespace.
	tokenStart := lastTokenStart(before)
	token := string(before[tokenStart:])
	if strings.HasPrefix(token, "/") {
		return e.matchSlash(token, tokenStart, cursorCol)
	}

	// 2. Check for line-start Markdown syntax prefixes (ignoring leading spaces/tabs).
	leadStart := firstNonSpace(before)
	if leadStart == tokenStart && leadStart < cursorCol {
		return e.matchLinePrefix(token, leadStart, cursorCol)
	}

	return Result{}
}

func (e *Engine) matchSlash(token string, start, end int) Result {
	query := strings.ToLower(token)
	matches := make([]Snippet, 0)
	for _, s := range e.catalog {
		if strings.HasPrefix(strings.ToLower(s.Trigger), query) {
			matches = append(matches, s)
		}
	}
	if len(matches) == 0 {
		return Result{}
	}
	return Result{
		Query:        token,
		ReplaceStart: start,
		ReplaceEnd:   end,
		Items:        matches,
	}
}

func (e *Engine) matchLinePrefix(token string, start, end int) Result {
	matches := make([]Snippet, 0)
	for _, s := range e.catalog {
		for _, prefix := range s.LinePrefixes {
			if strings.HasPrefix(prefix, token) {
				matches = append(matches, s)
				break
			}
		}
	}
	if len(matches) == 0 {
		return Result{}
	}
	return Result{
		Query:        token,
		ReplaceStart: start,
		ReplaceEnd:   end,
		Items:        matches,
	}
}

// Apply replaces the matched rune span in line with the chosen snippet's text
// and returns the updated line along with the new rune cursor offset.
func Apply(line string, res Result, index int) (newLine string, newCursorCol int, ok bool) {
	if index < 0 || index >= len(res.Items) {
		return line, 0, false
	}

	runes := []rune(line)
	if res.ReplaceStart < 0 || res.ReplaceEnd < res.ReplaceStart || res.ReplaceEnd > len(runes) {
		return line, 0, false
	}

	insert := res.Items[index].Insert
	updated := string(runes[:res.ReplaceStart]) + insert + string(runes[res.ReplaceEnd:])
	newCursorCol = res.ReplaceStart + utf8.RuneCountInString(insert)

	return updated, newCursorCol, true
}

func lastTokenStart(runes []rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if unicode.IsSpace(runes[i]) {
			return i + 1
		}
	}
	return 0
}

func firstNonSpace(runes []rune) int {
	for i, r := range runes {
		if !unicode.IsSpace(r) {
			return i
		}
	}
	return len(runes)
}
