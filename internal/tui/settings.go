package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
)

const (
	sortField = iota
	pinnedFirstField
	startTabField
	settingsFieldCount
)

var sortLabels = map[string]string{
	"newest":   "Newest first",
	"oldest":   "Oldest first",
	"modified": "Recently modified",
	"name":     "Name A–Z",
	"library":  "Library order",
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

func (m *model) updateSettings(key string) {
	switch key {
	case "esc":
		m.mode = browseMode
		m.setStatus("", false)
	case "up", "shift+tab":
		m.settingsField = (m.settingsField + settingsFieldCount - 1) % settingsFieldCount
	case "down", "tab":
		m.settingsField = (m.settingsField + 1) % settingsFieldCount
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
		}
	case "ctrl+s":
		original, draft := m.settings, m.settingsDraft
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
	startTab := categories[tabIndex(draft.StartTab)].label
	lines := []string{m.bold(mint, "Settings"), ""}
	for i, setting := range [settingsFieldCount][2]string{
		{"Sort order", sortLabels[draft.Sort]},
		{"Pinned first", pinned},
		{"Start tab", startTab},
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
	hints := [...]string{
		"Sort applies to all entry types. Search ranks matches by relevance.",
		"Moves pinned entries to the top of the All tab.",
		"Opens this tab when the workbench starts.",
	}
	lines = append(lines, "")
	for _, line := range strings.Split(ansi.Wrap(hints[m.settingsField], width, ""), "\n") {
		lines = append(lines, m.tone(muted, line))
	}
	return lines
}
