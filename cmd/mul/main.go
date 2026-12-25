package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"mul/internal/docs"
	"mul/internal/files"
	"mul/internal/tui"
)

const version = "0.1.0-dev"

type launchKind int

const (
	launchRunTUI launchKind = iota
	launchPrintExit
)

type launchPlan struct {
	kind   launchKind
	output string
	tuiCfg tui.Config
}

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "mul: cannot determine working directory: %v\n", err)
		os.Exit(1)
	}

	plan, err := resolveLaunch(os.Args[1:], cwd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mul: %v\n", err)
		os.Exit(1)
	}

	if plan.kind == launchPrintExit {
		fmt.Fprint(os.Stdout, plan.output)
		return
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintln(os.Stderr, "mul: interactive terminal (TTY) required")
		os.Exit(1)
	}

	if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
		plan.tuiCfg.InitialWidth = w
		plan.tuiCfg.InitialHeight = h
	}

	program := tea.NewProgram(tui.NewModel(plan.tuiCfg), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mul: %v\n", err)
		os.Exit(1)
	}
}

func resolveLaunch(args []string, cwd string) (launchPlan, error) {
	fs := flag.NewFlagSet("mul", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		showMarkDoc bool
		showVersion bool
		showHelp    bool
	)

	fs.BoolVar(&showMarkDoc, "mark-doc", false, "Open the built-in Markdown syntax reference")
	fs.BoolVar(&showVersion, "version", false, "Print mul version")
	fs.BoolVar(&showVersion, "v", false, "Print mul version")
	fs.BoolVar(&showHelp, "help", false, "Show usage help")
	fs.BoolVar(&showHelp, "h", false, "Show usage help")

	if err := fs.Parse(args); err != nil {
		return launchPlan{}, fmt.Errorf("%w\n\n%s", err, usageText())
	}

	if showHelp {
		return launchPlan{kind: launchPrintExit, output: usageText()}, nil
	}
	if showVersion {
		return launchPlan{kind: launchPrintExit, output: fmt.Sprintf("mul %s\n", version)}, nil
	}

	pos := fs.Args()

	if showMarkDoc {
		if len(pos) > 0 {
			return launchPlan{}, errors.New("--mark-doc does not accept file or directory arguments")
		}
		return launchPlan{
			kind: launchRunTUI,
			tuiCfg: tui.Config{
				InitialMode: tui.ModeRead,
				Title:       "mark-doc",
				RawContent:  docs.MarkdownGuide(),
				ReadOnly:    true,
			},
		}, nil
	}

	if len(pos) > 1 {
		return launchPlan{}, errors.New("expected at most one file or directory argument")
	}

	target := cwd
	if len(pos) == 1 {
		target = pos[0]
		if !filepath.IsAbs(target) {
			target = filepath.Join(cwd, target)
		}
	}

	info, err := os.Stat(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Prepare a new empty Markdown document ready for editing and saving.
			return launchPlan{
				kind: launchRunTUI,
				tuiCfg: tui.Config{
					InitialMode: tui.ModeRead,
					FilePath:    target,
					Title:       filepath.Base(target),
					RawContent:  "",
				},
			}, nil
		}
		return launchPlan{}, fmt.Errorf("access %q: %w", target, err)
	}

	if info.IsDir() {
		entries, err := files.ListMarkdown(target)
		if err != nil {
			return launchPlan{}, err
		}
		return launchPlan{
			kind: launchRunTUI,
			tuiCfg: tui.Config{
				InitialMode: tui.ModeList,
				Dir:         target,
				Entries:     entries,
			},
		}, nil
	}

	content, _, err := files.Read(target)
	if err != nil {
		return launchPlan{}, err
	}

	return launchPlan{
		kind: launchRunTUI,
		tuiCfg: tui.Config{
			InitialMode: tui.ModeRead,
			FilePath:    target,
			Title:       filepath.Base(target),
			RawContent:  content,
		},
	}, nil
}

func usageText() string {
	return `mul — KISS terminal Markdown reader & editor

Usage:
  mul                  Browse Markdown files in the current directory
  mul <directory>      Browse Markdown files in <directory>
  mul <file.md>        Open (or create) a Markdown file directly
  mul --mark-doc       Open the built-in Markdown syntax reference

Flags:
  --mark-doc           Show built-in Markdown reference in read-only mode
  -h, --help           Show this help message
  -v, --version        Show version information
`
}
