package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/glamour"

	"mul/internal/docs"
)

func TestNormalizeWidth(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero falls back to default", input: 0, want: DefaultWidth},
		{name: "negative falls back to default", input: -10, want: DefaultWidth},
		{name: "too narrow clamps to minimum", input: 8, want: MinWidth},
		{name: "exact minimum preserved", input: MinWidth, want: MinWidth},
		{name: "normal terminal width preserved", input: 100, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeWidth(tt.input); got != tt.want {
				t.Fatalf("normalizeWidth(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestResolveStyle(t *testing.T) {
	tests := []struct {
		name         string
		glamourStyle string
		colorFGBG    string
		want         string
	}{
		{name: "defaults to dark when unset", want: "dark"},
		{name: "respects explicit GLAMOUR_STYLE", glamourStyle: "dracula", want: "dracula"},
		{name: "ignores auto to prevent OSC 11 deadlock", glamourStyle: "auto", want: "dark"},
		{name: "detects light background from COLORFGBG", colorFGBG: "0;15", want: "light"},
		{name: "detects dark background from COLORFGBG", colorFGBG: "15;0", want: "dark"},
		{name: "detects dark gray ANSI 8 as dark", colorFGBG: "15;8", want: "dark"},
		{name: "handles 3-part COLORFGBG", colorFGBG: "0;default;15", want: "light"},
		{name: "falls back to dark on malformed COLORFGBG", colorFGBG: "invalid", want: "dark"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GLAMOUR_STYLE", tt.glamourStyle)
			t.Setenv("COLORFGBG", tt.colorFGBG)
			if got := ResolveStyle(); got != tt.want {
				t.Fatalf("ResolveStyle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMarkdownWithOptions(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		opts         Options
		wantEmpty    bool
		wantContains []string
	}{
		{
			name:      "empty input returns empty output",
			input:     "   \n\t  ",
			opts:      Options{Width: 80, Style: "notty"},
			wantEmpty: true,
		},
		{
			name:         "renders heading and paragraph",
			input:        "# Hello Mul\n\nSimple terminal reader.",
			opts:         Options{Width: 80, Style: "notty"},
			wantContains: []string{"Hello Mul", "Simple terminal reader."},
		},
		{
			name:         "renders list and inline code",
			input:        "- First item\n- Run `mul --mark-doc`",
			opts:         Options{Width: 60, Style: "notty"},
			wantContains: []string{"First item", "mul --mark-doc"},
		},
		{
			name:         "renders fenced code block",
			input:        "```go\nfmt.Println(\"hi\")\n```",
			opts:         Options{Width: 80, Style: "notty"},
			wantContains: []string{"fmt.Println"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MarkdownWithOptions(tt.input, tt.opts)
			if err != nil {
				t.Fatalf("MarkdownWithOptions() unexpected error: %v", err)
			}
			if tt.wantEmpty {
				if got != "" {
					t.Fatalf("got %q, want empty string", got)
				}
				return
			}
			if strings.TrimSpace(got) == "" {
				t.Fatal("rendered output is unexpectedly empty")
			}
			for _, sub := range tt.wantContains {
				if !strings.Contains(got, sub) {
					t.Errorf("rendered output missing %q:\n%s", sub, got)
				}
			}
		})
	}

	t.Run("rejects unknown style", func(t *testing.T) {
		if _, err := MarkdownWithOptions("# Hi", Options{Width: 80, Style: "nonexistent-style-xyz"}); err == nil {
			t.Fatal("expected error for unknown style, got nil")
		}
	})

	t.Run("wraps long paragraph tighter at narrow width", func(t *testing.T) {
		longText := strings.Repeat("markdown ", 25)
		wide, err := MarkdownWithOptions(longText, Options{Width: 100, Style: "notty"})
		if err != nil {
			t.Fatalf("wide render error: %v", err)
		}
		narrow, err := MarkdownWithOptions(longText, Options{Width: 30, Style: "notty"})
		if err != nil {
			t.Fatalf("narrow render error: %v", err)
		}

		wideLines := len(strings.Split(wide, "\n"))
		narrowLines := len(strings.Split(narrow, "\n"))
		if narrowLines <= wideLines {
			t.Fatalf("expected narrow render (%d lines) to have more lines than wide render (%d lines)", narrowLines, wideLines)
		}
	})

	t.Run("renders embedded mark-doc guide cleanly", func(t *testing.T) {
		got, err := Markdown(docs.MarkdownGuide(), 80)
		if err != nil {
			t.Fatalf("Markdown(docs.MarkdownGuide()) error: %v", err)
		}
		if !strings.Contains(got, "Markdown Quick Reference") {
			t.Errorf("rendered mark-doc missing title:\n%s", got)
		}
	})
}

func BenchmarkMarkdownCached(b *testing.B) {
	guide := docs.MarkdownGuide()
	// Warm the cache once before timing repeated renders.
	if _, err := MarkdownWithOptions(guide, Options{Width: 100, Style: "dark"}); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := MarkdownWithOptions(guide, Options{Width: 100, Style: "dark"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarkdownUncached(b *testing.B) {
	guide := docs.MarkdownGuide()
	for b.Loop() {
		tr, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle("dark"),
			glamour.WithWordWrap(100),
		)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := tr.Render(guide); err != nil {
			b.Fatal(err)
		}
	}
}
