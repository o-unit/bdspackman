package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles keyboard input.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	// ターミナルサイズ変更
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.ViewportWidth = size.Width
		m.ViewportHeight = size.Height
		m.updateInputWidths()
		if m.Mode == ModeAddInput {
			m.ensureAddBrowseCursorVisible()
		} else {
			m.ensurePackCursorVisible()
		}
		return m, nil
	}

	switch m.Mode {
	case ModeAddInput:
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.Type {
			case tea.KeyEnter:
				m.enterAddFromBrowse()
				return m, nil

			case tea.KeyUp:
				m.moveAddBrowseCursor(-1)
				return m, nil

			case tea.KeyDown:
				m.moveAddBrowseCursor(1)
				return m, nil

			case tea.KeyTab:
				m.completeAddPath()
				m.refreshAddBrowseForInput()
				return m, nil

			case tea.KeyEsc:
				m.leaveAddMode()
				m.setStatus(StatusLevelInfo, "Add cancelled.")
				return m, nil

			case tea.KeyCtrlC:
				return m, tea.Quit
			}
		}

		before := m.AddInput.Value()
		var cmd tea.Cmd
		m.AddInput, cmd = m.AddInput.Update(msg)
		if m.AddInput.Value() != before {
			m.invalidateAddCompletion()
			m.refreshAddBrowseForInput()
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.Mode {
		case ModeNormal:
			switch msg.String() {
			case "ctrl+c", "esc":
				return m, tea.Quit
			case "up":
				m.moveUp()
			case "down":
				m.moveDown()
			case " ":
				m.toggleCurrent()
			case "enter":
				m.enterSaveConfirm()
			case "m", "M":
				m.moveCurrentPackLocation()
			case "d", "D":
				m.enterDeleteConfirm()
			case "r", "R":
				m.enterRenameDirMode()
			case "A":
				m.enterAddMode(false)
			case "a":
				m.enterAddMode(true)
			case "ctrl+up":
				m.moveCurrentUp()
			case "ctrl+down":
				m.moveCurrentDown()
			}

		case ModeConfirmSave:
			switch msg.String() {
			case "y", "Y":
				m.save()
			case "n", "N", "esc":
				m.enterNormalMode()
			case "ctrl+c":
				return m, tea.Quit
			}

		case ModeConfirmDelete:
			switch msg.String() {
			case "y", "Y":
				m.deleteCurrentPack()
			case "n", "N", "esc":
				m.enterNormalMode()
			case "ctrl+c":
				return m, tea.Quit
			}

		case ModeConfirmUpdate:
			switch msg.String() {
			case "y", "Y":
				m.applyPendingPlan()
			case "n", "N", "esc":
				m.cancelPendingPlan()
			case "ctrl+c":
				m.discardPendingPlan()
				return m, tea.Quit
			}

		case ModeRenameDir:
			switch msg.Type {
			case tea.KeyEnter:
				m.renameCurrentPackDirectory()
			case tea.KeyBackspace, tea.KeyDelete:
				m.renameInputBackspace()
			case tea.KeyEsc:
				m.enterNormalMode()
			case tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyRunes:
				m.renameInputAppend(string(msg.Runes))
			}
		}
	}

	if m.Mode != ModeAddInput {
		m.ensurePackCursorVisible()
	}

	return m, nil
}
