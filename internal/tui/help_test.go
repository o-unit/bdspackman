package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/o-unit/bdspackman/internal"
)

func TestNormalHelpMessageContainsSave(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "dev", "unknown")

	if !strings.Contains(model.HelpMessage, "Enter Save") {
		t.Fatalf("normal help = %q, want it to contain %q", model.HelpMessage, "Enter Save")
	}
}

func TestViewRendersHelpMessage(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "dev", "unknown")

	view := model.View()

	if !strings.Contains(view, model.HelpMessage) {
		t.Fatalf("view does not contain help message %q", model.HelpMessage)
	}
}

func TestHelpMessageChangesInAddMode(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "dev", "unknown")
	normalHelp := model.HelpMessage

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	addModel := updated.(Model)

	if addModel.Mode != ModeAddInput {
		t.Fatalf("mode = %v, want add input", addModel.Mode)
	}
	if !strings.Contains(addModel.HelpMessage, "Tab Complete") {
		t.Fatalf("add help = %q, want it to contain %q", addModel.HelpMessage, "Tab Complete")
	}

	updated, _ = addModel.Update(tea.KeyMsg{Type: tea.KeyEsc})
	normalModel := updated.(Model)

	if normalModel.HelpMessage != normalHelp {
		t.Fatalf("help after cancel = %q, want %q", normalModel.HelpMessage, normalHelp)
	}
}
