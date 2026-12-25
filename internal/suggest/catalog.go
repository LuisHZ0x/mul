package suggest

// Snippet describes a single Markdown syntax completion entry.
type Snippet struct {
	Trigger      string   // Explicit slash command trigger (e.g. "/code")
	LinePrefixes []string // Optional line-start Markdown prefixes (e.g. "```")
	Label        string   // Short human-readable label for the suggestion bar
	Insert       string   // Markdown text inserted when accepted
}

var defaultCatalog = []Snippet{
	{
		Trigger:      "/h1",
		LinePrefixes: []string{"#"},
		Label:        "Heading 1",
		Insert:       "# ",
	},
	{
		Trigger:      "/h2",
		LinePrefixes: []string{"##"},
		Label:        "Heading 2",
		Insert:       "## ",
	},
	{
		Trigger:      "/h3",
		LinePrefixes: []string{"###"},
		Label:        "Heading 3",
		Insert:       "### ",
	},
	{
		Trigger: "/bold",
		Label:   "Bold",
		Insert:  "**bold**",
	},
	{
		Trigger: "/italic",
		Label:   "Italic",
		Insert:  "*italic*",
	},
	{
		Trigger:      "/code",
		LinePrefixes: []string{"```"},
		Label:        "Code block",
		Insert:       "```\n\n```",
	},
	{
		Trigger:      "/link",
		LinePrefixes: []string{"["},
		Label:        "Link",
		Insert:       "[text](https://)",
	},
	{
		Trigger:      "/img",
		LinePrefixes: []string{"!["},
		Label:        "Image",
		Insert:       "![alt](path)",
	},
	{
		Trigger:      "/list",
		LinePrefixes: []string{"-"},
		Label:        "Bullet item",
		Insert:       "- ",
	},
	{
		Trigger:      "/todo",
		LinePrefixes: []string{"- [ ]"},
		Label:        "Task item",
		Insert:       "- [ ] ",
	},
	{
		Trigger:      "/quote",
		LinePrefixes: []string{">"},
		Label:        "Blockquote",
		Insert:       "> ",
	},
	{
		Trigger:      "/hr",
		LinePrefixes: []string{"---"},
		Label:        "Divider",
		Insert:       "---",
	},
	{
		Trigger:      "/table",
		LinePrefixes: []string{"|"},
		Label:        "Table",
		Insert:       "| Column A | Column B |\n|---|---|\n| Value 1 | Value 2 |",
	},
}

// DefaultCatalog returns a copy of the built-in Markdown snippet catalog.
func DefaultCatalog() []Snippet {
	out := make([]Snippet, len(defaultCatalog))
	copy(out, defaultCatalog)
	return out
}
