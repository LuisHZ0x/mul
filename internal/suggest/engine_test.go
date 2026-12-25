package suggest

import (
	"slices"
	"strings"
	"testing"

	"mul/internal/docs"
)

func TestEngineMatch(t *testing.T) {
	engine := NewEngine()

	tests := []struct {
		name         string
		line         string
		cursorCol    int
		wantTriggers []string
		wantStart    int
		wantEnd      int
	}{
		{
			name:         "empty line returns no matches",
			line:         "",
			cursorCol:    0,
			wantTriggers: nil,
		},
		{
			name:         "plain prose returns no matches",
			line:         "hello markdown world",
			cursorCol:    20,
			wantTriggers: nil,
		},
		{
			name:         "bare slash returns full catalog",
			line:         "/",
			cursorCol:    1,
			wantTriggers: allTriggers(DefaultCatalog()),
			wantStart:    0,
			wantEnd:      1,
		},
		{
			name:         "slash prefix filters matching snippets",
			line:         "/h",
			cursorCol:    2,
			wantTriggers: []string{"/h1", "/h2", "/h3", "/hr"},
			wantStart:    0,
			wantEnd:      2,
		},
		{
			name:         "slash matching is case insensitive",
			line:         "/CO",
			cursorCol:    3,
			wantTriggers: []string{"/code"},
			wantStart:    0,
			wantEnd:      3,
		},
		{
			name:         "slash works mid-line after whitespace",
			line:         "Check /li now",
			cursorCol:    9,
			wantTriggers: []string{"/link", "/list"},
			wantStart:    6,
			wantEnd:      9,
		},
		{
			name:         "slash inside url does not trigger",
			line:         "https://example.com/code",
			cursorCol:    24,
			wantTriggers: nil,
		},
		{
			name:         "slash inside file path does not trigger",
			line:         "docs/todo.md",
			cursorCol:    9,
			wantTriggers: nil,
		},
		{
			name:         "unknown slash command returns no matches",
			line:         "/unknown",
			cursorCol:    8,
			wantTriggers: nil,
		},
		{
			name:         "line-start hash matches all headings",
			line:         "#",
			cursorCol:    1,
			wantTriggers: []string{"/h1", "/h2", "/h3"},
			wantStart:    0,
			wantEnd:      1,
		},
		{
			name:         "line-start double hash narrows to h2 and h3",
			line:         "##",
			cursorCol:    2,
			wantTriggers: []string{"/h2", "/h3"},
			wantStart:    0,
			wantEnd:      2,
		},
		{
			name:         "line-start backticks match code block",
			line:         "``",
			cursorCol:    2,
			wantTriggers: []string{"/code"},
			wantStart:    0,
			wantEnd:      2,
		},
		{
			name:         "line-start dash matches list, todo, and divider",
			line:         "-",
			cursorCol:    1,
			wantTriggers: []string{"/list", "/todo", "/hr"},
			wantStart:    0,
			wantEnd:      1,
		},
		{
			name:         "line-start double dash narrows to divider",
			line:         "--",
			cursorCol:    2,
			wantTriggers: []string{"/hr"},
			wantStart:    0,
			wantEnd:      2,
		},
		{
			name:         "indented line-start prefix preserves indentation",
			line:         "  >",
			cursorCol:    3,
			wantTriggers: []string{"/quote"},
			wantStart:    2,
			wantEnd:      3,
		},
		{
			name:         "markdown symbol mid-line does not trigger passive prefix",
			line:         "item #",
			cursorCol:    6,
			wantTriggers: nil,
		},
		{
			name:         "utf8 multibyte text computes accurate rune span",
			line:         "Café /bo",
			cursorCol:    8,
			wantTriggers: []string{"/bold"},
			wantStart:    5,
			wantEnd:      8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := engine.Match(tt.line, tt.cursorCol)
			gotTriggers := allTriggers(res.Items)

			if !slices.Equal(gotTriggers, tt.wantTriggers) {
				t.Fatalf("triggers = %v, want %v", gotTriggers, tt.wantTriggers)
			}
			if len(tt.wantTriggers) > 0 {
				if res.ReplaceStart != tt.wantStart || res.ReplaceEnd != tt.wantEnd {
					t.Errorf("span = [%d:%d], want [%d:%d]", res.ReplaceStart, res.ReplaceEnd, tt.wantStart, tt.wantEnd)
				}
			}
		})
	}
}

func TestApply(t *testing.T) {
	engine := NewEngine()

	tests := []struct {
		name      string
		line      string
		cursorCol int
		pickIndex int
		wantLine  string
		wantCol   int
		wantOK    bool
	}{
		{
			name:      "expands slash trigger at line start",
			line:      "/h2",
			cursorCol: 3,
			pickIndex: 0,
			wantLine:  "## ",
			wantCol:   3,
			wantOK:    true,
		},
		{
			name:      "expands slash trigger mid-line preserving prefix and suffix",
			line:      "See /li for details",
			cursorCol: 7,
			pickIndex: 0,
			wantLine:  "See [text](https://) for details",
			wantCol:   20,
			wantOK:    true,
		},
		{
			name:      "expands utf8 line preserving multibyte characters",
			line:      "Café /bo!",
			cursorCol: 8,
			pickIndex: 0,
			wantLine:  "Café **bold**!",
			wantCol:   13,
			wantOK:    true,
		},
		{
			name:      "expands indented line-start prefix",
			line:      "  -",
			cursorCol: 3,
			pickIndex: 1, // /todo
			wantLine:  "  - [ ] ",
			wantCol:   8,
			wantOK:    true,
		},
		{
			name:      "rejects out-of-range selection index",
			line:      "/code",
			cursorCol: 5,
			pickIndex: 99,
			wantLine:  "/code",
			wantCol:   0,
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := engine.Match(tt.line, tt.cursorCol)
			gotLine, gotCol, ok := Apply(tt.line, res, tt.pickIndex)
			if ok != tt.wantOK {
				t.Fatalf("Apply() ok = %v, want %v", ok, tt.wantOK)
			}
			if gotLine != tt.wantLine {
				t.Errorf("Apply() line = %q, want %q", gotLine, tt.wantLine)
			}
			if gotCol != tt.wantCol {
				t.Errorf("Apply() cursorCol = %d, want %d", gotCol, tt.wantCol)
			}
		})
	}
}

func TestCatalogMatchesMarkdocReference(t *testing.T) {
	guide := docs.MarkdownGuide()
	for _, s := range DefaultCatalog() {
		t.Run("documented "+s.Trigger, func(t *testing.T) {
			if !strings.Contains(guide, "`"+s.Trigger+"`") {
				t.Errorf("snippet trigger %q is missing from internal/docs/markdoc.md", s.Trigger)
			}
		})
	}
}

func allTriggers(items []Snippet) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = s.Trigger
	}
	return out
}
