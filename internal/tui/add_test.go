package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/o-unit/bdspackman/internal"
)

func TestAddInputCanBeCancelled(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "dev", "unknown")

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	addModel := updated.(Model)
	if addModel.Mode != ModeAddInput || addModel.AddToWorld {
		t.Fatalf("add mode = %v, toWorld = %v", addModel.Mode, addModel.AddToWorld)
	}

	updated, _ = addModel.Update(tea.KeyMsg{Type: tea.KeyEsc})
	normalModel := updated.(Model)
	if normalModel.Mode != ModeNormal {
		t.Fatalf("mode = %v, want normal", normalModel.Mode)
	}
	if normalModel.StatusMessage.Text != "Add cancelled." {
		t.Fatalf("status = %q", normalModel.StatusMessage.Text)
	}
}

func TestAddInputIsRenderedInAddMode(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "dev", "unknown")
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	addModel := updated.(Model)

	updated, _ = addModel.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("packs/test.mcpack")})
	addModel = updated.(Model)

	view := addModel.View()
	if !strings.Contains(view, "Path: packs/test.mcpack") {
		t.Fatalf("view does not contain path input, view = %q", view)
	}
}
