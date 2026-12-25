# Markdown Quick Reference (`mul --mark-doc`)

A concise syntax guide for reading and writing Markdown inside `mul`.

## Headings

```markdown
# Heading 1
## Heading 2
### Heading 3
```

## Emphasis & Inline Code

| Syntax | Result |
|---|---|
| `**bold**` | **bold** |
| `*italic*` | *italic* |
| `***bold italic***` | ***bold italic*** |
| `~~strikethrough~~` | ~~strikethrough~~ |
| `` `inline code` `` | `inline code` |

## Lists & Task Lists

```markdown
- Unordered item
- Another item
  - Nested item

1. First step
2. Second step

- [ ] Pending task
- [x] Completed task
```

## Links & Images

```markdown
[Link text](https://example.com)
![Alt text](path/to/image.png)
```

## Code Blocks

Wrap code in triple backticks with an optional language name:

````markdown
```go
package main

import "fmt"

func main() {
    fmt.Println("hello mul")
}
```
````

## Blockquotes & Horizontal Rules

```markdown
> Key note or callout text.

---
```

## Tables

```markdown
| Column A | Column B |
|---|---|
| Value 1 | Value 2 |
```

## `mul` Editor Slash Triggers

While editing in `mul`, type a slash trigger and press `Tab` to insert the snippet (`Ctrl+N` / `Ctrl+P` to cycle suggestions):

| Trigger | Inserts |
|---|---|
| `/h1`, `/h2`, `/h3` | Heading level 1–3 |
| `/bold`, `/italic` | Bold or italic emphasis |
| `/code` | Fenced code block |
| `/link`, `/img` | Link or image template |
| `/list`, `/todo` | Bullet item or task checklist |
| `/quote`, `/hr` | Blockquote or horizontal rule |
| `/table` | Two-column Markdown table |
