package tui

import (
	"strings"
	"testing"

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
