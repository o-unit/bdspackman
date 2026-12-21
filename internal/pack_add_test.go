package internal

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAddPackInstallsDirectoryIntoWorld(t *testing.T) {
	cfg := addPackConfig(t)
	source := createTestPack(t, t.TempDir(), "example", "data", "bp-uuid")

	packs, err := AddPack(cfg, source, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 {
		t.Fatalf("installed %d packs, want 1", len(packs))
	}
	if packs[0].Location != PackLocationWorld || packs[0].Type != PackTypeBehavior {
		t.Fatalf("installed pack = %#v", packs[0])
	}
	if _, err := os.Stat(filepath.Join(cfg.WorldBehaviorPackDir(), "example", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackInstallsSymlinkedDirectory(t *testing.T) {
	cfg := addPackConfig(t)
	source := createTestPack(t, t.TempDir(), "example", "data", "linked-uuid")
	link := filepath.Join(t.TempDir(), "linked-pack")
	if err := os.Symlink(source, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	packs, err := AddPack(cfg, link, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 || packs[0].FolderName != "example" {
		t.Fatalf("installed packs = %#v", packs)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "example", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackInstallsArchiveAndRejectsDuplicateUUID(t *testing.T) {
	cfg := addPackConfig(t)
	root := t.TempDir()
	source := createTestPack(t, root, "resource", "resources", "rp-uuid")
	archive := filepath.Join(t.TempDir(), "resource.mcpack")
	writeArchive(t, archive, source)
	if _, err := AddPack(cfg, archive, false); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPack(cfg, archive, true); err == nil {
		t.Fatal("duplicate UUID was accepted")
	}
}

func TestAddPackInstallsScriptOnlyBehaviorPack(t *testing.T) {
	cfg := addPackConfig(t)
	source := createTestPack(t, t.TempDir(), "script-pack", "script", "script-uuid")

	packs, err := AddPack(cfg, source, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 || packs[0].Type != PackTypeBehavior {
		t.Fatalf("installed packs = %#v", packs)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "script-pack", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestPackTypeFromManifestModules(t *testing.T) {
	tests := []struct {
		name     string
		modules  []ManifestModule
		wantType PackType
		wantErr  bool
	}{
		{name: "data module", modules: []ManifestModule{{Type: "data"}}, wantType: PackTypeBehavior},
		{name: "script module", modules: []ManifestModule{{Type: "script"}}, wantType: PackTypeBehavior},
		{name: "data and script modules", modules: []ManifestModule{{Type: "script"}, {Type: "data"}}, wantType: PackTypeBehavior},
		{name: "resources module", modules: []ManifestModule{{Type: "resources"}}, wantType: PackTypeResource},
		{name: "no supported module", modules: []ManifestModule{{Type: "unknown"}}, wantErr: true},
		{name: "no modules", modules: nil, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := packTypeFromManifest(&Manifest{
				Header: ManifestHeader{
					UUID:    "test-uuid",
					Version: []uint32{1, 0, 0},
				},
				Modules: tt.modules,
			})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.wantType {
				t.Fatalf("type = %v, want %v", got, tt.wantType)
			}
		})
	}
}

func TestAddPackRejectsArchivePathTraversal(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "unsafe.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, err := w.Create("../outside.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("unsafe")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPack(cfg, archive, false); err == nil {
		t.Fatal("path traversal archive was accepted")
	}
}

func TestAddPackRejectsMissingPath(t *testing.T) {
	_, err := AddPack(addPackConfig(t), filepath.Join(t.TempDir(), "missing.mcpack"), false)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v, want not exist", err)
	}
}

func TestAddPackNamesGenericNestedPacksFromOuterArchive(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Better-on-Bedrock-v1.2.0.mcaddon")
	bp := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"pack.name","uuid":"bp-uuid","version":[1,2,0]},"modules":[{"type":"script"}]}`),
	})
	rp := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"pack.name","uuid":"rp-uuid","version":[1,2,0]},"modules":[{"type":"resources"}]}`),
	})
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"behaviors.mcpack": bp,
		"resources.mcpack": rp,
	}))

	if _, err := AddPack(cfg, archive, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.WorldBehaviorPackDir(), "Better-on-Bedrock-v1.2.0_BP", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.WorldResourcePackDir(), "Better-on-Bedrock-v1.2.0_RP", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackNamesTopLevelFlatMcpackFromArchive(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Vanilla-Hammers-v3.1.1-Behavior-By-DARKLEXx.mcpack")
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"manifest.json":   []byte(`{"header":{"name":"Vanilla Hammers","uuid":"bp-uuid","version":[3,1,1]},"modules":[{"type":"data"}]}`),
		"scripts/main.js": []byte("console.log('ok')"),
	}))

	if _, err := AddPack(cfg, archive, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "Vanilla-Hammers-v3.1.1-Behavior-By-DARKLEXx", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackKeepsExplicitPackFolderInsideAddon(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Dimz-s-Armor-HUD-v1.0.2.mcaddon")
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"My Addon (BP)/manifest.json": []byte(`{"header":{"name":"My Addon BP","uuid":"bp-uuid","version":[1,0,2]},"modules":[{"type":"data"}]}`),
		"My Addon (RP)/manifest.json": []byte(`{"header":{"name":"My Addon RP","uuid":"rp-uuid","version":[1,0,2]},"modules":[{"type":"resources"}]}`),
	}))

	packs, err := AddPack(cfg, archive, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 2 {
		t.Fatalf("installed %d packs, want 2", len(packs))
	}
	if _, err := os.Stat(filepath.Join(cfg.WorldBehaviorPackDir(), "My Addon (BP)", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.WorldResourcePackDir(), "My Addon (RP)", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackUsesNamedNestedMcpackBaseName(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Excavators-Collection.mcaddon")
	bp := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"Vanilla Excavators","uuid":"bp-uuid","version":[3,0,0]},"modules":[{"type":"data"}]}`),
	})
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"excavators/Vanilla-Excavators-v3.0.0-Behavior.mcpack": bp,
	}))

	if _, err := AddPack(cfg, archive, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), "Vanilla-Excavators-v3.0.0-Behavior", "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestAddPackDisambiguatesCollidingPackFolderNames(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Collection.mcaddon")
	bp1 := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"Same Pack","uuid":"aaaaaaaa-1111-2222-3333-444444444444","version":[1,0,0]},"modules":[{"type":"data"}]}`),
	})
	bp2 := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"Same Pack","uuid":"bbbbbbbb-1111-2222-3333-444444444444","version":[1,0,0]},"modules":[{"type":"data"}]}`),
	})
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"one/behaviors.mcpack": bp1,
		"two/behaviors.mcpack": bp2,
	}))

	packs, err := AddPack(cfg, archive, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 2 {
		t.Fatalf("installed %d packs, want 2", len(packs))
	}
	names := map[string]bool{}
	for _, pack := range packs {
		names[pack.FolderName] = true
	}
	for _, want := range []string{"Collection_BP-aaaaaaaa", "Collection_BP-bbbbbbbb"} {
		if !names[want] {
			t.Fatalf("folder names = %v, want %s", names, want)
		}
		if _, err := os.Stat(filepath.Join(cfg.ServerBehaviorPackDir(), want, "manifest.json")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAddPackDisambiguatesCollidingNamesByDisplayName(t *testing.T) {
	cfg := addPackConfig(t)
	archive := filepath.Join(t.TempDir(), "Collection.mcaddon")
	bp1 := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"First Pack","uuid":"aaaaaaaa-1111-2222-3333-444444444444","version":[1,0,0]},"modules":[{"type":"data"}]}`),
	})
	bp2 := buildTestZip(t, map[string][]byte{
		"manifest.json": []byte(`{"header":{"name":"Second Pack","uuid":"bbbbbbbb-1111-2222-3333-444444444444","version":[1,0,0]},"modules":[{"type":"data"}]}`),
	})
	writeTestFile(t, archive, buildTestZip(t, map[string][]byte{
		"one/behaviors.mcpack": bp1,
		"two/behaviors.mcpack": bp2,
	}))

	packs, err := AddPack(cfg, archive, false)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, pack := range packs {
		names[pack.FolderName] = true
	}
	for _, want := range []string{"First Pack", "Second Pack"} {
		if !names[want] {
			t.Fatalf("folder names = %v, want %s", names, want)
		}
	}
}

func addPackConfig(t *testing.T) Config {
	t.Helper()
	root := t.TempDir()
	cfg := Config{ServerDir: root, WorldName: "world"}
	if err := os.MkdirAll(cfg.WorldDir(), 0755); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func createTestPack(t *testing.T, root, name, moduleType, uuid string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"header":{"name":"` + name + `","uuid":"` + uuid + `","version":[1,0,0]},"modules":[{"type":"` + moduleType + `"}]}`
	if err := os.WriteFile(filepath.Join(path, "manifest.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func buildTestZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, data := range files {
		out, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := out.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func writeArchive(t *testing.T, archive, source string) {
	t.Helper()
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	err = filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(filepath.Dir(source), path)
		if err != nil {
			return err
		}
		out, err := w.Create(rel)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = out.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
