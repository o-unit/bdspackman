package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/o-unit/bdspackman/internal"
)

func (m *Model) setHelp(message string) {
	m.HelpMessage = message
}

// updateHelp updates the help message according to the current mode.
func (m *Model) updateHelp() {

	switch m.Mode {

	case ModeNormal:
		m.HelpMessage =
			"↑↓ Move  Ctrl+↑↓ Reorder  Space Toggle  Enter Save  A Add(Server)  a Add(World)  M Move  D Delete  R Rename  Esc Quit"

	case ModeConfirmSave:
		m.HelpMessage =
			"Y Save  N Cancel"
	case ModeConfirmDelete:
		m.HelpMessage =
			"Y Delete  N Cancel"
	case ModeConfirmUpdate:
		m.HelpMessage =
			"Y Apply  N Cancel"
	case ModeRenameDir:
		m.HelpMessage =
			"Enter Rename  Backspace DeleteChar  Esc Cancel"
	case ModeAddInput:
		m.HelpMessage =
			"↑↓ Select  Enter Open/Add  Tab Complete  Esc Cancel"
	default:
		m.HelpMessage = ""
	}
}

// updateStatusFromSelection updates the message for the selected pack.
func (m *Model) updateStatusFromSelection() {

	if len(m.Packs) == 0 {
		m.SelectionMessage = StatusMessage{}
		return
	}

	pack := m.Packs[m.Cursor]

	switch pack.Status {

	case internal.StatusError:

		if pack.Error != nil {
			m.setSelectionStatus(StatusLevelError, pack.Error.Error())
		} else {
			m.setSelectionStatus(StatusLevelError, "Unknown error.")
		}

	case internal.StatusSystem:
		m.setSelectionStatus(StatusLevelSelection, "System pack")

	case internal.StatusOn:
		m.setSelectionStatus(StatusLevelSelection, "Enabled")

	case internal.StatusOff:
		m.setSelectionStatus(StatusLevelSelection, "Disabled")

	default:
		m.SelectionMessage = StatusMessage{}
	}
}

// enterSaveConfirm switches to save confirmation mode.
func (m *Model) enterSaveConfirm() {

	m.Mode = ModeConfirmSave

	m.setStatus(StatusLevelConfirm, "Save changes? (Y=yes / N=no)")
	m.updateHelp()
}

func (m *Model) enterDeleteConfirm() {
	if len(m.Packs) == 0 {
		return
	}

	pack := m.Packs[m.Cursor]
	if pack.Status == internal.StatusSystem {
		m.setStatus(StatusLevelWarning, "System pack cannot be deleted.")
		return
	}

	m.Mode = ModeConfirmDelete
	m.setStatus(StatusLevelConfirm, "Delete "+pack.FolderName+"? (Y=yes / N=no)")
	m.updateHelp()
}

func (m *Model) enterRenameDirMode() {
	if len(m.Packs) == 0 {
		return
	}

	pack := m.Packs[m.Cursor]
	if pack.Status == internal.StatusSystem {
		m.setStatus(StatusLevelWarning, "System pack cannot be renamed.")
		return
	}

	m.Mode = ModeRenameDir
	m.RenameInput = pack.FolderName
	m.updateRenameStatus()
	m.updateHelp()
}

// enterAddMode enters add-pack input mode.
func (m *Model) enterAddMode(toWorld bool) {
	m.AddToWorld = toWorld

	m.AddInput.SetValue("")
	m.AddInput.Focus()

	m.Mode = ModeAddInput
	m.updateHelp()

	m.invalidateAddCompletion()
	m.refreshAddBrowseForInput()

	if toWorld {
		m.setStatus(StatusLevelInfo, "Enter path to add pack to World.")
	} else {
		m.setStatus(StatusLevelInfo, "Enter path to add pack to Server.")
	}

}

// leaveAddMode leaves add-pack input mode.
func (m *Model) leaveAddMode() {
	m.AddInput.SetValue("")
	m.AddInput.Blur()

	m.invalidateAddCompletion()
	m.resetAddBrowseState()
	m.Mode = ModeNormal
	m.updateHelp()
	m.ensurePackCursorVisible()
}

func (m *Model) resetAddBrowseState() {
	m.AddBrowseDir = ""
	m.AddBrowseRows = nil
	m.AddBrowseCursor = -1
	m.AddBrowseOffset = 0
	m.AddBrowseErr = nil
}

func (m *Model) loadAddBrowse(dir, prefix string) {
	rows, err := loadAddBrowseRows(dir, prefix)
	m.AddBrowseDir = dir
	m.AddBrowseRows = rows
	m.AddBrowseErr = err
	m.AddBrowseCursor = -1
	m.AddBrowseOffset = 0
}

// refreshAddBrowseForInput updates the browser from the current input value.
func (m *Model) refreshAddBrowseForInput() {
	dir, prefix := resolveAddBrowseTarget(m.AddInput.Value())
	m.loadAddBrowse(dir, prefix)
}

// setAddBrowseCursor selects a browser row and reflects its path in the input.
func (m *Model) setAddBrowseCursor(cursor int) {
	if cursor < 0 || cursor >= len(m.AddBrowseRows) {
		return
	}
	m.AddBrowseCursor = cursor
	m.AddInput.SetValue(m.AddBrowseRows[cursor].Path)
	m.AddInput.CursorEnd()
	m.invalidateAddCompletion()
	m.ensureAddBrowseCursorVisible()
}

// moveAddBrowseCursor moves the browser selection up or down.
func (m *Model) moveAddBrowseCursor(delta int) {
	rows := m.AddBrowseRows
	if len(rows) == 0 {
		return
	}

	cursor := m.AddBrowseCursor
	if cursor < 0 {
		if delta > 0 {
			cursor = 0
			if rows[0].IsParent && len(rows) > 1 {
				cursor = 1
			}
		} else if rows[0].IsParent {
			cursor = 0
		} else {
			cursor = len(rows) - 1
		}
	} else {
		cursor += delta
		if cursor < 0 {
			cursor = 0
		}
		if cursor >= len(rows) {
			cursor = len(rows) - 1
		}
	}

	m.setAddBrowseCursor(cursor)
}

func (m *Model) ensureAddBrowseCursorVisible() {
	if len(m.AddBrowseRows) == 0 {
		m.AddBrowseCursor = -1
		m.AddBrowseOffset = 0
		return
	}
	if m.AddBrowseCursor < 0 {
		m.AddBrowseOffset = 0
		return
	}
	if m.AddBrowseCursor >= len(m.AddBrowseRows) {
		m.AddBrowseCursor = len(m.AddBrowseRows) - 1
	}

	height := m.addBrowseListHeight()
	if m.AddBrowseCursor < m.AddBrowseOffset {
		m.AddBrowseOffset = m.AddBrowseCursor
	}
	if m.AddBrowseCursor >= m.AddBrowseOffset+height {
		m.AddBrowseOffset = m.AddBrowseCursor - height + 1
	}
	maxOffset := len(m.AddBrowseRows) - height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.AddBrowseOffset > maxOffset {
		m.AddBrowseOffset = maxOffset
	}
	if m.AddBrowseOffset < 0 {
		m.AddBrowseOffset = 0
	}
}

// enterAddFromBrowse handles Enter in add mode.
func (m *Model) enterAddFromBrowse() {
	if m.AddBrowseCursor >= 0 && m.AddBrowseCursor < len(m.AddBrowseRows) {
		row := m.AddBrowseRows[m.AddBrowseCursor]
		if row.IsDir {
			m.navigateAddBrowse(row.Dir)
			return
		}
		m.addPack(row.Path)
		return
	}

	path := strings.TrimSpace(m.AddInput.Value())
	if path == "" {
		m.leaveAddMode()
		m.setStatus(StatusLevelWarning, "No path specified.")
		return
	}
	m.addPack(path)
}

func (m *Model) navigateAddBrowse(dir string) {
	dir = filepath.Clean(dir)
	m.AddInput.SetValue(withTrailingSeparator(dir))
	m.AddInput.CursorEnd()
	m.invalidateAddCompletion()
	m.loadAddBrowse(dir, "")
}

func (m *Model) addPack(path string) {
	toWorld := m.AddToWorld
	m.leaveAddMode()

	plan, err := internal.AnalyzePackImport(m.Config, path, toWorld)
	if err != nil {
		m.setStatus(StatusLevelError, "Add failed: "+err.Error())
		return
	}

	if plan.HasUpdates() {
		m.PendingPlan = plan
		m.Mode = ModeConfirmUpdate
		m.updateHelp()
		m.setStatus(
			StatusLevelConfirm,
			fmt.Sprintf(
				"Apply %d update(s) and %d addition(s)? (Y=yes / N=no)",
				plan.UpdateCount(),
				plan.AddCount(),
			),
		)
		return
	}

	results, err := internal.ApplyImportPlan(m.Config, plan)
	_ = plan.Close()
	if err != nil {
		m.setStatus(StatusLevelError, "Add failed: "+err.Error())
		return
	}

	m.completeImport(results, "Add")
}

func (m *Model) cancelPendingPlan() {
	m.discardPendingPlan()
	m.Mode = ModeNormal
	m.updateHelp()
	m.setStatus(StatusLevelInfo, "Update cancelled.")
}

func (m *Model) discardPendingPlan() {
	if m.PendingPlan != nil {
		_ = m.PendingPlan.Close()
		m.PendingPlan = nil
	}
}

func (m *Model) applyPendingPlan() {
	plan := m.PendingPlan
	if plan == nil {
		m.enterNormalMode()
		return
	}
	m.PendingPlan = nil
	m.Mode = ModeNormal
	m.updateHelp()

	results, err := internal.ApplyImportPlan(m.Config, plan)
	_ = plan.Close()
	if err != nil {
		m.setStatus(StatusLevelError, "Update failed: "+err.Error())
		return
	}

	m.completeImport(results, "Update")
}

func (m *Model) completeImport(results []internal.ImportResult, verb string) {
	if len(results) == 0 {
		m.setStatus(StatusLevelError, verb+" failed: no packs were installed.")
		return
	}

	previousPacks := m.Packs
	packs, err := internal.ScanPacks(m.Config)
	if err != nil {
		m.setStatus(
			StatusLevelError,
			verb+" succeeded, but reload failed: "+err.Error(),
		)
		return
	}

	internal.ApplyImportStatuses(packs, results)
	hasUpdates := false
	for _, result := range results {
		if result.Previous != nil {
			hasUpdates = true
			break
		}
	}
	if hasUpdates {
		internal.ReorderEnabledPacks(packs, previousPacks)
	}

	m.Packs = packs
	m.Cursor = 0
	for i, pack := range packs {
		if pack.Path == results[0].Pack.Path {
			m.Cursor = i
			break
		}
	}
	m.updateStatusFromSelection()
	m.ensurePackCursorVisible()

	// Save the world pack files to persist the new pack states.
	_, err = internal.SaveWorldPackFiles(m.Config, m.Packs, internal.SaveOptions{
		WorldJSONPrefix: m.Config.WorldJSONPrefix,
		WorldJSONDir:    m.Config.WorldJSONDir,
	})
	if err != nil {
		m.setStatus(StatusLevelError, "Save failed: "+err.Error())
		return
	}

	updates := 0
	adds := 0
	for _, result := range results {
		if result.Previous != nil {
			updates++
		} else {
			adds++
		}
	}

	location := results[0].Pack.Location
	switch {
	case updates == 0:
		m.setStatus(
			StatusLevelSuccess,
			fmt.Sprintf("Added %d pack(s) to %s.", adds, location),
		)
	case adds == 0:
		m.setStatus(
			StatusLevelSuccess,
			fmt.Sprintf("Updated %d pack(s) in %s.", updates, location),
		)
	default:
		m.setStatus(
			StatusLevelSuccess,
			fmt.Sprintf(
				"Updated %d pack(s) and added %d pack(s) in %s.",
				updates,
				adds,
				location,
			),
		)
	}
}

func importPlanDisplayLines(plan *internal.ImportPlan) []string {
	if plan == nil {
		return nil
	}

	lines := make([]string, 0, len(plan.Items)+1)
	for _, item := range plan.Items {
		switch item.Action {
		case internal.ImportActionUpdate:
			details := item.MatchReason.String()
			if item.UUIDChanged {
				details += ", UUID changed"
			}
			if item.SameVersion() {
				details += ", same version"
			} else if item.IsDowngrade() {
				details += ", downgrade"
			}
			if item.Candidate.FolderName != item.Existing.FolderName {
				details += ", folder kept: " + item.Existing.FolderName
			}
			lines = append(lines, fmt.Sprintf(
				"[UPDATE] %s %s: %s -> %s (%s)",
				item.Candidate.Type,
				importPlanDisplayName(item.Existing),
				importPlanVersion(item.Existing.Version),
				importPlanVersion(item.Candidate.Version),
				details,
			))
		case internal.ImportActionAdd:
			lines = append(lines, fmt.Sprintf(
				"[ADD] %s %s: %s",
				item.Candidate.Type,
				importPlanDisplayName(item.Candidate),
				importPlanVersion(item.Candidate.Version),
			))
		}
	}
	if plan.HasUpdates() {
		lines = append(lines, "Old packs are moved to delpacks/updates/.")
	}
	return lines
}

func importPlanDisplayName(pack internal.Pack) string {
	if pack.DisplayName != "" {
		return pack.DisplayName
	}
	if pack.Name != "" {
		return pack.Name
	}
	return pack.FolderName
}

func importPlanVersion(version []uint32) string {
	if len(version) == 0 {
		return "?"
	}
	if len(version) == 3 {
		return fmt.Sprintf("%d.%d.%d", version[0], version[1], version[2])
	}
	parts := make([]string, len(version))
	for i, value := range version {
		parts[i] = fmt.Sprintf("%d", value)
	}
	return strings.Join(parts, ".")
}

// completeAddPath performs filesystem path completion.
func (m *Model) completeAddPath() {

	current := strings.TrimSpace(m.AddInput.Value())

	// 入力が変わったら候補を再検索
	if current != m.LastCompletionInput {

		candidates, err := CompletePath(current)
		if err != nil || len(candidates) == 0 {
			return
		}

		m.AddCompletions = candidates
		m.AddCompletionIndex = 0
		m.LastCompletionInput = current
	}

	if len(m.AddCompletions) == 0 {
		return
	}

	m.AddInput.SetValue(m.AddCompletions[m.AddCompletionIndex])
	m.AddInput.CursorEnd()
	m.LastCompletionInput = m.AddInput.Value()

	m.AddCompletionIndex++
	if m.AddCompletionIndex >= len(m.AddCompletions) {
		m.AddCompletionIndex = 0
	}
}

// invalidateAddCompletion clears cached completion candidates.
func (m *Model) invalidateAddCompletion() {
	m.AddCompletions = nil
	m.AddCompletionIndex = 0
	m.LastCompletionInput = ""
}

func (m *Model) updateInputWidths() {

	width := m.ViewportWidth - 12

	if width < 20 {
		width = 20
	}

	m.AddInput.Width = width
}

// enterNormalMode switches back to normal mode.
func (m *Model) enterNormalMode() {

	m.Mode = ModeNormal
	m.RenameInput = ""
	m.clearStatus()
	m.updateHelp()
	m.ensurePackCursorVisible()
}

// ensurePackCursorVisible adjusts the pack list scroll offset so the cursor
// stays visible while the status summary remains on screen.
func (m *Model) ensurePackCursorVisible() {
	if len(m.Packs) == 0 {
		m.PackListOffset = 0
		return
	}
	if m.packListLineBudget() <= 0 {
		m.PackListOffset = 0
		return
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor >= len(m.Packs) {
		m.Cursor = len(m.Packs) - 1
	}

	start, _ := m.packListWindow()
	m.PackListOffset = start
}

// save writes the current pack configuration.
func (m *Model) save() {

	message, err := internal.SaveWorldPackFiles(
		m.Config,
		m.Packs,
		internal.SaveOptions{
			WorldJSONPrefix: m.Config.WorldJSONPrefix,
			WorldJSONDir:    m.Config.WorldJSONDir,
		},
	)

	m.enterNormalMode()

	if err != nil {
		m.setStatus(StatusLevelError, "Save failed: "+err.Error())
		return
	}

	m.setStatus(StatusLevelSuccess, message)
}

func (m *Model) deleteCurrentPack() {
	if len(m.Packs) == 0 {
		m.enterNormalMode()
		return
	}

	pack := m.Packs[m.Cursor]

	if err := internal.DeletePack(m.Config, pack); err != nil {
		m.enterNormalMode()
		m.setStatus(StatusLevelError, "Delete failed: "+err.Error())
		return
	}

	m.Packs = append(m.Packs[:m.Cursor], m.Packs[m.Cursor+1:]...)
	if m.Cursor >= len(m.Packs) && m.Cursor > 0 {
		m.Cursor--
	}

	m.enterNormalMode()
	m.setStatus(StatusLevelSuccess, "Deleted "+pack.FolderName+".")
	m.updateStatusFromSelection()
}

func (m *Model) updateRenameStatus() {
	m.setStatus(StatusLevelConfirm, "Directory name: "+m.RenameInput)
}

func (m *Model) renameInputAppend(text string) {
	m.RenameInput += text
	m.updateRenameStatus()
}

func (m *Model) renameInputBackspace() {
	if m.RenameInput == "" {
		m.updateRenameStatus()
		return
	}

	runes := []rune(m.RenameInput)
	m.RenameInput = string(runes[:len(runes)-1])
	m.updateRenameStatus()
}

func (m *Model) renameCurrentPackDirectory() {
	if len(m.Packs) == 0 {
		m.enterNormalMode()
		return
	}

	pack := &m.Packs[m.Cursor]
	oldName := pack.FolderName

	if err := internal.RenamePackDirectory(pack, m.RenameInput); err != nil {
		m.setStatus(StatusLevelError, "Rename failed: "+err.Error())
		return
	}

	m.enterNormalMode()

	if oldName == pack.FolderName {
		m.setStatus(StatusLevelWarning, "Directory name was not changed.")
	} else {
		m.setStatus(StatusLevelSuccess, "Renamed "+oldName+" to "+pack.FolderName+".")
	}

	m.updateStatusFromSelection()
}

// moveUp moves the cursor up by one line.
func (m *Model) moveUp() {

	if m.Cursor > 0 {
		m.Cursor--
		m.clearStatus()
	}

	m.updateStatusFromSelection()
}

// moveDown moves the cursor down by one line.
func (m *Model) moveDown() {

	if m.Cursor < len(m.Packs)-1 {
		m.Cursor++
		m.clearStatus()
	}

	m.updateStatusFromSelection()
}

// toggleCurrent toggles the currently selected pack.
func (m *Model) toggleCurrent() {

	if len(m.Packs) == 0 {
		return
	}

	pack := &m.Packs[m.Cursor]

	if pack.Status == internal.StatusDuplicate {

		m.setStatus(
			StatusLevelWarning,
			"Duplicate pack. Toggle the World pack instead.",
		)

		return
	}

	internal.TogglePack(pack)
	m.clearStatus()
	m.updateStatusFromSelection()

	// Save the world pack files to persist the toggle state
	message, err := internal.SaveWorldPackFiles(m.Config, m.Packs, internal.SaveOptions{
		WorldJSONPrefix: m.Config.WorldJSONPrefix,
		WorldJSONDir:    m.Config.WorldJSONDir,
	})
	if err != nil {
		m.setStatus(StatusLevelError, "Save failed: "+err.Error())
		return
	}
	_ = message
}

func (m *Model) moveCurrentPackLocation() {
	if len(m.Packs) == 0 {
		return
	}

	pack := &m.Packs[m.Cursor]

	if pack.Status == internal.StatusSystem {
		m.setStatus(StatusLevelWarning, "System pack cannot be moved.")
		return
	}

	if pack.Status == internal.StatusError {
		m.setStatus(StatusLevelWarning, "Pack with errors cannot be moved.")
		return
	}

	if pack.Status == internal.StatusDuplicate {
		m.setStatus(StatusLevelWarning, "Duplicate pack cannot be moved.")
		return
	}

	targetLocation, _ := internal.PackMoveTarget(m.Config, *pack)
	if m.hasPackConflict(*pack, targetLocation) {
		m.setStatus(StatusLevelWarning, "A pack with the same UUID already exists in the destination.")
		return
	}

	if err := internal.MovePack(m.Config, pack); err != nil {
		m.setStatus(StatusLevelError, "Move failed: "+err.Error())
		return
	}

	m.setStatus(
		StatusLevelSuccess,
		"Moved pack to "+pack.Location.String()+".",
	)
	m.updateStatusFromSelection()
}

func (m *Model) moveCurrentUp() {

	if m.Cursor <= 0 {
		return
	}

	m.Packs[m.Cursor], m.Packs[m.Cursor-1] =
		m.Packs[m.Cursor-1], m.Packs[m.Cursor]

	m.Cursor--

	m.clearStatus()
	m.updateStatusFromSelection()
}

func (m Model) hasPackConflict(pack internal.Pack, targetLocation internal.PackLocation) bool {
	if pack.UUID == "" {
		return false
	}

	for i := range m.Packs {
		other := m.Packs[i]
		if i == m.Cursor {
			continue
		}

		if other.Type != pack.Type {
			continue
		}

		if other.Location != targetLocation {
			continue
		}

		if other.UUID == pack.UUID {
			return true
		}
	}

	return false
}

func (m *Model) moveCurrentDown() {

	if m.Cursor >= len(m.Packs)-1 {
		return
	}

	m.Packs[m.Cursor], m.Packs[m.Cursor+1] =
		m.Packs[m.Cursor+1], m.Packs[m.Cursor]

	m.Cursor++

	m.clearStatus()
	m.updateStatusFromSelection()
}
