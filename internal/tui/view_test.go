package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/o-unit/bdspackman/internal"
)

func TestViewRendersVersionAndCommit(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "1.0.0", "abc1234")

	view := model.View()

	if !strings.Contains(view, "BDSPackMan 1.0.0 abc1234") {
		t.Fatalf("view does not contain version and commit, view = %q", view)
	}
}

func TestViewOmitsUnknownCommit(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "1.0.0", "unknown")

	view := model.View()

	if !strings.Contains(view, "BDSPackMan 1.0.0") {
		t.Fatalf("view does not contain version, view = %q", view)
	}
	if strings.Contains(view, "unknown") {
		t.Fatalf("view should not contain commit placeholder, view = %q", view)
	}
}

func TestViewOmitsEmptyCommit(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "1.0.0", "")

	view := model.View()

	if !strings.Contains(view, "BDSPackMan 1.0.0") {
		t.Fatalf("view does not contain version, view = %q", view)
	}
}

func TestNewModelDefaultsVersionToDev(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "", "")

	if model.Version != "dev" {
		t.Fatalf("version = %q, want %q", model.Version, "dev")
	}

	view := model.View()

	if !strings.Contains(view, "BDSPackMan dev") {
		t.Fatalf("view does not contain default version, view = %q", view)
	}
}

func TestViewHandlesLongVersionWithoutPanic(t *testing.T) {
	long := strings.Repeat("x", 30)
	model := NewModel(internal.Config{}, nil, long, long)

	// ヘッダーが幅を超える場合もパディングが負になってもパニックしないこと。
	view := model.View()

	if !strings.Contains(view, "BDSPackMan "+long+" "+long) {
		t.Fatalf("view does not contain long version header, view = %q", view)
	}
}

func TestViewRendersColoredPackName(t *testing.T) {
	packs := []internal.Pack{
		{
			Name:        "vanilla-hammers",
			DisplayName: "§eVanilla Hammers §l§6[BP] §r- §a§o(Compatibility with Achievements)",
			FolderName:  "VanillaHammers",
			UUID:        "11111111-2222-3333-4444-555555555555",
			Version:     []uint32{3, 1, 1},
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOn,
		},
	}
	model := NewModel(internal.Config{}, packs, "1.0.0", "")

	view := model.View()

	// § コードは ANSI シーケンスに変換され、表示文字列には残らないこと。
	if strings.Contains(view, "§") {
		t.Fatalf("view still contains § code, view = %q", view)
	}

	// 色 reflected していること (Yellow / Bold / Gold / Reset / Green / Italic)。
	for _, seq := range []string{"\x1b[93m", "\x1b[1m", "\x1b[33m", "\x1b[0m", "\x1b[92m", "\x1b[3m"} {
		if !strings.Contains(view, seq) {
			t.Fatalf("view does not contain ANSI sequence %q, view = %q", seq, view)
		}
	}

	// 表示テキストは § を除去した内容であること (ANSI シーケンスを除いて検証)。
	plain := ansi.Strip(view)
	if !strings.Contains(plain, "Vanilla Hammers [BP] - (Compatibility with Achievements)") {
		t.Fatalf("view does not contain plain pack name, view = %q", view)
	}
}

func TestStatusAreaAlwaysTwoLines(t *testing.T) {
	model := NewModel(internal.Config{}, nil, "1.0.0", "")
	if got := countStatusAreaLines(model.View()); got != 2 {
		t.Fatalf("normal status lines = %d, want 2\n%s", got, model.View())
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	addModel := updated.(Model)
	if got := countStatusAreaLines(addModel.View()); got != 2 {
		t.Fatalf("add status lines = %d, want 2\n%s", got, addModel.View())
	}

	confirmModel := model
	confirmModel.Mode = ModeConfirmUpdate
	confirmModel.PendingPlan = &internal.ImportPlan{
		Items: []internal.ImportPlanItem{
			{
				Action:         internal.ImportActionUpdate,
				Candidate:      internal.Pack{FolderName: "example", Version: []uint32{1, 1, 0}},
				Existing:       internal.Pack{FolderName: "example", Version: []uint32{1, 0, 0}, DisplayName: "Example"},
				MatchReason:    internal.ImportMatchUUID,
				VersionCompare: 1,
			},
		},
	}
	confirmView := confirmModel.View()
	if got := countStatusAreaLines(confirmView); got != 2 {
		t.Fatalf("confirm status lines = %d, want 2\n%s", got, confirmView)
	}
	if !strings.Contains(confirmView, "[UPDATE]") {
		t.Fatalf("confirm view does not contain plan details, view = %q", confirmView)
	}
}

func TestPackListScrollKeepsStatusVisible(t *testing.T) {
	packs := make([]internal.Pack, 0, 12)
	for i := 0; i < 12; i++ {
		packs = append(packs, internal.Pack{
			DisplayName: fmt.Sprintf("Pack%02d", i),
			FolderName:  fmt.Sprintf("pack%02d", i),
			UUID:        fmt.Sprintf("uuid-%02d", i),
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOff,
		})
	}

	model := NewModel(internal.Config{}, packs, "dev", "")
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	model = updated.(Model)

	for i := 0; i < 5; i++ {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
		model = updated.(Model)
	}
	if model.Cursor != 5 || model.PackListOffset != 3 {
		t.Fatalf("cursor = %d, offset = %d, want 5 and 3", model.Cursor, model.PackListOffset)
	}

	view := model.View()
	if !strings.Contains(view, "Pack05") {
		t.Fatalf("view does not contain selected pack:\n%s", view)
	}
	if strings.Contains(view, "Pack00") {
		t.Fatalf("view should not contain scrolled-out pack:\n%s", view)
	}
	for _, want := range []string{"BehavierPacks", "ResourcePacks"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view does not contain %q:\n%s", want, view)
		}
	}
	lines := strings.Split(strings.TrimSuffix(view, "\n"), "\n")
	if len(lines) > 20 {
		t.Fatalf("view has %d lines, want at most 20:\n%s", len(lines), view)
	}

	for i := 0; i < 5; i++ {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
		model = updated.(Model)
	}
	if model.Cursor != 0 || model.PackListOffset != 0 {
		t.Fatalf("cursor = %d, offset = %d, want 0 and 0", model.Cursor, model.PackListOffset)
	}
}

func TestPackListHeightAccountsForTypeDividers(t *testing.T) {
	packs := make([]internal.Pack, 0, 10)
	for i := 0; i < 10; i++ {
		packType := internal.PackTypeBehavior
		if i%2 == 1 {
			packType = internal.PackTypeResource
		}
		packs = append(packs, internal.Pack{
			DisplayName: fmt.Sprintf("Pack%02d", i),
			FolderName:  fmt.Sprintf("pack%02d", i),
			UUID:        fmt.Sprintf("uuid-%02d", i),
			Type:        packType,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOff,
		})
	}

	model := NewModel(internal.Config{}, packs, "dev", "")
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	model = updated.(Model)
	for i := 0; i < 9; i++ {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
		model = updated.(Model)
	}

	view := model.View()
	if !strings.Contains(view, "Pack09") {
		t.Fatalf("view does not contain selected pack:\n%s", view)
	}
	if !strings.Contains(view, "BehavierPacks") || !strings.Contains(view, "ResourcePacks") {
		t.Fatalf("view does not contain status summary:\n%s", view)
	}
	lines := strings.Split(strings.TrimSuffix(view, "\n"), "\n")
	if len(lines) > 20 {
		t.Fatalf("view has %d lines, want at most 20:\n%s", len(lines), view)
	}
}

func TestPackListPadsToViewportHeight(t *testing.T) {
	packs := []internal.Pack{
		{
			DisplayName: "Pack00",
			FolderName:  "pack00",
			UUID:        "uuid-00",
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOff,
		},
		{
			DisplayName: "Pack01",
			FolderName:  "pack01",
			UUID:        "uuid-01",
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOff,
		},
	}

	model := NewModel(internal.Config{}, packs, "dev", "")
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	model = updated.(Model)

	view := model.View()
	lines := strings.Split(strings.TrimSuffix(view, "\n"), "\n")
	if len(lines) != 20 {
		t.Fatalf("view has %d lines, want 20:\n%s", len(lines), view)
	}
	if !strings.Contains(view, "BehavierPacks") || !strings.Contains(view, "ResourcePacks") {
		t.Fatalf("view does not contain status summary:\n%s", view)
	}
}

func TestPackListViewWithoutHeightShowsAllPacks(t *testing.T) {
	packs := make([]internal.Pack, 0, 30)
	for i := 0; i < 30; i++ {
		packs = append(packs, internal.Pack{
			DisplayName: fmt.Sprintf("Pack%02d", i),
			FolderName:  fmt.Sprintf("pack%02d", i),
			UUID:        fmt.Sprintf("uuid-%02d", i),
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOff,
		})
	}

	view := NewModel(internal.Config{}, packs, "dev", "").View()
	if !strings.Contains(view, "Pack29") {
		t.Fatalf("view without height should show all packs:\n%s", view)
	}
	if !strings.Contains(view, "BehavierPacks") {
		t.Fatalf("view does not contain status summary:\n%s", view)
	}
}

func TestPackListLineBudgetIncludesPlanLines(t *testing.T) {
	plan := &internal.ImportPlan{
		Items: []internal.ImportPlanItem{
			{
				Action: internal.ImportActionAdd,
				Candidate: internal.Pack{
					FolderName: "example",
					Version:    []uint32{1, 0, 0},
				},
			},
		},
	}
	model := Model{
		ViewportHeight: 30,
		Mode:           ModeConfirmUpdate,
		PendingPlan:    plan,
	}
	planLines := len(importPlanDisplayLines(plan)) + 1
	want := 30 - 17 - planLines
	if got := model.packListLineBudget(); got != want {
		t.Fatalf("budget = %d, want %d", got, want)
	}
}

func countStatusAreaLines(view string) int {
	lines := strings.Split(view, "\n")
	var dividers []int
	for i, line := range lines {
		if strings.HasPrefix(line, "├") {
			dividers = append(dividers, i)
		}
	}
	if len(dividers) < 3 {
		return -1
	}
	return dividers[2] - dividers[1] - 1
}
