package internal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ImportAction represents how a candidate pack is imported.
type ImportAction int

const (
	// ImportActionAdd installs a candidate as a new pack.
	ImportActionAdd ImportAction = iota
	// ImportActionUpdate replaces an installed pack with a candidate.
	ImportActionUpdate
)

func (a ImportAction) String() string {
	switch a {
	case ImportActionAdd:
		return "ADD"
	case ImportActionUpdate:
		return "UPDATE"
	default:
		return "UNKNOWN"
	}
}

// ImportMatchReason explains why a candidate was matched to an installed pack.
type ImportMatchReason int

const (
	// ImportMatchNone means the candidate is treated as a new pack.
	ImportMatchNone ImportMatchReason = iota
	// ImportMatchUUID matches an installed pack by type and UUID.
	ImportMatchUUID
	// ImportMatchName matches an installed pack by type and name or folder name.
	ImportMatchName
)

func (r ImportMatchReason) String() string {
	switch r {
	case ImportMatchUUID:
		return "UUID match"
	case ImportMatchName:
		return "name match"
	default:
		return "none"
	}
}

// ImportPlanItem describes one candidate pack in an import plan.
type ImportPlanItem struct {
	Action         ImportAction
	Candidate      Pack
	Existing       Pack
	MatchReason    ImportMatchReason
	UUIDChanged    bool
	VersionCompare int
}

// SameVersion reports whether an update has the same version as the installed
// pack.
func (i ImportPlanItem) SameVersion() bool {
	return i.Action == ImportActionUpdate && i.VersionCompare == 0
}

// IsDowngrade reports whether an update has an older version than the
// installed pack.
func (i ImportPlanItem) IsDowngrade() bool {
	return i.Action == ImportActionUpdate && i.VersionCompare < 0
}

// ImportPlan is the result of analyzing a pack archive or directory before
// changing the filesystem.
type ImportPlan struct {
	InputPath string
	ToWorld   bool
	Items     []ImportPlanItem

	workDir      string
	archiveInput bool
}

// HasUpdates reports whether the plan contains at least one update.
func (p *ImportPlan) HasUpdates() bool {
	return p.UpdateCount() > 0
}

// UpdateCount returns the number of updates in the plan.
func (p *ImportPlan) UpdateCount() int {
	count := 0
	for _, item := range p.Items {
		if item.Action == ImportActionUpdate {
			count++
		}
	}
	return count
}

// AddCount returns the number of new packs in the plan.
func (p *ImportPlan) AddCount() int {
	count := 0
	for _, item := range p.Items {
		if item.Action == ImportActionAdd {
			count++
		}
	}
	return count
}

// Close removes temporary import files. It is safe to call more than once.
func (p *ImportPlan) Close() error {
	if p == nil || p.workDir == "" {
		return nil
	}

	err := os.RemoveAll(p.workDir)
	p.workDir = ""
	return err
}

// ImportResult describes one pack installed by ApplyImportPlan.
type ImportResult struct {
	Pack        Pack
	Previous    *Pack
	UUIDChanged bool
}

// AnalyzePackImport extracts and analyzes a pack archive or directory without
// modifying the installed packs.
//
// The returned plan must be closed with Close when it is no longer needed.
func AnalyzePackImport(cfg Config, inputPath string, toWorld bool) (*ImportPlan, error) {
	inputPath = strings.TrimSpace(inputPath)
	if inputPath == "" {
		return nil, errors.New("pack path is empty")
	}

	inputInfo, err := os.Stat(inputPath)
	if err != nil {
		return nil, fmt.Errorf("stat pack path %s: %w", inputPath, err)
	}

	workDir, err := os.MkdirTemp("", "bdspackman-import-*")
	if err != nil {
		return nil, fmt.Errorf("create import work directory: %w", err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(workDir)
		}
	}()

	root := inputPath
	if inputInfo.IsDir() {
		resolved, err := filepath.EvalSymlinks(inputPath)
		if err != nil {
			return nil, fmt.Errorf("resolve pack directory %s: %w", inputPath, err)
		}
		root = resolved
	}
	archiveInput := !inputInfo.IsDir()
	archiveName := ""
	if archiveInput {
		archiveName = archiveBaseName(inputPath)
		root = filepath.Join(workDir, "input")
		if err := extractArchive(inputPath, root); err != nil {
			return nil, err
		}
	}
	if err := extractNestedArchives(root); err != nil {
		return nil, err
	}

	candidates, err := discoverAddPacks(root, cfg.Language, archiveName)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no pack manifest found in %s", inputPath)
	}

	scanCfg := cfg
	scanCfg.ShowSystemPacks = true
	existing, err := ScanPacks(scanCfg)
	if err != nil {
		return nil, fmt.Errorf("scan installed packs: %w", err)
	}

	plan, err := buildImportPlan(inputPath, toWorld, candidates, existing)
	if err != nil {
		return nil, err
	}

	plan.workDir = workDir
	plan.archiveInput = archiveInput
	cleanup = false
	return plan, nil
}

func buildImportPlan(
	inputPath string,
	toWorld bool,
	candidates []Pack,
	existingPacks []Pack,
) (*ImportPlan, error) {
	location := PackLocationServer
	if toWorld {
		location = PackLocationWorld
	}

	plan := &ImportPlan{
		InputPath: inputPath,
		ToWorld:   toWorld,
		Items:     make([]ImportPlanItem, len(candidates)),
	}

	claimed := make(map[int]struct{})
	candidateUUIDs := make(map[PackType]map[string]struct{})
	candidateFolders := make(map[PackType]map[string]struct{})

	for ci := range candidates {
		candidate := candidates[ci]
		candidate.Location = location

		if candidateUUIDs[candidate.Type] == nil {
			candidateUUIDs[candidate.Type] = make(map[string]struct{})
		}
		if _, exists := candidateUUIDs[candidate.Type][candidate.UUID]; exists {
			return nil, fmt.Errorf(
				"multiple %s packs in the import share UUID %s",
				candidate.Type,
				candidate.UUID,
			)
		}
		candidateUUIDs[candidate.Type][candidate.UUID] = struct{}{}

		targetUUIDIndex := -1
		otherLocation := PackLocationServer
		hasOtherLocation := false

		for ei, existing := range existingPacks {
			if existing.Type != candidate.Type || existing.UUID != candidate.UUID {
				continue
			}

			if existing.Location == location {
				if targetUUIDIndex != -1 {
					return nil, fmt.Errorf(
						"multiple installed %s packs share UUID %s in %s",
						candidate.Type,
						candidate.UUID,
						location,
					)
				}
				targetUUIDIndex = ei
				continue
			}

			if !hasOtherLocation {
				hasOtherLocation = true
				otherLocation = existing.Location
			}
		}

		if targetUUIDIndex == -1 && hasOtherLocation {
			return nil, fmt.Errorf(
				"a %s pack with UUID %s already exists in %s",
				candidate.Type,
				candidate.UUID,
				otherLocation,
			)
		}

		if targetUUIDIndex != -1 {
			existing := existingPacks[targetUUIDIndex]
			if hasOtherLocation {
				return nil, fmt.Errorf(
					"a %s pack with UUID %s also exists in %s; resolve the duplicate before updating",
					candidate.Type,
					candidate.UUID,
					otherLocation,
				)
			}
			if err := validateUpdateTarget(existing); err != nil {
				return nil, err
			}
			if _, exists := claimed[targetUUIDIndex]; exists {
				return nil, fmt.Errorf(
					"multiple packs in the import match the same installed pack: %s",
					existing.FolderName,
				)
			}
			claimed[targetUUIDIndex] = struct{}{}

			plan.Items[ci] = ImportPlanItem{
				Action:         ImportActionUpdate,
				Candidate:      candidate,
				Existing:       existing,
				MatchReason:    ImportMatchUUID,
				VersionCompare: compareVersion(candidate.Version, existing.Version),
			}
			continue
		}

		var nameMatches []int
		for ei, existing := range existingPacks {
			if existing.Type != candidate.Type || existing.Location != location {
				continue
			}
			if importNamesMatch(candidate, existing) {
				nameMatches = append(nameMatches, ei)
			}
		}
		if len(nameMatches) > 1 {
			return nil, fmt.Errorf(
				"multiple installed %s packs match %q; cannot determine the update target",
				candidate.Type,
				candidate.Name,
			)
		}
		if len(nameMatches) == 1 {
			ei := nameMatches[0]
			existing := existingPacks[ei]
			if err := validateUpdateTarget(existing); err != nil {
				return nil, err
			}
			if _, exists := claimed[ei]; exists {
				return nil, fmt.Errorf(
					"multiple packs in the import match the same installed pack: %s",
					existing.FolderName,
				)
			}
			claimed[ei] = struct{}{}

			plan.Items[ci] = ImportPlanItem{
				Action:         ImportActionUpdate,
				Candidate:      candidate,
				Existing:       existing,
				MatchReason:    ImportMatchName,
				UUIDChanged:    existing.UUID != candidate.UUID,
				VersionCompare: compareVersion(candidate.Version, existing.Version),
			}
			continue
		}

		if candidateFolders[candidate.Type] == nil {
			candidateFolders[candidate.Type] = make(map[string]struct{})
		}
		if _, exists := candidateFolders[candidate.Type][candidate.FolderName]; exists {
			return nil, fmt.Errorf(
				"multiple %s packs in the import use destination directory %s",
				candidate.Type,
				candidate.FolderName,
			)
		}
		candidateFolders[candidate.Type][candidate.FolderName] = struct{}{}

		plan.Items[ci] = ImportPlanItem{
			Action:    ImportActionAdd,
			Candidate: candidate,
		}
	}

	return plan, nil
}

func importNamesMatch(candidate, existing Pack) bool {
	if candidate.FolderName != "" && candidate.FolderName == existing.FolderName {
		return true
	}

	candidateName := candidate.DisplayName
	if candidateName == "" {
		candidateName = candidate.Name
	}
	existingName := existing.DisplayName
	if existingName == "" {
		existingName = existing.Name
	}
	if candidateName == "" || existingName == "" {
		return false
	}
	// 未解決のローカライズキー（例: pack.name）同士は別パックでも一致する
	// ため、名前一致の手掛かりには使わない。
	if candidateName == candidate.Name && strings.Contains(candidateName, ".") {
		return false
	}
	if existingName == existing.Name && strings.Contains(existingName, ".") {
		return false
	}
	return candidateName == existingName
}

func validateUpdateTarget(existing Pack) error {
	switch existing.Status {
	case StatusSystem:
		return fmt.Errorf("system pack cannot be updated: %s", existing.FolderName)
	case StatusError:
		if existing.Error != nil {
			return fmt.Errorf(
				"pack with errors cannot be updated: %s: %w",
				existing.FolderName,
				existing.Error,
			)
		}
		return fmt.Errorf("pack with errors cannot be updated: %s", existing.FolderName)
	case StatusDuplicate:
		return fmt.Errorf("duplicate pack cannot be updated: %s", existing.FolderName)
	default:
		return nil
	}
}

// addConflictError returns the conflict error used by AddPack when an update
// would be required.
func (p *ImportPlan) addConflictError() error {
	for _, item := range p.Items {
		if item.Action != ImportActionUpdate {
			continue
		}
		if item.MatchReason == ImportMatchUUID {
			return fmt.Errorf(
				"a %s pack with UUID %s already exists",
				item.Candidate.Type,
				item.Candidate.UUID,
			)
		}
		if item.Candidate.FolderName == item.Existing.FolderName {
			return fmt.Errorf(
				"destination directory already exists: %s",
				item.Existing.FolderName,
			)
		}
		return fmt.Errorf(
			"a %s pack matching %s already exists",
			item.Candidate.Type,
			item.Existing.FolderName,
		)
	}
	return errors.New("update required")
}

type appliedImportChange struct {
	dest   string
	backup string
	update bool
}

// ApplyImportPlan applies a previously analyzed import plan. Updates move the
// old pack to delpacks/updates before installing the new contents, preserving
// the original folder name. All changes are rolled back on failure.
func ApplyImportPlan(cfg Config, plan *ImportPlan) ([]ImportResult, error) {
	if plan == nil {
		return nil, errors.New("import plan is nil")
	}
	if len(plan.Items) == 0 {
		return nil, errors.New("import plan has no packs")
	}

	sources := make([]string, len(plan.Items))
	if plan.archiveInput {
		for i := range plan.Items {
			sources[i] = plan.Items[i].Candidate.Path
		}
	} else {
		if plan.workDir == "" {
			return nil, errors.New("import plan work directory is missing")
		}
		for i := range plan.Items {
			stagePath := filepath.Join(plan.workDir, "stage", fmt.Sprintf("%d", i))
			if err := CopyDir(
				plan.Items[i].Candidate.Path,
				stagePath,
				FileOperationOptions{},
			); err != nil {
				return nil, fmt.Errorf(
					"stage pack %s: %w",
					plan.Items[i].Candidate.FolderName,
					err,
				)
			}
			sources[i] = stagePath
		}
	}

	backupRoot := ""
	if plan.HasUpdates() {
		root, err := nextUpdateBackupRoot(
			filepath.Join(cfg.ServerDir, "delpacks", "updates"),
			time.Now(),
		)
		if err != nil {
			return nil, err
		}
		backupRoot = root
	}

	var changes []appliedImportChange
	results := make([]ImportResult, 0, len(plan.Items))

	for i := range plan.Items {
		item := plan.Items[i]
		source := sources[i]
		candidate := item.Candidate

		var destination string
		var previous *Pack
		if item.Action == ImportActionUpdate {
			existing := item.Existing
			destination = existing.Path
			previous = &existing
		} else {
			destination = filepath.Join(
				packDirectoryForLocation(cfg, candidate.Type, candidate.Location),
				candidate.FolderName,
			)
		}

		if item.Action == ImportActionAdd {
			if _, err := os.Stat(destination); err == nil {
				return failImport(
					fmt.Errorf("destination directory already exists: %s", destination),
					changes,
					backupRoot,
				)
			} else if !errors.Is(err, os.ErrNotExist) {
				return failImport(
					fmt.Errorf("stat destination directory %s: %w", destination, err),
					changes,
					backupRoot,
				)
			}

			if err := CopyDir(source, destination, FileOperationOptions{}); err != nil {
				_ = RemovePath(destination)
				return failImport(
					fmt.Errorf("install pack %s: %w", candidate.FolderName, err),
					changes,
					backupRoot,
				)
			}
			changes = append(changes, appliedImportChange{dest: destination})
		} else {
			backupPath := filepath.Join(
				backupRoot,
				importLocationDirName(item.Existing.Location),
				importKindDirName(item.Existing.Type),
				item.Existing.FolderName,
			)
			if err := MovePath(item.Existing.Path, backupPath, FileOperationOptions{}); err != nil {
				return failImport(
					fmt.Errorf("back up pack %s: %w", item.Existing.FolderName, err),
					changes,
					backupRoot,
				)
			}
			changes = append(changes, appliedImportChange{
				dest:   destination,
				backup: backupPath,
				update: true,
			})

			if err := CopyDir(source, destination, FileOperationOptions{}); err != nil {
				return failImport(
					fmt.Errorf("update pack %s: %w", item.Existing.FolderName, err),
					changes,
					backupRoot,
				)
			}
		}

		installed := candidate
		installed.Path = destination
		installed.ManifestPath = filepath.Join(destination, "manifest.json")
		installed.FolderName = filepath.Base(destination)
		results = append(results, ImportResult{
			Pack:        installed,
			Previous:    previous,
			UUIDChanged: item.UUIDChanged,
		})
	}

	return results, nil
}

func failImport(
	cause error,
	changes []appliedImportChange,
	backupRoot string,
) ([]ImportResult, error) {
	if err := rollbackImportChanges(changes); err != nil {
		return nil, fmt.Errorf("%w (rollback failed: %v)", cause, err)
	}
	if backupRoot != "" {
		_ = os.RemoveAll(backupRoot)
	}
	return nil, cause
}

func rollbackImportChanges(changes []appliedImportChange) error {
	var errs []error
	for i := len(changes) - 1; i >= 0; i-- {
		change := changes[i]
		if err := RemovePath(change.dest); err != nil {
			errs = append(errs, err)
		}
		if change.update {
			if err := MovePath(
				change.backup,
				change.dest,
				FileOperationOptions{},
			); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func nextUpdateBackupRoot(rootDir string, now time.Time) (string, error) {
	stamp := now.Format("20060102-150405")
	for sequence := 0; ; sequence++ {
		name := stamp
		if sequence > 0 {
			name = fmt.Sprintf("%s-%02d", stamp, sequence)
		}
		path := filepath.Join(rootDir, name)
		_, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
	}
}

func importLocationDirName(location PackLocation) string {
	if location == PackLocationWorld {
		return "world"
	}
	return "server"
}

func importKindDirName(packType PackType) string {
	if packType == PackTypeResource {
		return "resource_packs"
	}
	return "behavior_packs"
}

// ApplyImportStatuses carries the enabled/disabled state of replaced packs to
// the packs returned by a rescan.
func ApplyImportStatuses(packs []Pack, results []ImportResult) {
	for _, result := range results {
		if result.Previous == nil {
			continue
		}

		previousStatus := result.Previous.Status
		if previousStatus != StatusOn && previousStatus != StatusOff {
			continue
		}

		for i := range packs {
			if packs[i].Path == result.Pack.Path {
				packs[i].Status = previousStatus
				break
			}
		}
	}
}

// ReorderEnabledPacks restores the previous ON pack order after an update.
// This keeps the world pack application order stable when an update changes a
// pack's UUID or version in a way that makes a fresh scan treat it as OFF.
func ReorderEnabledPacks(packs []Pack, previousPacks []Pack) {
	onByPath := make(map[string]Pack)
	for _, pack := range packs {
		if pack.Status == StatusOn {
			onByPath[pack.Path] = pack
		}
	}

	orderedOn := make([]Pack, 0, len(onByPath))
	used := make(map[string]struct{}, len(onByPath))
	for _, previous := range previousPacks {
		if previous.Status != StatusOn {
			continue
		}
		pack, ok := onByPath[previous.Path]
		if !ok {
			continue
		}
		if _, exists := used[previous.Path]; exists {
			continue
		}
		orderedOn = append(orderedOn, pack)
		used[previous.Path] = struct{}{}
	}
	for _, pack := range packs {
		if pack.Status != StatusOn {
			continue
		}
		if _, exists := used[pack.Path]; exists {
			continue
		}
		orderedOn = append(orderedOn, pack)
		used[pack.Path] = struct{}{}
	}

	ordered := make([]Pack, 0, len(packs))
	for status := StatusOff; status <= StatusSystem; status++ {
		if status == StatusOn {
			ordered = append(ordered, orderedOn...)
			continue
		}
		for _, pack := range packs {
			if pack.Status == status {
				ordered = append(ordered, pack)
			}
		}
	}
	if len(ordered) == len(packs) {
		copy(packs, ordered)
	}
}
