package internal

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
)

func sampleExportPacks() []Pack {
	return []Pack{
		{
			Type:        PackTypeBehavior,
			Location:    PackLocationWorld,
			Status:      StatusOn,
			Version:     []uint32{1, 0, 2},
			FolderName:  "Dimz's Armor HUD v1.0.2 (BP)",
			DisplayName: "Dimz's Armor HUD §7v1.0.2 §5RP§r ## Do not translate",
			UUID:        "11111111-2222-3333-4444-555555555555",
		},
		{
			Type:        PackTypeResource,
			Location:    PackLocationServer,
			Status:      StatusOff,
			Version:     []uint32{2, 0, 0},
			FolderName:  "Comma, \"Quoted\" Pack",
			DisplayName: "Name, with \"quotes\"\nand newline",
			UUID:        "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		},
	}
}

func TestExportPackListCSVDefaultColumns(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Format: "csv"}

	if err := ExportPackList(&buf, cfg, sampleExportPacks()); err != nil {
		t.Fatalf("ExportPackList() error = %v", err)
	}

	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("csv parse error = %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}

	wantHeader := []string{"No", "Type", "Location", "Status", "Version", "Name"}
	if strings.Join(rows[0], "|") != strings.Join(wantHeader, "|") {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}

	wantFirst := []string{
		"1",
		"BP",
		"World",
		"ON",
		"1.0.2",
		"Dimz's Armor HUD §7v1.0.2 §5RP§r ## Do not translate",
	}
	if strings.Join(rows[1], "|") != strings.Join(wantFirst, "|") {
		t.Fatalf("first row = %#v, want %#v", rows[1], wantFirst)
	}

	wantSecond := []string{
		"2",
		"RP",
		"Server",
		"OFF",
		"2.0.0",
		"Name, with \"quotes\"\nand newline",
	}
	if strings.Join(rows[2], "|") != strings.Join(wantSecond, "|") {
		t.Fatalf("second row = %#v, want %#v", rows[2], wantSecond)
	}
}

func TestExportPackListCSVOptionalColumns(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Format: "csv", ShowUUID: true, ShowDirName: true}

	if err := ExportPackList(&buf, cfg, sampleExportPacks()); err != nil {
		t.Fatalf("ExportPackList() error = %v", err)
	}

	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("csv parse error = %v", err)
	}

	wantHeader := []string{
		"No", "Type", "Location", "Status", "Version", "UUID", "DirName", "Name",
	}
	if strings.Join(rows[0], "|") != strings.Join(wantHeader, "|") {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}

	if rows[1][5] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid = %q", rows[1][5])
	}
	if rows[1][6] != "Dimz's Armor HUD v1.0.2 (BP)" {
		t.Fatalf("dirName = %q", rows[1][6])
	}
}

func TestExportPackListJSONDefaultFields(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Format: "json"}

	if err := ExportPackList(&buf, cfg, sampleExportPacks()); err != nil {
		t.Fatalf("ExportPackList() error = %v", err)
	}

	var items []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &items); err != nil {
		t.Fatalf("json parse error = %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("item count = %d, want 2", len(items))
	}

	first := items[0]
	want := map[string]any{
		"no":       float64(1),
		"type":     "BP",
		"location": "World",
		"status":   "ON",
		"version":  "1.0.2",
		"name":     "Dimz's Armor HUD §7v1.0.2 §5RP§r ## Do not translate",
	}
	for key, value := range want {
		if first[key] != value {
			t.Fatalf("first[%q] = %#v, want %#v", key, first[key], value)
		}
	}
	if _, ok := first["uuid"]; ok {
		t.Fatalf("unexpected uuid field: %#v", first)
	}
	if _, ok := first["dirName"]; ok {
		t.Fatalf("unexpected dirName field: %#v", first)
	}

	if items[1]["status"] != "OFF" {
		t.Fatalf("second status = %#v, want OFF", items[1]["status"])
	}
}

func TestExportPackListJSONOptionalFields(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Format: "json", ShowUUID: true, ShowDirName: true}

	if err := ExportPackList(&buf, cfg, sampleExportPacks()); err != nil {
		t.Fatalf("ExportPackList() error = %v", err)
	}

	var items []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &items); err != nil {
		t.Fatalf("json parse error = %v", err)
	}

	if items[0]["uuid"] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("uuid = %#v", items[0]["uuid"])
	}
	if items[0]["dirName"] != "Dimz's Armor HUD v1.0.2 (BP)" {
		t.Fatalf("dirName = %#v", items[0]["dirName"])
	}
}

func TestExportPackListJSONEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportPackList(&buf, Config{Format: "json"}, nil); err != nil {
		t.Fatalf("ExportPackList() error = %v", err)
	}
	if strings.TrimSpace(buf.String()) != "[]" {
		t.Fatalf("json = %q, want []", buf.String())
	}
}

func TestExportPackListUnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	err := ExportPackList(&buf, Config{Format: "xml"}, sampleExportPacks())
	if err == nil {
		t.Fatal("ExportPackList() error = nil, want error")
	}
}
