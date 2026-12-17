package tui

import (
	"strings"
	"testing"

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
