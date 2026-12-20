package internal

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxArchiveFiles = 100000

// AddPack imports packs from a directory or a .mcpack, .mcaddon, or .zip
// archive into the selected Server or World location. It either installs every
// discovered pack or removes any packs installed during a failed operation.
func AddPack(cfg Config, inputPath string, toWorld bool) ([]Pack, error) {
	plan, err := AnalyzePackImport(cfg, inputPath, toWorld)
	if err != nil {
		return nil, err
	}
	defer plan.Close()

	if plan.HasUpdates() {
		return nil, plan.addConflictError()
	}

	results, err := ApplyImportPlan(cfg, plan)
	if err != nil {
		return nil, err
	}

	installed := make([]Pack, 0, len(results))
	for _, result := range results {
		installed = append(installed, result.Pack)
	}
	return installed, nil
}

func extractNestedArchives(root string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !isPackArchive(path) {
			return walkErr
		}
		destination := path + ".contents"
		if err := extractArchive(path, destination); err != nil {
			return err
		}
		return nil
	})
}

func extractArchive(path, destination string) error {
	if !isPackArchive(path) {
		return fmt.Errorf("unsupported pack file: %s", path)
	}
	reader, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open archive %s: %w", path, err)
	}
	defer reader.Close()
	if len(reader.File) > maxArchiveFiles {
		return fmt.Errorf("archive contains too many files: %s", path)
	}
	if err := EnsureDir(destination); err != nil {
		return err
	}
	for _, file := range reader.File {
		target, err := safeArchivePath(destination, file.Name)
		if err != nil {
			return fmt.Errorf("extract archive %s: %w", path, err)
		}
		if file.FileInfo().IsDir() {
			if err := EnsureDir(target); err != nil {
				return err
			}
			continue
		}
		if !file.Mode().IsRegular() {
			continue
		}
		if err := EnsureDir(filepath.Dir(target)); err != nil {
			return err
		}
		in, err := file.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_EXCL, file.Mode().Perm())
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		in.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func safeArchivePath(root, name string) (string, error) {
	target := filepath.Join(root, filepath.FromSlash(name))
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if targetAbs != rootAbs && !isSubPath(targetAbs, rootAbs) {
		return "", fmt.Errorf("archive entry escapes destination: %s", name)
	}
	return targetAbs, nil
}

func isPackArchive(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".zip", ".mcpack", ".mcaddon":
		return true
	}
	return false
}

func discoverAddPacks(root, language, archiveName string) ([]Pack, error) {
	var packs []Pack
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "manifest.json" {
			return nil
		}
		manifest, err := LoadManifest(path)
		if err != nil {
			return fmt.Errorf("read manifest %s: %w", path, err)
		}
		packType, err := packTypeFromManifest(manifest)
		if err != nil {
			return fmt.Errorf("manifest %s: %w", path, err)
		}
		folder, err := importPackFolderName(path, root, archiveName, packType)
		if err != nil {
			return err
		}
		pack := Pack{Name: manifest.Header.Name, DisplayName: manifest.Header.Name, FolderName: folder, UUID: manifest.Header.UUID, Version: manifest.Header.Version, Type: packType, Path: filepath.Dir(path), ManifestPath: path, Status: StatusOff}
		pack.DisplayName = ResolveDisplayName(&pack, language)
		packs = append(packs, pack)
		return nil
	})
	if err != nil {
		return nil, err
	}
	resolveImportFolderNameCollisions(packs)
	return packs, nil
}

// importPackFolderName decides the installation folder name for a discovered
// pack. Explicit folders inside archives are kept as-is; generic nested
// archive names such as behaviors.mcpack or resources.mcpack are replaced
// with the outer archive name plus a pack type suffix.
func importPackFolderName(manifestPath, root, archiveName string, packType PackType) (string, error) {
	folder := filepath.Base(filepath.Dir(manifestPath))
	if strings.HasSuffix(folder, ".contents") {
		inner := strings.TrimSuffix(folder, ".contents")
		base := strings.TrimSuffix(inner, filepath.Ext(inner))
		if archiveName != "" && isGenericNestedArchiveName(base) {
			folder = archiveName + packTypeFolderSuffix(packType)
		} else {
			folder = base
		}
	} else if archiveName != "" && filepath.Clean(filepath.Dir(manifestPath)) == filepath.Clean(root) {
		// A top-level .mcpack/.zip with manifest.json at the root.
		folder = archiveName
	}
	return validatePackDirectoryName(folder)
}

func isGenericNestedArchiveName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "behavior", "behaviors", "behavior_pack", "behavior-pack", "bp",
		"resource", "resources", "resource_pack", "resource-pack", "rp",
		"data", "script", "scripts":
		return true
	}
	return false
}

func packTypeFolderSuffix(packType PackType) string {
	if packType == PackTypeResource {
		return "_RP"
	}
	return "_BP"
}

func archiveBaseName(path string) string {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	return strings.TrimSpace(base)
}

func resolveImportFolderNameCollisions(packs []Pack) {
	groups := make(map[string][]int, len(packs))
	for i := range packs {
		key := importFolderKey(packs[i], packs[i].FolderName)
		groups[key] = append(groups[key], i)
	}

	taken := make(map[string]struct{}, len(packs))
	for _, pack := range packs {
		key := importFolderKey(pack, pack.FolderName)
		if len(groups[key]) == 1 {
			taken[key] = struct{}{}
		}
	}

	seen := make(map[string]bool, len(groups))
	for i := range packs {
		key := importFolderKey(packs[i], packs[i].FolderName)
		if seen[key] {
			continue
		}
		seen[key] = true
		indexes := groups[key]
		if len(indexes) <= 1 {
			continue
		}
		resolveImportFolderNameGroup(packs, indexes, taken)
		for _, index := range indexes {
			taken[importFolderKey(packs[index], packs[index].FolderName)] = struct{}{}
		}
	}
}

func resolveImportFolderNameGroup(packs []Pack, indexes []int, taken map[string]struct{}) {
	displayNames := make(map[int]string, len(indexes))
	displayCounts := make(map[string]int, len(indexes))
	for _, index := range indexes {
		pack := packs[index]
		name := ""
		if isResolvedImportDisplayName(pack) {
			name = sanitizeImportFolderName(pack.DisplayName)
		}
		displayNames[index] = name
		if name != "" {
			displayCounts[importFolderKey(pack, name)]++
		}
	}

	for _, index := range indexes {
		pack := &packs[index]
		chosen := ""
		if name := displayNames[index]; name != "" && displayCounts[importFolderKey(*pack, name)] == 1 {
			if _, exists := taken[importFolderKey(*pack, name)]; !exists {
				chosen = name
			}
		}

		base := sanitizeImportFolderName(pack.FolderName)
		if base == "" {
			base = "pack"
		}
		if chosen == "" {
			if short := shortImportUUID(pack.UUID); short != "" {
				candidate := base + "-" + short
				if _, exists := taken[importFolderKey(*pack, candidate)]; !exists {
					chosen = candidate
				}
			}
		}
		if chosen == "" {
			for n := 2; ; n++ {
				candidate := fmt.Sprintf("%s-%d", base, n)
				if _, exists := taken[importFolderKey(*pack, candidate)]; !exists {
					chosen = candidate
					break
				}
			}
		}

		pack.FolderName = chosen
	}
}

func importFolderKey(pack Pack, folder string) string {
	return pack.Type.String() + "/" + folder
}

func isResolvedImportDisplayName(pack Pack) bool {
	name := pack.DisplayName
	if name == "" {
		return false
	}
	return !(name == pack.Name && strings.Contains(name, "."))
}

func sanitizeImportFolderName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '-'
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, name)
	name = strings.Trim(name, ". ")
	if name == "." || name == ".." {
		return ""
	}
	return name
}

func shortImportUUID(uuid string) string {
	compact := strings.ReplaceAll(strings.TrimSpace(uuid), "-", "")
	if compact == "" {
		return ""
	}
	if len(compact) > 8 {
		compact = compact[:8]
	}
	return strings.ToLower(compact)
}

func packTypeFromManifest(manifest *Manifest) (PackType, error) {
	if manifest.Header.UUID == "" || len(manifest.Header.Version) == 0 {
		return PackTypeBehavior, errors.New("header UUID and version are required")
	}
	for _, module := range manifest.Modules {
		switch module.Type {
		case "data", "script":
			return PackTypeBehavior, nil
		case "resources":
			return PackTypeResource, nil
		}
	}
	return PackTypeBehavior, errors.New("does not contain a data, script, or resources module")
}
