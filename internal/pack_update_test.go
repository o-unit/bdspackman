package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnalyzeAndApplyPackUpdateByUUID(t *testing.T) {
	cfg := addPackConfig(t)
	oldSource := createVersionedTestPack(t, t.TempDir(), "example", "Example", "data", "bp-uuid", [3]uint32{1, 0, 0})
	if err := os.WriteFile(filepath.Join(oldSource, "old.txt"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPack(cfg, oldSource, false); err != nil {
		t.Fatal(err)
	}

	newSource := createVersionedTestPack(t, t.TempDir(), "example_v2", "Example", "data", "bp-uuid", [3]uint32{1, 1, 0})
	if err := os.WriteFile(filepath.Join(newSource, "new.txt"), []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}

	plan, err := AnalyzePackImport(cfg, newSource, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()

	if !plan.HasUpdates() || plan.UpdateCount() != 1 || plan.AddCount() != 0 {
		t.Fatalf("unexpected plan counts: update=%d add=%d", plan.UpdateCount(), plan.AddCount())
	}
	item := plan.Items[0]
	if item.Action != ImportActionUpdate || item.MatchReason != ImportMatchUUID {
		t.Fatalf("plan item = %#v", item)
	}
	if item.UUIDChanged {
		t.Fatal("UUIDChanged = true, want false")
	}
	if item.VersionCompare <= 0 || item.SameVersion() || item.IsDowngrade() {
		t.Fatalf("VersionCompare = %d", item.VersionCompare)
	}

	results, err := ApplyImportPlan(cfg, plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Previous == nil {
		t.Fatalf("results = %#v", results)
	}

	active := filepath.Join(cfg.ServerBehaviorPackDir(), "example")
	if results[0].Pack.Path != active {
		t.Fatalf("installed path = %q, want %q", results[0].Pack.Path, active)
	}
	if _, err := os.Stat(filepath.Join(active, "new.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(active, "old.txt")); !os.IsNotExist(err) {
		t.Fatalf("old file remained in active pack: %v", err)
	}

	manifest, err := LoadManifest(filepath.Join(active, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, manifest.Header.Version, [3]uint32{1, 1, 0})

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
	backupManifest, err := LoadManifest(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, backupManifest.Header.Version, [3]uint32{1, 0, 0})
	if _, err := os.Stat(filepath.Join(filepath.Dir(backups[0]), "old.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestApplyPackUpdateKeepsExistingFolderName(t *testing.T) {
	cfg := addPackConfig(t)
	oldSource := createVersionedTestPack(t, t.TempDir(), "example", "Example", "data", "bp-uuid", [3]uint32{1, 0, 0})
	if _, err := AddPack(cfg, oldSource, false); err != nil {
		t.Fatal(err)
	}

	newSource := createVersionedTestPack(t, t.TempDir(), "renamed_new_folder", "Example", "data", "bp-uuid", [3]uint32{2, 0, 0})
	plan, err := AnalyzePackImport(cfg, newSource, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()

	results, err := ApplyImportPlan(cfg, plan)
	if err != nil {
		t.Fatal(err)
	}

	active := filepath.Join(cfg.ServerBehaviorPackDir(), "example")
	if results[0].Pack.FolderName != "example" || results[0].Pack.Path != active {
		t.Fatalf("updated pack = %#v", results[0].Pack)
	}
	if _, err := os.Stat(active); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "renamed_new_folder")); !os.IsNotExist(err) {
		t.Fatalf("new folder should not have been created: %v", err)
	}
	manifest, err := LoadManifest(filepath.Join(active, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, manifest.Header.Version, [3]uint32{2, 0, 0})
}

func TestPackUpdateMatchesChangedUUIDByName(t *testing.T) {
	cfg := addPackConfig(t)
	oldSource := createVersionedTestPack(t, t.TempDir(), "example", "Example Pack", "data", "old-uuid", [3]uint32{1, 0, 0})
	if _, err := AddPack(cfg, oldSource, false); err != nil {
		t.Fatal(err)
	}

	newSource := createVersionedTestPack(t, t.TempDir(), "example_v2", "Example Pack", "data", "new-uuid", [3]uint32{1, 1, 0})
	plan, err := AnalyzePackImport(cfg, newSource, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()

	if len(plan.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(plan.Items))
	}
	item := plan.Items[0]
	if item.Action != ImportActionUpdate || item.MatchReason != ImportMatchName || !item.UUIDChanged {
		t.Fatalf("plan item = %#v", item)
	}

	results, err := ApplyImportPlan(cfg, plan)
	if err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(cfg.ServerBehaviorPackDir(), "example")
	if results[0].Pack.Path != active || results[0].Pack.UUID != "new-uuid" {
		t.Fatalf("updated pack = %#v", results[0].Pack)
	}
	manifest, err := LoadManifest(filepath.Join(active, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Header.UUID != "new-uuid" {
		t.Fatalf("manifest UUID = %q", manifest.Header.UUID)
	}
}

func TestPackUpdateMatchesChangedUUIDByFolderName(t *testing.T) {
	cfg := addPackConfig(t)
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "example", "Old Name", "data", "old-uuid", [3]uint32{1, 0, 0})

	newSource := createVersionedTestPack(t, t.TempDir(), "example", "New Name", "data", "new-uuid", [3]uint32{1, 1, 0})
	plan, err := AnalyzePackImport(cfg, newSource, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()

	if len(plan.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(plan.Items))
	}
	item := plan.Items[0]
	if item.Action != ImportActionUpdate || item.MatchReason != ImportMatchName || !item.UUIDChanged {
		t.Fatalf("plan item = %#v", item)
	}
}

func TestAnalyzePackImportRejectsAmbiguousNameMatch(t *testing.T) {
	cfg := addPackConfig(t)
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "first", "Shared Name", "data", "uuid-1", [3]uint32{1, 0, 0})
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "second", "Shared Name", "data", "uuid-2", [3]uint32{1, 0, 0})

	source := createVersionedTestPack(t, t.TempDir(), "third", "Shared Name", "data", "uuid-3", [3]uint32{1, 1, 0})
	plan, err := AnalyzePackImport(cfg, source, false)
	if err == nil {
		plan.Close()
		t.Fatal("ambiguous name match was accepted")
	}
	if !strings.Contains(err.Error(), "multiple installed") {
		t.Fatalf("error = %v, want multiple installed error", err)
	}
}

func TestAnalyzePackImportMixedUpdateAndAddArchive(t *testing.T) {
	cfg := addPackConfig(t)
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "bp_old", "Example BP", "data", "bp-uuid", [3]uint32{1, 0, 0})

	root := t.TempDir()
	newBP := createVersionedTestPack(t, root, "bp_new", "Example BP", "data", "bp-uuid", [3]uint32{1, 1, 0})
	_ = newBP
	createVersionedTestPack(t, root, "rp_new", "Example RP", "resources", "rp-uuid", [3]uint32{1, 0, 0})
	archive := filepath.Join(t.TempDir(), "update.mcaddon")
	writeArchive(t, archive, root)

	plan, err := AnalyzePackImport(cfg, archive, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()

	if plan.UpdateCount() != 1 || plan.AddCount() != 1 {
		t.Fatalf("counts update=%d add=%d, want 1/1", plan.UpdateCount(), plan.AddCount())
	}

	results, err := ApplyImportPlan(cfg, plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2", len(results))
	}

	bpManifest, err := LoadManifest(filepath.Join(cfg.ServerBehaviorPackDir(), "bp_old", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, bpManifest.Header.Version, [3]uint32{1, 1, 0})
	if _, err := os.Stat(filepath.Join(cfg.ServerResourcePackDir(), "rp_new", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "bp_new")); !os.IsNotExist(err) {
		t.Fatalf("new BP folder should not exist: %v", err)
	}
}

func TestApplyImportPlanRollsBackOnFailure(t *testing.T) {
	cfg := addPackConfig(t)
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "a_update", "A Pack", "data", "bp-uuid", [3]uint32{1, 0, 0})

	root := t.TempDir()
	updateSource := createVersionedTestPack(t, root, "a_update", "A Pack", "data", "bp-uuid", [3]uint32{1, 1, 0})
	if err := os.WriteFile(filepath.Join(updateSource, "new.txt"), []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	createVersionedTestPack(t, root, "b_new", "B Pack", "resources", "rp-uuid", [3]uint32{1, 0, 0})
	archive := filepath.Join(t.TempDir(), "mixed.zip")
	writeArchive(t, archive, root)

	plan, err := AnalyzePackImport(cfg, archive, false)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()
	if plan.UpdateCount() != 1 || plan.AddCount() != 1 {
		t.Fatalf("counts update=%d add=%d, want 1/1", plan.UpdateCount(), plan.AddCount())
	}

	blocked := filepath.Join(cfg.ServerResourcePackDir(), "b_new")
	if err := os.MkdirAll(blocked, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyImportPlan(cfg, plan); err == nil {
		t.Fatal("apply succeeded despite conflicting destination")
	}

	active := filepath.Join(cfg.ServerBehaviorPackDir(), "a_update")
	manifest, err := LoadManifest(filepath.Join(active, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, manifest.Header.Version, [3]uint32{1, 0, 0})
	if _, err := os.Stat(filepath.Join(active, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("new file remained after rollback: %v", err)
	}
	if info, err := os.Stat(blocked); err != nil || !info.IsDir() {
		t.Fatalf("pre-existing conflicting directory was removed: err=%v", err)
	}
	backups, err := filepath.Glob(filepath.Join(
		cfg.ServerDir,
		"delpacks",
		"updates",
		"*",
		"server",
		"behavior_packs",
		"a_update",
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Fatalf("backups remained after rollback: %v", backups)
	}
}

func TestAddPackDoesNotReplaceExistingPack(t *testing.T) {
	cfg := addPackConfig(t)
	oldSource := createVersionedTestPack(t, t.TempDir(), "example", "Example", "data", "bp-uuid", [3]uint32{1, 0, 0})
	if _, err := AddPack(cfg, oldSource, false); err != nil {
		t.Fatal(err)
	}

	newSource := createVersionedTestPack(t, t.TempDir(), "example", "Example", "data", "bp-uuid", [3]uint32{1, 1, 0})
	if _, err := AddPack(cfg, newSource, false); err == nil {
		t.Fatal("AddPack replaced an existing pack")
	}

	manifest, err := LoadManifest(filepath.Join(cfg.ServerBehaviorPackDir(), "example", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertVersion(t, manifest.Header.Version, [3]uint32{1, 0, 0})
}

func TestAnalyzePackImportRejectsSystemPackUpdate(t *testing.T) {
	cfg := addPackConfig(t)
	writeVersionedPackAt(t, cfg.ServerBehaviorPackDir(), "vanilla", "Vanilla", "data", "sys-uuid", [3]uint32{1, 0, 0})

	source := createVersionedTestPack(t, t.TempDir(), "vanilla", "Vanilla", "data", "sys-uuid", [3]uint32{1, 1, 0})
	plan, err := AnalyzePackImport(cfg, source, false)
	if err == nil {
		plan.Close()
		t.Fatal("system pack update was accepted")
	}
	if !strings.Contains(err.Error(), "system pack") {
		t.Fatalf("error = %v, want system pack error", err)
	}
}

func TestApplyImportStatusesPreservesEnabledState(t *testing.T) {
	packs := []Pack{
		{Path: "/server/example", Status: StatusOff},
		{Path: "/server/other", Status: StatusOn},
		{Path: "/server/new", Status: StatusOff},
	}
	results := []ImportResult{
		{Pack: Pack{Path: "/server/example"}, Previous: &Pack{Path: "/server/example", Status: StatusOn}},
		{Pack: Pack{Path: "/server/other"}, Previous: &Pack{Path: "/server/other", Status: StatusOff}},
		{Pack: Pack{Path: "/server/new"}},
	}

	ApplyImportStatuses(packs, results)

	if packs[0].Status != StatusOn {
		t.Fatalf("updated enabled pack status = %v, want ON", packs[0].Status)
	}
	if packs[1].Status != StatusOff {
		t.Fatalf("updated disabled pack status = %v, want OFF", packs[1].Status)
	}
	if packs[2].Status != StatusOff {
		t.Fatalf("added pack status = %v, want OFF", packs[2].Status)
	}
}

func TestReorderEnabledPacksKeepsPreviousOrder(t *testing.T) {
	packs := []Pack{
		{Path: "/server/a", Status: StatusOn},
		{Path: "/server/c", Status: StatusOff},
		{Path: "/server/b", Status: StatusOn},
	}
	previous := []Pack{
		{Path: "/server/c", Status: StatusOff},
		{Path: "/server/a", Status: StatusOn},
		{Path: "/server/b", Status: StatusOn},
	}

	ReorderEnabledPacks(packs, previous)

	if packs[0].Path != "/server/c" || packs[0].Status != StatusOff {
		t.Fatalf("packs[0] = %#v", packs[0])
	}
	if packs[1].Path != "/server/a" || packs[1].Status != StatusOn {
		t.Fatalf("packs[1] = %#v", packs[1])
	}
	if packs[2].Path != "/server/b" || packs[2].Status != StatusOn {
		t.Fatalf("packs[2] = %#v", packs[2])
	}
}

func TestImportNamesMatchUsesResolvedDisplayNames(t *testing.T) {
	tests := []struct {
		name      string
		candidate Pack
		existing  Pack
		want      bool
	}{
		{
			name:      "same resolved name",
			candidate: Pack{Name: "pack.name", DisplayName: "Better", FolderName: "new"},
			existing:  Pack{Name: "pack.name", DisplayName: "Better", FolderName: "old"},
			want:      true,
		},
		{
			name:      "same localization key but different resolved names",
			candidate: Pack{Name: "pack.name", DisplayName: "Better", FolderName: "new"},
			existing:  Pack{Name: "pack.name", DisplayName: "Chemistry", FolderName: "old"},
			want:      false,
		},
		{
			name:      "unresolved localization keys",
			candidate: Pack{Name: "pack.name", DisplayName: "pack.name", FolderName: "new"},
			existing:  Pack{Name: "pack.name", DisplayName: "pack.name", FolderName: "old"},
			want:      false,
		},
		{
			name:      "same folder name",
			candidate: Pack{Name: "pack.name", DisplayName: "Better", FolderName: "same"},
			existing:  Pack{Name: "pack.name", DisplayName: "Chemistry", FolderName: "same"},
			want:      true,
		},
		{
			name:      "different names",
			candidate: Pack{Name: "First", DisplayName: "First", FolderName: "one"},
			existing:  Pack{Name: "Second", DisplayName: "Second", FolderName: "two"},
			want:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := importNamesMatch(tt.candidate, tt.existing); got != tt.want {
				t.Fatalf("importNamesMatch = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestImportPlanItemVersionFlags(t *testing.T) {
	downgrade := ImportPlanItem{Action: ImportActionUpdate, VersionCompare: -1}
	if !downgrade.IsDowngrade() || downgrade.SameVersion() {
		t.Fatalf("downgrade flags = same:%v downgrade:%v", downgrade.SameVersion(), downgrade.IsDowngrade())
	}
	same := ImportPlanItem{Action: ImportActionUpdate, VersionCompare: 0}
	if !same.SameVersion() || same.IsDowngrade() {
		t.Fatalf("same flags = same:%v downgrade:%v", same.SameVersion(), same.IsDowngrade())
	}
	add := ImportPlanItem{Action: ImportActionAdd, VersionCompare: 0}
	if add.SameVersion() || add.IsDowngrade() {
		t.Fatalf("add item should not have update version flags")
	}
}

func createVersionedTestPack(
	t *testing.T,
	root, folder, name, moduleType, uuid string,
	version [3]uint32,
) string {
	t.Helper()
	return writeVersionedPackAt(t, root, folder, name, moduleType, uuid, version)
}

func writeVersionedPackAt(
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

func assertVersion(t *testing.T, got []uint32, want [3]uint32) {
	t.Helper()
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("version = %v, want %v", got, want)
	}
}
