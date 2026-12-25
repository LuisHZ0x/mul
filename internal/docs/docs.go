package docs

import _ "embed"

//go:embed markdoc.md
var markdoc string

// MarkdownGuide returns the embedded Markdown reference displayed by `mul --mark-doc`.
func MarkdownGuide() string {
	return markdoc
}
