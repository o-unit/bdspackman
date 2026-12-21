package tui

import (
	"github.com/o-unit/bdspackman/internal"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Mode represents the current screen state.
type Mode int

const (
	// ModeNormal is the default pack list screen.
	ModeNormal Mode = iota
	ModeConfirmSave
	ModeConfirmDelete
	ModeConfirmUpdate
	ModeRenameDir
	ModeAddInput

	// (Future)
	// ModeSearch
	// ModeHelp
)

type Model struct {
	Config internal.Config
	Packs  []internal.Pack

	// Version is the application version shown in the header.
	Version string

	// Commit is the commit hash shown in the header.
	Commit string

	// Cursor position.
	Cursor int

	// First visible row in the pack list.
	PackListOffset int

	// Viewport width.
	ViewportWidth int

	// Viewport height.
	ViewportHeight int

	// Current UI mode.
	Mode Mode

	// Status message shown above the help line.
	StatusMessage StatusMessage

	// Help message shown at the bottom.
	HelpMessage string

	// Message for the currently selected pack.
	SelectionMessage StatusMessage

	// Current directory name input for rename mode.
	RenameInput string

	// ----------------------------------------------------------------
	// Add Pack
	// ----------------------------------------------------------------

	// true: Worldへ追加
	// false: Serverへ追加
	AddToWorld bool

	// Path input
	AddInput textinput.Model

	// Current completion candidates.
	AddCompletions []string

	// Current completion index.
	AddCompletionIndex int

	// Input used to build the current completion list.
	LastCompletionInput string

	// Directory currently shown in the add-path file browser.
	AddBrowseDir string

	// Rows currently shown in the add-path file browser.
	AddBrowseRows []addBrowseRow

	// Selected row in the add-path file browser. -1 means no selection.
	AddBrowseCursor int

	// First visible row in the add-path file browser.
	AddBrowseOffset int

	// Error from reading the current add-path browser directory.
	AddBrowseErr error

	// Pending import plan awaiting update confirmation.
	PendingPlan *internal.ImportPlan
}

// NewModel creates a new TUI model.
func NewModel(cfg internal.Config, packs []internal.Pack, version, commit string) Model {

	if version == "" {
		version = "dev"
	}

	model := Model{
		Config:  cfg,
		Packs:   packs,
		Version: version,
		Commit:  commit,

		Cursor: 0,
		Mode:   ModeNormal,

		StatusMessage:       StatusMessage{},
		HelpMessage:         "",
		SelectionMessage:    StatusMessage{},
		RenameInput:         "",
		AddToWorld:          false,
		AddCompletions:      nil,
		AddCompletionIndex:  0,
		LastCompletionInput: "",
		AddBrowseCursor:     -1,
	}

	model.updateHelp()
	model.updateStatusFromSelection()

	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = "Path (.mcaddon/.mcpack/.zip or directory)"
	ti.CharLimit = 4096
	ti.Width = 28

	model.AddInput = ti

	return model
}

// Init is called when the program starts.
func (m Model) Init() tea.Cmd {
	return nil
}
