package internal

import (
	"os"
	"path/filepath"
	"testing"
)

// testDataDir is resolved at init time based on where go test is run from.
var testDataDir string

func init() {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	// If running from internal dir, go up to project root
	if filepath.Base(wd) == "internal" {
		wd = filepath.Dir(wd)
	}
	testDataDir = filepath.Join(wd, "internal", "testdata")
}

// TestLoadValidManifest tests that a valid manifest.json (without comments) can be loaded.
func TestLoadValidManifest(t *testing.T) {
	path := filepath.Join(testDataDir, "valid_manifest.json")

	manifest, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	t.Logf("Success: name=%s, uuid=%s", manifest.Header.Name, manifest.Header.UUID)

	// Validate required fields
	if manifest.Header.Name == "" {
		t.Error("manifest.header.name is missing")
	}
	if manifest.Header.UUID == "" {
		t.Error("manifest.header.uuid is missing")
	}
	if len(manifest.Header.Version) != 3 {
		t.Errorf("manifest.header.version must contain 3 elements, got %d", len(manifest.Header.Version))
	}
}

// TestLoadInvalidManifest tests that a manifest.json with JSONC-style comments
// (// and /* */) can be loaded successfully.
func TestLoadInvalidManifest(t *testing.T) {
	path := filepath.Join(testDataDir, "invalid_manifest.json")

	manifest, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	t.Logf("Success: name=%s, uuid=%s", manifest.Header.Name, manifest.Header.UUID)

	// Validate required fields
	if manifest.Header.Name == "" {
		t.Error("manifest.header.name is missing")
	}
	if manifest.Header.UUID == "" {
		t.Error("manifest.header.uuid is missing")
	}
	if len(manifest.Header.Version) != 3 {
		t.Errorf("manifest.header.version must contain 3 elements, got %d", len(manifest.Header.Version))
	}
}

// TestLoadDottedManifest tests that a manifest.json with dotted version format (1.0.0)
// can be loaded successfully when JSON parsing falls back to string extraction.
func TestLoadDottedManifest(t *testing.T) {
	path := filepath.Join(testDataDir, "valid_manifest_dotted.json")

	manifest, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	t.Logf("Success: name=%s, uuid=%s", manifest.Header.Name, manifest.Header.UUID)

	// Validate required fields
	const wantName = "Dotted Version Pack"
	if manifest.Header.Name != wantName {
		t.Errorf("unexpected name: got %q, want %q", manifest.Header.Name, wantName)
	}
	if manifest.Header.UUID == "" {
		t.Error("manifest.header.uuid is missing")
	}
	if len(manifest.Header.Version) != 3 {
		t.Errorf("manifest.header.version must contain 3 elements, got %d", len(manifest.Header.Version))
	}
}

// TestLoadQuotedManifest tests that a manifest.json with quoted version format ("1.0.2")
// can be loaded successfully when JSON parsing falls back to string extraction.
func TestLoadQuotedManifest(t *testing.T) {
	path := filepath.Join(testDataDir, "valid_manifest_quoted.json")

	manifest, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	t.Logf("Success: name=%s, uuid=%s", manifest.Header.Name, manifest.Header.UUID)

	// Validate required fields
	const wantName = "Quoted Version Pack"
	if manifest.Header.Name != wantName {
		t.Errorf("unexpected name: got %q, want %q", manifest.Header.Name, wantName)
	}
	if manifest.Header.UUID == "" {
		t.Error("manifest.header.uuid is missing")
	}
	if len(manifest.Header.Version) != 3 {
		t.Errorf("manifest.header.version must contain 3 elements, got %d", len(manifest.Header.Version))
	}
}

// TestExtractManifestFieldsName verifies that quoted names are extracted
// without dropping the final character, which previously caused
// localization keys such as "pack.name" to become "pack.nam".
func TestExtractManifestFieldsName(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "quoted name with dots",
			text: `{"header":{"name":"pack.name","uuid":"test-uuid","version":"1.0.2"}}`,
			want: "pack.name",
		},
		{
			name: "quoted name with spaces and special characters",
			text: `{"header":{"name":"Dimz's Armor HUD v1.0.2 (BP)","uuid":"test-uuid","version":"1.0.2"}}`,
			want: "Dimz's Armor HUD v1.0.2 (BP)",
		},
		{
			name: "quoted japanese name",
			text: `{"header":{"name":"リソースパック","uuid":"test-uuid","version":"1.0.2"}}`,
			want: "リソースパック",
		},
		{
			name: "unquoted name",
			text: `{"header":{"name":plainname,"uuid":"test-uuid","version":"1.0.2"}}`,
			want: "plainname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, _, _, err := extractManifestFields(tt.text)
			if err != nil {
				t.Fatalf("extractManifestFields failed: %v", err)
			}
			if got != tt.want {
				t.Errorf("name = %q, want %q", got, tt.want)
			}
		})
	}
}
