package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mul/internal/tui"
)

func TestResolveLaunch(t *testing.T) {
	dir := t.TempDir()
	notePath := filepath.Join(dir, "README.md")
	if err := os.WriteFile(notePath, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}

	subDir := filepath.Join(dir, "docs")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "guide.md"), []byte("# Guide\n"), 0o644); err != nil {
		t.Fatalf("write guide.md: %v", err)
	}

	tests := []struct {
		name     string
		args     []string
		wantErr  bool
		validate func(t *testing.T, plan launchPlan)
	}{
		{
			name: "help flag prints usage",
			args: []string{"--help"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.kind != launchPrintExit {
					t.Fatalf("kind = %v, want launchPrintExit", plan.kind)
				}
				if !strings.Contains(plan.output, "--mark-doc") {
					t.Errorf("usage missing --mark-doc:\n%s", plan.output)
				}
			},
		},
		{
			name: "version flag prints version",
			args: []string{"-v"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.kind != launchPrintExit {
					t.Fatalf("kind = %v, want launchPrintExit", plan.kind)
				}
				if !strings.Contains(plan.output, "mul ") {
					t.Errorf("unexpected version output: %q", plan.output)
				}
			},
		},
		{
			name: "mark-doc opens embedded reference in read-only mode",
			args: []string{"--mark-doc"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.kind != launchRunTUI {
					t.Fatalf("kind = %v, want launchRunTUI", plan.kind)
				}
				if plan.tuiCfg.InitialMode != tui.ModeRead || !plan.tuiCfg.ReadOnly {
					t.Fatalf("expected read-only ModeRead, got %+v", plan.tuiCfg)
				}
				if !strings.Contains(plan.tuiCfg.RawContent, "Markdown Quick Reference") {
					t.Errorf("missing embedded mark-doc content")
				}
			},
		},
		{
			name:    "mark-doc rejects extra positional arguments",
			args:    []string{"--mark-doc", "README.md"},
			wantErr: true,
		},
		{
			name: "no args lists markdown files in cwd",
			args: nil,
			validate: func(t *testing.T, plan launchPlan) {
				if plan.tuiCfg.InitialMode != tui.ModeList {
					t.Fatalf("mode = %v, want ModeList", plan.tuiCfg.InitialMode)
				}
				if len(plan.tuiCfg.Entries) != 1 || plan.tuiCfg.Entries[0].Name != "README.md" {
					t.Fatalf("entries = %+v, want [README.md]", plan.tuiCfg.Entries)
				}
			},
		},
		{
			name: "directory argument lists markdown files in target directory",
			args: []string{"docs"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.tuiCfg.InitialMode != tui.ModeList {
					t.Fatalf("mode = %v, want ModeList", plan.tuiCfg.InitialMode)
				}
				if len(plan.tuiCfg.Entries) != 1 || plan.tuiCfg.Entries[0].Name != "guide.md" {
					t.Fatalf("entries = %+v, want [guide.md]", plan.tuiCfg.Entries)
				}
			},
		},
		{
			name: "existing file opens directly in ModeRead",
			args: []string{"README.md"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.tuiCfg.InitialMode != tui.ModeRead {
					t.Fatalf("mode = %v, want ModeRead", plan.tuiCfg.InitialMode)
				}
				if plan.tuiCfg.Title != "README.md" || plan.tuiCfg.RawContent != "# Hello\n" {
					t.Fatalf("unexpected file config: %+v", plan.tuiCfg)
				}
			},
		},
		{
			name: "non-existent file prepares empty editable buffer",
			args: []string{"new-note.md"},
			validate: func(t *testing.T, plan launchPlan) {
				if plan.tuiCfg.InitialMode != tui.ModeRead {
					t.Fatalf("mode = %v, want ModeRead", plan.tuiCfg.InitialMode)
				}
				if plan.tuiCfg.ReadOnly {
					t.Fatal("new file must be editable, got ReadOnly=true")
				}
				if plan.tuiCfg.Title != "new-note.md" || plan.tuiCfg.RawContent != "" {
					t.Fatalf("unexpected new file config: %+v", plan.tuiCfg)
				}
			},
		},
		{
			name:    "rejects multiple positional arguments",
			args:    []string{"a.md", "b.md"},
			wantErr: true,
		},
		{
			name:    "rejects unknown flag",
			args:    []string{"--nope"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := resolveLaunch(tt.args, dir)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for args %v, got nil", tt.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveLaunch(%v) unexpected error: %v", tt.args, err)
			}
			tt.validate(t, plan)
		})
	}
}
