package internal

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
)

type packListRecord struct {
	No       int
	Type     string
	Location string
	Status   string
	Version  string
	UUID     string
	DirName  string
	Name     string
}

type packListJSONRecord struct {
	No       int     `json:"no"`
	Type     string  `json:"type"`
	Location string  `json:"location"`
	Status   string  `json:"status"`
	Version  string  `json:"version"`
	UUID     *string `json:"uuid,omitempty"`
	DirName  *string `json:"dirName,omitempty"`
	Name     string  `json:"name"`
}

// ExportPackList writes the pack list to w in the format specified by cfg.Format.
func ExportPackList(w io.Writer, cfg Config, packs []Pack) error {
	switch cfg.Format {
	case "csv":
		return writePackListCSV(w, cfg, packs)
	case "json":
		return writePackListJSON(w, cfg, packs)
	default:
		return fmt.Errorf(
			"unsupported format: %q (use csv or json)",
			cfg.Format,
		)
	}
}

func buildPackListRecords(cfg Config, packs []Pack) []packListRecord {
	records := make([]packListRecord, 0, len(packs))
	for i, pack := range packs {
		records = append(records, packListRecord{
			No:       i + 1,
			Type:     pack.Type.String(),
			Location: pack.Location.String(),
			Status:   pack.Status.String(),
			Version:  pack.VersionString(),
			UUID:     pack.UUID,
			DirName:  pack.FolderName,
			Name:     stripMinecraftCodes(pack.DisplayName),
		})
	}
	return records
}

func writePackListCSV(w io.Writer, cfg Config, packs []Pack) error {
	records := buildPackListRecords(cfg, packs)

	cw := csv.NewWriter(w)

	header := []string{"No", "Type", "Location", "Status", "Version"}
	if cfg.ShowUUID {
		header = append(header, "UUID")
	}
	if cfg.ShowDirName {
		header = append(header, "DirName")
	}
	header = append(header, "Name")

	if err := cw.Write(header); err != nil {
		return err
	}

	for _, record := range records {
		row := []string{
			strconv.Itoa(record.No),
			record.Type,
			record.Location,
			record.Status,
			record.Version,
		}
		if cfg.ShowUUID {
			row = append(row, record.UUID)
		}
		if cfg.ShowDirName {
			row = append(row, record.DirName)
		}
		row = append(row, record.Name)

		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func writePackListJSON(w io.Writer, cfg Config, packs []Pack) error {
	records := buildPackListRecords(cfg, packs)

	items := make([]packListJSONRecord, 0, len(records))
	for _, record := range records {
		item := packListJSONRecord{
			No:       record.No,
			Type:     record.Type,
			Location: record.Location,
			Status:   record.Status,
			Version:  record.Version,
			Name:     record.Name,
		}
		if cfg.ShowUUID {
			uuid := record.UUID
			item.UUID = &uuid
		}
		if cfg.ShowDirName {
			dirName := record.DirName
			item.DirName = &dirName
		}
		items = append(items, item)
	}

	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	return encoder.Encode(items)
}
