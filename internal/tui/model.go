package tui

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"mul/internal/files"
	"mul/internal/render"
	"mul/internal/suggest"
)

// Mode represents the active top-level screen of the TUI state machine.
type Mode int

const (
	ModeList Mode = iota
	ModeRead
	ModeEdit
)

// RenderFunc renders raw Markdown for a target column width.
type RenderFunc func(content string, width int) (string, error)

// ReadFunc loads a file from disk.
type ReadFunc func(path string) (content string, exists bool, err error)

// SaveFunc persists content atomically to disk.
type SaveFunc func(path string, content string) error

// Config defines the initial state passed into NewModel.
type Config struct {
	InitialMode     Mode
	InitialWidth    int
	InitialHeight   int
	Dir             string
	Entries         []files.Entry
	FilePath        string
	Title           string
	RawContent      string
	ReadOnly        bool
	CanReturnToList bool
	RenderFunc      RenderFunc
	ReadFunc        ReadFunc
	SaveFunc        SaveFunc
}

// Model is the root Bubble Tea model for mul.
type Model struct {
	mode            Mode
	dir             string
	entries         []files.Entry
	listIndex       int
	listOffset      int
	filePath        string
	title           string
	rawContent      string
	rendered        string
	renderedWidth   int
	readOnly        bool
	canReturnToList bool
	dirty           bool
	confirmDiscard  bool

	viewport     viewport.Model
	editor       textarea.Model
	suggester    *suggest.Engine
	suggestions  suggest.Result
	suggestIndex int

	width       int
	height      int
	statusMsg   string
	statusIsErr bool

	renderFn RenderFunc
	readFn   ReadFunc
	saveFn   SaveFunc
}

// NewModel constructs the root TUI model with sensible defaults.
func NewModel(cfg Config) Model {
	renderFn := cfg.RenderFunc
	if renderFn == nil {
		renderFn = render.Markdown
	}
	readFn := cfg.ReadFunc
	if readFn == nil {
		readFn = files.Read
	}
	saveFn := cfg.SaveFunc
	if saveFn == nil {
		saveFn = files.Save
	}

	entries := make([]files.Entry, len(cfg.Entries))
	copy(entries, cfg.Entries)

	vp := viewport.New(render.DefaultWidth, defaultViewportHeight)
	ed := newEditorModel()

	m := Model{
		mode:            cfg.InitialMode,
		dir:             cfg.Dir,
		entries:         entries,
		filePath:        cfg.FilePath,
		title:           cfg.Title,
		rawContent:      cfg.RawContent,
		readOnly:        cfg.ReadOnly,
		canReturnToList: cfg.CanReturnToList,
		viewport:        vp,
		editor:          ed,
		suggester:       suggest.NewEngine(),
		width:           cfg.InitialWidth,
		height:          cfg.InitialHeight,
		renderFn:        renderFn,
		readFn:          readFn,
		saveFn:          saveFn,
	}

	if m.width > 0 || m.height > 0 {
		m.resizeViewport()
		m.resizeEditor()
	}

	if m.mode == ModeRead {
		m.renderCurrentDocument(m.markdownWrapWidth())
	}

	return m
}

// Mode returns the currently active TUI mode.
func (m Model) Mode() Mode {
	return m.mode
}

// Title returns the title of the active document.
func (m Model) Title() string {
	return m.title
}

// StatusMessage returns the current transient status message, if any.
func (m Model) StatusMessage() string {
	return m.statusMsg
}

// Dirty reports whether the editor currently has unsaved changes.
func (m Model) Dirty() bool {
	return m.dirty
}

// EditorValue returns the current raw text inside the integrated editor.
func (m Model) EditorValue() string {
	return m.editor.Value()
}

// Init satisfies tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles terminal resize and keyboard events across all TUI modes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeViewport()
		m.resizeEditor()
		if m.mode == ModeRead {
			wrapWidth := m.markdownWrapWidth()
			if wrapWidth != m.renderedWidth {
				m.renderCurrentDocument(wrapWidth)
			}
		}
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		// Clear transient feedback on the next key press.
		m.clearStatus()

		switch m.mode {
		case ModeList:
			return m.updateList(msg)
		case ModeRead:
			return m.updateRead(msg)
		case ModeEdit:
			return m.updateEdit(msg)
		}
	}

	if m.mode == ModeEdit {
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View renders the active screen plus the fixed bottom status bar.
func (m Model) View() string {
	var body string
	switch m.mode {
	case ModeList:
		body = m.viewList()
	case ModeRead:
		body = m.viewRead()
	case ModeEdit:
		body = m.viewEdit()
	}
	return body + "\n" + m.renderStatusBar()
}

func (m *Model) setStatus(msg string, isErr bool) {
	m.statusMsg = msg
	m.statusIsErr = isErr
}

func (m *Model) clearStatus() {
	m.statusMsg = ""
	m.statusIsErr = false
}

func (m *Model) resizeViewport() {
	vpWidth := m.width
	if vpWidth <= 0 {
		vpWidth = render.DefaultWidth
	}
	vpHeight := m.contentHeight()
	m.viewport.Width = vpWidth
	m.viewport.Height = vpHeight
}

const defaultViewportHeight = 20

func (m Model) contentHeight() int {
	if m.height <= 0 {
		return defaultViewportHeight
	}
	if m.height <= 2 {
		return 1
	}
	// Reserve 1 row for the fixed bottom status bar.
	return m.height - 1
}

func (m Model) markdownWrapWidth() int {
	if m.width <= 0 {
		return render.DefaultWidth
	}
	// Leave a 2-column breathing margin inside the viewport.
	if m.width > 4 {
		return m.width - 2
	}
	return m.width
}
