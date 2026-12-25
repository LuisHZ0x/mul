package docs

import (
	"strings"
	"testing"
)

func TestMarkdownGuide(t *testing.T) {
	guide := MarkdownGuide()
	if strings.TrimSpace(guide) == "" {
		t.Fatal("MarkdownGuide() returned empty content")
	}

	requiredSections := []string{
		"## Headings",
		"## Emphasis",
		"## Lists",
		"## Links",
		"## Code Blocks",
		"## Blockquotes",
		"## Tables",
		"/code",
	}

	for _, section := range requiredSections {
		t.Run("contains "+section, func(t *testing.T) {
			if !strings.Contains(guide, section) {
				t.Errorf("MarkdownGuide() missing expected section %q", section)
			}
		})
	}
}
