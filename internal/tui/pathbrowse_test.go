package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/o-unit/bdspackman/internal"
)

func TestResolveAddBrowseTarget(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "packs", "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "packs", "pack.mcpack"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		input      string
		wantDir    string
		wantPrefix string
	}{
		{name: "empty uses cwd", input: "", wantDir: wd},
		{name: "existing dir", input: "packs", wantDir: "packs"},
		{name: "existing dir with separator", input: "packs" + string(os.PathSeparator), wantDir: "packs"},
		{name: "file path", input: filepath.Join("packs", "pack.mcpack"), wantDir: "packs", wantPrefix: "pack.mcpack"},
		{name: "partial file", input: filepath.Join("packs", "sub", "par"), wantDir: filepath.Join("packs", "sub"), wantPrefix: "par"},
		{name: "trailing separator", input: filepath.Join("packs", "sub") + string(os.PathSeparator), wantDir: filepath.Join("packs", "sub")},
		{name: "tilde file", input: "~/foo.mcpack", wantDir: root, wantPrefix: "foo.mcpack"},
		{name: "tilde home", input: "~", wantDir: root},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir, prefix := resolveAddBrowseTarget(test.input)
			if dir != test.wantDir || prefix != test.wantPrefix {
				t.Fatalf(
					"resolveAddBrowseTarget(%q) = (%q, %q), want (%q, %q)",
					test.input, dir, prefix, test.wantDir, test.wantPrefix,
				)
			}
		})
	}
}

func TestLoadAddBrowseRowsSortsAndFilters(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"zeta", "Alpha", "beta"} {
		if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"b.MCpack", "a.mcaddon", "c.zip", "ZIP.ZIP", "ignore.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := loadAddBrowseRows(root, "")
	if err != nil {
		t.Fatal(err)
	}
	sep := string(os.PathSeparator)
	want := []string{
		".." + sep,
		"Alpha" + sep,
		"beta" + sep,
		"zeta" + sep,
		"a.mcaddon",
		"b.MCpack",
		"c.zip",
		"ZIP.ZIP",
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %#v, want %d rows", rows, len(want))
	}
	for i, name := range want {
		if rows[i].Display != name {
			t.Fatalf("rows[%d].Display = %q, want %q", i, rows[i].Display, name)
		}
	}
	if !rows[0].IsParent || !rows[0].IsDir {
		t.Fatalf("parent row = %#v", rows[0])
	}
	if !strings.HasSuffix(rows[1].Path, sep) {
		t.Fatalf("directory path = %q, want trailing separator", rows[1].Path)
	}
	if strings.HasSuffix(rows[4].Path, sep) {
		t.Fatalf("file path = %q, want no trailing separator", rows[4].Path)
	}

	filtered, err := loadAddBrowseRows(root, "a")
	if err != nil {
		t.Fatal(err)
	}
	wantFiltered := []string{".." + sep, "Alpha" + sep, "a.mcaddon"}
	if len(filtered) != len(wantFiltered) {
		t.Fatalf("filtered rows = %#v, want %d rows", filtered, len(wantFiltered))
	}
	for i, name := range wantFiltered {
		if filtered[i].Display != name {
			t.Fatalf("filtered[%d].Display = %q, want %q", i, filtered[i].Display, name)
		}
	}
}

func TestLoadAddBrowseRowsEmptyAndErrors(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0755); err != nil {
		t.Fatal(err)
	}

	rows, err := loadAddBrowseRows(empty, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || !rows[0].IsParent {
		t.Fatalf("empty rows = %#v, want parent only", rows)
	}

	missing := filepath.Join(root, "missing")
	rows, err = loadAddBrowseRows(missing, "")
	if err == nil {
		t.Fatal("missing directory should return an error")
	}
	if len(rows) != 1 || !rows[0].IsParent {
		t.Fatalf("missing rows = %#v, want parent only", rows)
	}

	if runtime.GOOS != "windows" {
		rootRows, err := loadAddBrowseRows(string(os.PathSeparator), "")
		if err != nil {
			t.Fatal(err)
		}
		if len(rootRows) > 0 && rootRows[0].IsParent {
			t.Fatalf("root rows should not contain parent: %#v", rootRows[0])
		}
	}
}

func TestLoadAddBrowseRowsFollowsSymlinks(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(t.TempDir(), "real")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}
	targetFile := filepath.Join(t.TempDir(), "target.mcpack")
	if err := os.WriteFile(targetFile, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(root, "linked")
	if err := os.Symlink(targetDir, linkDir); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	linkFile := filepath.Join(root, "alias.mcpack")
	if err := os.Symlink(targetFile, linkFile); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(targetFile, filepath.Join(root, "alias.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetFile, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing.mcpack"), filepath.Join(root, "broken.mcpack")); err != nil {
		t.Fatal(err)
	}

	rows, err := loadAddBrowseRows(root, "")
	if err != nil {
		t.Fatal(err)
	}

	byDisplay := make(map[string]addBrowseRow, len(rows))
	for _, row := range rows {
		byDisplay[row.Display] = row
	}
	sep := string(os.PathSeparator)
	dirRow, ok := byDisplay["linked"+sep]
	if !ok || !dirRow.IsDir {
		t.Fatalf("symlink directory row = %#v, ok = %v", dirRow, ok)
	}
	if _, ok := byDisplay["alias.mcpack"]; !ok {
		t.Fatalf("symlink archive file is missing: %#v", rows)
	}
	for _, hidden := range []string{"alias.txt", "alias", "broken.mcpack"} {
		if _, ok := byDisplay[hidden]; ok {
			t.Fatalf("unexpected row %q in %#v", hidden, rows)
		}
	}
}

func TestAddModeNavigationAndDirectoryImport(t *testing.T) {
	cfg := newUpdateTestConfig(t)
	root := t.TempDir()
	source := writeUpdateTestPack(t, root, "packs", "Packs Pack", "data", "pack-uuid", [3]uint32{1, 0, 0})
	t.Chdir(root)

	updated, _ := NewModel(cfg, nil, "dev", "unknown").Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	model := updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	model = updated.(Model)
	if model.Mode != ModeAddInput {
		t.Fatalf("mode = %v, want add input", model.Mode)
	}
	if model.AddBrowseCursor != -1 {
		t.Fatalf("initial cursor = %d, want -1", model.AddBrowseCursor)
	}
	if model.AddBrowseDir != root {
		t.Fatalf("browse dir = %q, want %q", model.AddBrowseDir, root)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	if model.AddBrowseCursor != 1 {
		t.Fatalf("cursor after down = %d, want first child", model.AddBrowseCursor)
	}
	if model.AddInput.Value() != withTrailingSeparator(source) {
		t.Fatalf("input after down = %q, want %q", model.AddInput.Value(), withTrailingSeparator(source))
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.AddBrowseDir != source {
		t.Fatalf("browse dir after enter = %q, want %q", model.AddBrowseDir, source)
	}
	if model.AddBrowseCursor != -1 {
		t.Fatalf("cursor after enter = %d, want -1", model.AddBrowseCursor)
	}
	if model.AddInput.Value() != withTrailingSeparator(source) {
		t.Fatalf("input after enter = %q", model.AddInput.Value())
	}

	// Up from no selection selects the parent row.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(Model)
	if model.AddBrowseCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", model.AddBrowseCursor)
	}
	if model.AddInput.Value() != withTrailingSeparator(root) {
		t.Fatalf("input after up = %q, want %q", model.AddInput.Value(), withTrailingSeparator(root))
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.AddBrowseDir != root {
		t.Fatalf("browse dir after parent enter = %q, want %q", model.AddBrowseDir, root)
	}

	// Navigate into the directory, then import it with no selection.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.Mode != ModeAddInput || model.AddBrowseDir != source {
		t.Fatalf("mode = %v, dir = %q", model.Mode, model.AddBrowseDir)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.Mode != ModeNormal {
		t.Fatalf("mode after import = %v, want normal", model.Mode)
	}
	if model.StatusMessage.Text != "Added 1 pack(s) to Server." {
		t.Fatalf("status = %q", model.StatusMessage.Text)
	}
	if len(model.Packs) != 1 {
		t.Fatalf("packs = %#v", model.Packs)
	}
}

func TestAddModeTypingClearsSelectionAndFollowsInput(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "packs"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	model := NewModel(internal.Config{}, nil, "dev", "unknown")
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	if model.AddBrowseCursor < 0 {
		t.Fatal("expected a selected row")
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	model = updated.(Model)
	if model.AddBrowseCursor != -1 {
		t.Fatalf("cursor after typing = %d, want -1", model.AddBrowseCursor)
	}
	wantDir := filepath.Join(root, "packs")
	if model.AddBrowseDir != wantDir {
		t.Fatalf("browse dir after typing = %q, want %q", model.AddBrowseDir, wantDir)
	}
}

func TestAddModeTabCompletionStillWorksAndClearsSelection(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"foo.mcpack", "bar.mcpack"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)

	model := NewModel(internal.Config{}, nil, "dev", "unknown")
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	if model.AddBrowseCursor < 0 {
		t.Fatal("expected a selected row")
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	model = updated.(Model)
	if model.AddInput.Value() != "foo.mcpack" {
		t.Fatalf("input after tab = %q, want foo.mcpack", model.AddInput.Value())
	}
	if model.AddBrowseCursor != -1 {
		t.Fatalf("cursor after tab = %d, want -1", model.AddBrowseCursor)
	}
}

func TestAddViewShowsBrowserAndHidesPackList(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "visible.mcpack"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	packs := []internal.Pack{
		{
			DisplayName: "HIDDENPACK",
			FolderName:  "hidden",
			Type:        internal.PackTypeBehavior,
			Location:    internal.PackLocationWorld,
			Status:      internal.StatusOn,
		},
	}

	model := NewModel(internal.Config{}, packs, "dev", "unknown")
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "visible.mcpack") {
		t.Fatalf("view does not contain browser entry:\n%s", view)
	}
	if !strings.Contains(view, "Path: ") {
		t.Fatalf("view does not contain path input:\n%s", view)
	}
	if !strings.Contains(view, "↑↓ Select") || !strings.Contains(view, "Tab Complete") {
		t.Fatalf("view does not contain add help:\n%s", view)
	}
	if strings.Contains(view, "HIDDENPACK") || strings.Contains(view, "BehavierPacks") {
		t.Fatalf("view should hide pack list in add mode:\n%s", view)
	}
	if strings.Contains(view, "No packs found.") {
		t.Fatalf("view should render browser even with no packs:\n%s", view)
	}
}

func TestAddBrowseScrollFollowsCursor(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"f00.mcpack", "f01.mcpack", "f02.mcpack", "f03.mcpack", "f04.mcpack",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)

	model := NewModel(internal.Config{}, nil, "dev", "unknown")
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 13})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	model = updated.(Model)

	for i := 0; i < 4; i++ {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
		model = updated.(Model)
	}
	if model.AddBrowseCursor != 4 {
		t.Fatalf("cursor = %d, want 4", model.AddBrowseCursor)
	}
	if model.AddBrowseOffset != 4 {
		t.Fatalf("offset = %d, want 4", model.AddBrowseOffset)
	}

	view := model.View()
	if !strings.Contains(view, "f03.mcpack") {
		t.Fatalf("view does not contain selected entry:\n%s", view)
	}
	if strings.Contains(view, "f00.mcpack") {
		t.Fatalf("view should not contain scrolled-out entry:\n%s", view)
	}
}
