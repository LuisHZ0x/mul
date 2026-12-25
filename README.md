# mul

A KISS Linux terminal TUI for browsing, reading, and editing Markdown files without leaving the terminal.

`mul` compiles to a single static Go binary, embeds a built-in Markdown syntax reference (`mul --mark-doc`), and provides lightweight trigger-based syntax snippets in a fixed bar inside the editor.

## Quick Start

Requires Go `1.27+`.

```bash
# Clone and install the `mul` binary into $(go env GOPATH)/bin
git clone git@github.com:LuisHZ0x/mul.git
cd mul
go install ./cmd/mul

# Or build locally
go build -o mul ./cmd/mul
```

## Usage

| Command | Behavior |
|---|---|
| `mul` | Browse `.md` / `.markdown` files in the current directory |
| `mul <dir>` | Browse Markdown files in `<dir>` |
| `mul <file.md>` | Open `<file.md>` directly (or prepare a new empty file ready to edit and save) |
| `mul --mark-doc` | Open the built-in Markdown syntax reference in read-only mode |
| `mul --help` / `mul --version` | Print usage or version information |

## Keybindings

| Mode | Key | Action |
|---|---|---|
| Global | `Ctrl+C` | Quit cleanly and restore terminal state |
| List | `↑/↓`, `j/k`, `g/G` | Move selection |
| List | `Enter` | Open selected Markdown file |
| List | `q` | Quit |
| Read | `↑/↓`, `j/k`, `PgUp/PgDn`, `g/G` | Scroll rendered Markdown |
| Read | `e` | Switch to Edit mode (disabled in `--mark-doc`) |
| Read | `b` / `Esc` | Return to List (or quit from `--mark-doc` on `Esc`) |
| Read | `q` | Quit |
| Edit | `Ctrl+S` | Save atomically to disk and re-render |
| Edit | `Tab` | Insert highlighted syntax snippet (when suggestion bar is active) |
| Edit | `Ctrl+N` / `Ctrl+P` | Cycle active syntax suggestions |
| Edit | `Esc` | Return to Read (press twice if unsaved changes exist to discard) |

## Editor Syntax Suggestions

While editing, `mul` shows a 1-line `SNIPPETS` bar directly above the status bar whenever you type a slash command (at line start or after whitespace) or a line-start Markdown symbol (`#`, `` ` ``, `-`, `>`, `[`, `!`, `|`). `Enter` always inserts a normal newline; only `Tab` expands the highlighted snippet.

| Trigger | Snippet |
|---|---|
| `/h1`, `/h2`, `/h3` | Headings (`# `, `## `, `### `) |
| `/bold`, `/italic` | `**bold**`, `*italic*` |
| `/code` | Fenced code block (places cursor inside the block) |
| `/link`, `/img` | `[text](https://)`, `![alt](path)` |
| `/list`, `/todo` | `- `, `- [ ] ` |
| `/quote`, `/hr` | `> `, `---` |
| `/table` | Two-column Markdown table |

## Architecture

```text
cmd/mul/           CLI flag/argument resolution, TTY check, Bubble Tea bootstrap
internal/docs/     Embedded markdoc.md reference via //go:embed
internal/files/    Flat .md discovery, UTF-8 read, atomic temp+rename save
internal/render/   Width-aware terminal Markdown renderer (Glamour)
internal/suggest/  Static snippet catalog, rune-safe trigger matching, expansion
internal/tui/      Elm state machine (List, Read, Edit) + fixed suggestion/status bars
```

## Development & Verification

```bash
go test -race ./...
go vet ./...
```
