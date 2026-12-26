package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
)

const (
	sortField = iota
	pinnedFirstField
	startTabField
	confirmPromptField
	historyHeightField
	backupDirField
	settingsFieldCount
)

var sortLabels = map[string]string{
	"newest":   "Newest first",
	"oldest":   "Oldest first",
	"modified": "Recently modified",
	"name":     "Name A–Z",
	"library":  "Library order",
}

var historyHeightLabels = map[string]string{
	"quarter":       "Quarter (25%)",
	"half":          "Half (50%)",
	"three-quarter": "Three quarters (75%)",
	"full":          "Full screen",
}

func (m *model) reload(keep string) {
	settings, err := config.Load(m.configPath)
	if err != nil {
		m.setStatus(err.Error(), true)
		return
	}
	library, err := store.Load(m.path)
	if err != nil {
		m.setStatus(err.Error(), true)
		return
	}
	m.settings, m.library = settings, library
	m.refresh(keep)
	m.setStatus("Library and settings reloaded", false)
}

func (m *model) openSettings() {
	m.mode, m.settingsDraft, m.settingsField = settingsMode, m.settings, 0
	m.backupDirInput = textinput.New()
	m.backupDirInput.Prompt = ""
	m.backupDirInput.Placeholder = "Default"
	m.backupDirInput.Width = max(8, min(56, m.width-4)-17)
	m.backupDirInput.SetValue(m.settings.BackupDir)
	m.setStatus("", false)
}

func (m *model) moveSetting(direction int) tea.Cmd {
	m.backupDirInput.Blur()
	m.settingsField = (m.settingsField + settingsFieldCount + direction) % settingsFieldCount
	if m.settingsField == backupDirField {
		return m.backupDirInput.Focus()
	}
	return nil
}

func (m *model) updateSettings(message tea.Msg) tea.Cmd {
	if event, ok := message.(tea.KeyMsg); ok {
		key := event.String()
		switch key {
		case "esc":
			m.mode = browseMode
			m.setStatus("", false)
			return nil
		case "up", "shift+tab":
			return m.moveSetting(-1)
		case "down", "tab":
			return m.moveSetting(1)
		case "ctrl+s":
			m.saveSettings()
			return nil
		case "f3":
			return m.openLocations()
		case "left", "right", " ":
			direction := 1
			if key == "left" {
				direction = -1
			}
			switch m.settingsField {
			case sortField:
				m.settingsDraft.Sort = nextSetting(config.SortOrders, m.settingsDraft.Sort, direction)
			case pinnedFirstField:
				m.settingsDraft.PinnedFirst = !m.settingsDraft.PinnedFirst
			case startTabField:
				m.settingsDraft.StartTab = nextSetting(config.StartTabs, m.settingsDraft.StartTab, direction)
			case confirmPromptField:
				m.settingsDraft.ConfirmPrompt = !m.settingsDraft.ConfirmPrompt
			case historyHeightField:
				m.settingsDraft.HistoryHeight = nextSetting(config.HistoryHeights, m.settingsDraft.HistoryHeight, direction)
			}
		}
	}
	var command tea.Cmd
	if m.settingsField == backupDirField {
		m.backupDirInput, command = m.backupDirInput.Update(message)
	}
	return command
}

func (m *model) saveSettings() {
	original, draft := m.settings, m.settingsDraft
	draft.BackupDir = m.backupDirInput.Value()
	if draft.BackupDir != original.BackupDir {
		if err := config.CheckBackupDirectory(draft.BackupDir); err != nil {
			m.setStatus(err.Error(), true)
			return
		}
	}
	settings, err := config.Update(m.configPath, func(current *config.Settings) {
		if draft.Sort != original.Sort {
			current.Sort = draft.Sort
		}
		if draft.PinnedFirst != original.PinnedFirst {
			current.PinnedFirst = draft.PinnedFirst
		}
		if draft.StartTab != original.StartTab {
			current.StartTab = draft.StartTab
		}
		if draft.BackupDir != original.BackupDir {
			current.BackupDir = draft.BackupDir
		}
		if draft.HistoryHeight != original.HistoryHeight {
			current.HistoryHeight = draft.HistoryHeight
		}
		if draft.ConfirmPrompt != original.ConfirmPrompt {
			current.ConfirmPrompt = draft.ConfirmPrompt
		}
	})
	if err != nil {
		m.setStatus(err.Error(), true)
		return
	}
	entry, _ := m.current()
	m.settings, m.mode = settings, browseMode
	m.refresh(entry.Name)
	m.setStatus("Settings saved", false)
}

func nextSetting(choices []string, current string, direction int) string {
	index := max(0, slices.Index(choices, current))
	return choices[(index+direction+len(choices))%len(choices)]
}

func (m *model) settingsView(width int) []string {
	width = min(width, 56)
	draft := m.settingsDraft
	pinned := "Off"
	if draft.PinnedFirst {
		pinned = "On"
	}
	confirmPrompt := "Off"
	if draft.ConfirmPrompt {
		confirmPrompt = "On"
	}
	startTab := categories[tabIndex(draft.StartTab)].label
	lines := []string{m.bold(mint, "Settings")}
	if m.height > 12 {
		lines = append(lines, "")
	}
	for i, setting := range [backupDirField][2]string{
		{"Sort order", sortLabels[draft.Sort]},
		{"Pinned first", pinned},
		{"Start tab", startTab},
		{"Confirm prompt", confirmPrompt},
		{"History height", historyHeightLabels[draft.HistoryHeight]},
	} {
		label := "  " + setting[0]
		value := setting[1]
		if i == m.settingsField {
			label = m.bold(amber, "› "+setting[0])
			value = "‹ " + value + " ›"
		}
		if width < 38 {
			value = setting[1]
		}
		lines = append(lines, ends(label, m.tone(sky, value), width))
	}
	draft.BackupDir = m.backupDirInput.Value()
	if m.settingsField == backupDirField {
		lines = append(lines, m.bold(amber, "› Backup folder")+"  "+m.backupDirInput.View())
	} else {
		value := "Default"
		if draft.BackupDir != "" {
			value = oneLine(draft.BackupDir)
		}
		lines = append(lines, ends("  Backup folder", m.tone(sky, fit(value, width-18)), width))
	}
	hints := [...]string{
		"Sort applies to all entry types. Search ranks matches by relevance.",
		"Moves pinned entries to the top of the All tab.",
		"Opens this tab when the workbench starts.",
		"On opens a review before sending. Confirm run determines the send key.",
		"Sets the height of the findo history picker.",
		"Use an absolute folder path or leave blank for the default. Existing backups stay where they are.",
	}
	lines = append(lines, "")
	for _, line := range strings.Split(ansi.Wrap(hints[m.settingsField], width, ""), "\n") {
		lines = append(lines, m.tone(muted, line))
	}
	if m.settingsField == backupDirField && draft.BackupDir == "" {
		for _, line := range strings.Split(ansi.Wrap(oneLine(draft.BackupDirectory(m.path)), width, ""), "\n") {
			lines = append(lines, m.tone(sky, line))
		}
	}
	return lines
}
