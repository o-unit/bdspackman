package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/o-unit/bdspackman/internal"
)

func TestAddPackUpdateRequiresConfirmationAndApplies(t *testing.T) {
	cfg := newUpdateTestConfig(t)
	writeUpdateTestPack(t, cfg.ServerBehaviorPackDir(), "example", "Example", "data", "uuid-1", [3]uint32{1, 0, 0})
	if err := internal.SaveWorldPacks(cfg.WorldBehaviorJSON(), []internal.WorldPack{
		{PackID: "uuid-1", Version: []uint32{1, 0, 0}},
	}); err != nil {
		t.Fatal(err)
	}
	packs, err := internal.ScanPacks(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 || packs[0].Status != internal.StatusOn {
		t.Fatalf("initial packs = %#v", packs)
	}

	newSource := writeUpdateTestPack(t, t.TempDir(), "example", "Example", "data", "uuid-1", [3]uint32{1, 1, 0})
	model := NewModel(cfg, packs, "dev", "unknown")

	model = enterAddTestPath(t, model, "A", newSource)
	if model.Mode != ModeConfirmUpdate || model.PendingPlan == nil {
		t.Fatalf("mode = %v, pending = %v", model.Mode, model.PendingPlan)
	}
	if model.StatusMessage.Text != "Apply 1 update(s) and 0 addition(s)? (Y=yes / N=no)" {
		t.Fatalf("status = %q", model.StatusMessage.Text)
	}
	view := model.View()
	for _, want := range []string{"[UPDATE]", "UUID match", "Old packs are moved to delpacks/updates/."} {
		if !strings.Contains(view, want) {
			t.Fatalf("view does not contain %q:\n%s", want, view)
		}
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	model = updated.(Model)
	if model.Mode != ModeNormal || model.PendingPlan != nil {
		t.Fatalf("cancel mode = %v, pending = %v", model.Mode, model.PendingPlan)
	}
	if model.StatusMessage.Text != "Update cancelled." {
		t.Fatalf("cancel status = %q", model.StatusMessage.Text)
	}
	manifest, err := internal.LoadManifest(filepath.Join(cfg.ServerBehaviorPackDir(), "example", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Header.Version[2] != 0 {
		t.Fatalf("cancel changed installed version: %v", manifest.Header.Version)
	}

	model = enterAddTestPath(t, model, "A", newSource)
	if model.Mode != ModeConfirmUpdate {
		t.Fatalf("mode = %v, want confirm update", model.Mode)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	model = updated.(Model)
	if model.Mode != ModeNormal || model.PendingPlan != nil {
		t.Fatalf("apply mode = %v, pending = %v", model.Mode, model.PendingPlan)
	}
	if model.StatusMessage.Text != "Updated 1 pack(s) in Server." {
		t.Fatalf("apply status = %q", model.StatusMessage.Text)
	}
	if len(model.Packs) != 1 || model.Packs[0].Status != internal.StatusOn {
		t.Fatalf("updated packs = %#v", model.Packs)
	}
	if model.Packs[0].VersionString() != "1.1.0" {
		t.Fatalf("updated version = %q", model.Packs[0].VersionString())
	}

	worldPacks, err := internal.LoadWorldPacks(cfg.WorldBehaviorJSON())
	if err != nil {
		t.Fatal(err)
	}
	if len(worldPacks) != 1 {
		t.Fatalf("world json = %#v", worldPacks)
	}
	if worldPacks[0].PackID != "uuid-1" || worldPacks[0].Version[0] != 1 || worldPacks[0].Version[1] != 1 {
		t.Fatalf("world json = %#v", worldPacks)
	}

	backups, err := filepath.Glob(filepath.Join(
		cfg.ServerDir,
		"delpacks",
		"updates",
		"*",
		"server",
		"behavior_packs",
		"example",
		"manifest.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backup manifests = %v, want 1", backups)
	}
}

func TestAddPackUUIDChangeKeepsEnabledState(t *testing.T) {
	cfg := newUpdateTestConfig(t)
	writeUpdateTestPack(t, cfg.ServerBehaviorPackDir(), "example", "Example Pack", "data", "old-uuid", [3]uint32{1, 0, 0})
	writeUpdateTestPack(t, cfg.ServerBehaviorPackDir(), "keep", "Keep Pack", "data", "keep-uuid", [3]uint32{1, 0, 0})
	if err := internal.SaveWorldPacks(cfg.WorldBehaviorJSON(), []internal.WorldPack{
		{PackID: "old-uuid", Version: []uint32{1, 0, 0}},
		{PackID: "keep-uuid", Version: []uint32{1, 0, 0}},
	}); err != nil {
		t.Fatal(err)
	}
	packs, err := internal.ScanPacks(cfg)
	if err != nil {
		t.Fatal(err)
	}

	newSource := writeUpdateTestPack(t, t.TempDir(), "new_folder", "Example Pack", "data", "new-uuid", [3]uint32{1, 1, 0})
	model := NewModel(cfg, packs, "dev", "unknown")
	model = enterAddTestPath(t, model, "A", newSource)
	if model.Mode != ModeConfirmUpdate {
		t.Fatalf("mode = %v, want confirm update", model.Mode)
	}
	view := model.View()
	for _, want := range []string{"name match, UUID changed", "folder kept: example"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view does not contain %q:\n%s", want, view)
		}
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	model = updated.(Model)
	if model.StatusMessage.Text != "Updated 1 pack(s) in Server." {
		t.Fatalf("apply status = %q", model.StatusMessage.Text)
	}
	if len(model.Packs) != 2 {
		t.Fatalf("packs = %#v", model.Packs)
	}
	if model.Packs[0].UUID != "new-uuid" || model.Packs[0].Status != internal.StatusOn {
		t.Fatalf("updated pack = %#v", model.Packs[0])
	}
	if model.Packs[0].FolderName != "example" {
		t.Fatalf("folder name = %q, want example", model.Packs[0].FolderName)
	}
	if model.Packs[1].UUID != "keep-uuid" || model.Packs[1].Status != internal.StatusOn {
		t.Fatalf("second pack = %#v", model.Packs[1])
	}

	worldPacks, err := internal.LoadWorldPacks(cfg.WorldBehaviorJSON())
	if err != nil {
		t.Fatal(err)
	}
	if len(worldPacks) != 2 {
		t.Fatalf("world json = %#v", worldPacks)
	}
	if worldPacks[0].PackID != "new-uuid" || worldPacks[0].Version[1] != 1 {
		t.Fatalf("world json[0] = %#v", worldPacks[0])
	}
	if worldPacks[1].PackID != "keep-uuid" {
		t.Fatalf("world json[1] = %#v", worldPacks[1])
	}
}

func TestAddNewPackStillAppliesWithoutConfirmation(t *testing.T) {
	cfg := newUpdateTestConfig(t)
	source := writeUpdateTestPack(t, t.TempDir(), "fresh", "Fresh Pack", "data", "fresh-uuid", [3]uint32{1, 0, 0})
	model := NewModel(cfg, nil, "dev", "unknown")

	model = enterAddTestPath(t, model, "A", source)
	if model.Mode != ModeNormal || model.PendingPlan != nil {
		t.Fatalf("mode = %v, pending = %v", model.Mode, model.PendingPlan)
	}
	if model.StatusMessage.Text != "Added 1 pack(s) to Server." {
		t.Fatalf("status = %q", model.StatusMessage.Text)
	}
	if len(model.Packs) != 1 || model.Packs[0].FolderName != "fresh" {
		t.Fatalf("packs = %#v", model.Packs)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "fresh", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func enterAddTestPath(t *testing.T, model Model, key, path string) Model {
	t.Helper()
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	model = updated.(Model)
	if model.Mode != ModeAddInput {
		t.Fatalf("mode = %v, want add input", model.Mode)
	}
	model.AddInput.SetValue(path)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return updated.(Model)
}

func newUpdateTestConfig(t *testing.T) internal.Config {
	t.Helper()
	cfg := internal.Config{ServerDir: t.TempDir(), WorldName: "world"}
	if err := os.MkdirAll(cfg.WorldDir(), 0755); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func writeUpdateTestPack(
	t *testing.T,
	parent, folder, name, moduleType, uuid string,
	version [3]uint32,
) string {
	t.Helper()
	path := filepath.Join(parent, folder)
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(
		`{"header":{"name":%q,"uuid":%q,"version":[%d,%d,%d]},"modules":[{"type":%q}]}`,
		name, uuid, version[0], version[1], version[2], moduleType,
	)
	if err := os.WriteFile(filepath.Join(path, "manifest.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}
