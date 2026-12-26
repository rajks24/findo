package tui

import (
	"io"
	"path/filepath"
	"slices"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
)

func TestSettingsSaveSortAcrossTabsAndPreserveSelection(t *testing.T) {
	older := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(24 * time.Hour)
	m := &model{
		width: 100, height: 24, renderer: lipgloss.NewRenderer(io.Discard),
		settings: config.Defaults(), configPath: filepath.Join(t.TempDir(), "config.toml"), activeTag: "work",
		library: store.Library{Entries: []store.Entry{
			{Name: "new note", Type: "note", CreatedAt: newer, Tags: []string{"work"}, Pinned: true},
			{Name: "old note", Type: "note", CreatedAt: older, Tags: []string{"work"}},
			{Name: "new command", Type: "cmd", CreatedAt: newer, Tags: []string{"work"}},
			{Name: "old command", Type: "cmd", CreatedAt: older, Tags: []string{"work"}, Pinned: true},
		}},
	}
	m.refresh("")
	if !slices.Equal(m.visible, []int{2, 0, 3, 1}) {
		t.Fatalf("default sort should use timestamps, got %v", m.visible)
	}
	if !slices.Equal(m.typeNumbers, []int{1, 2, 1, 2}) {
		t.Fatalf("sorting changed the type numbers: %v", m.typeNumbers)
	}
	key := func(kind tea.KeyType) { m.Update(tea.KeyMsg{Type: kind}) }
	open := func() { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")}) }

	open()
	key(tea.KeyRight)
	key(tea.KeyEsc)
	if m.mode != browseMode || m.settings.Sort != "newest" {
		t.Fatal("Cancel should discard the draft")
	}
	open()
	key(tea.KeyRight)
	if _, err := config.Update(m.configPath, func(current *config.Settings) { current.StartTab = "notes" }); err != nil {
		t.Fatal(err)
	}
	key(tea.KeyCtrlS)
	selected, _ := m.current()
	if m.mode != browseMode || m.settings.Sort != "oldest" || selected.Name != "new command" ||
		m.settings.StartTab != "notes" || m.activeTag != "work" {
		t.Fatalf("save should retain selection, filter, and other settings: %+v, %s", m.settings, selected.Name)
	}
	for label, want := range map[string][]int{
		"all": {1, 3, 0, 2}, "pinned": {3, 0}, "notes": {1, 0}, "commands": {3, 2},
	} {
		m.category = tabIndex(label)
		m.refresh("")
		if !slices.Equal(m.visible, want) {
			t.Errorf("%s sorted to %v, want %v", label, m.visible, want)
		}
	}
	saved, err := config.Load(m.configPath)
	if err != nil || saved != m.settings {
		t.Fatalf("settings should persist: %+v, %v", saved, err)
	}
}

func TestSettingsEditsBackupFolder(t *testing.T) {
	dir := t.TempDir()
	m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard),
		settings: config.Defaults(), configPath: filepath.Join(dir, "config.toml"), path: filepath.Join(dir, "commands.toml")}
	m.openSettings()
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.settingsField != backupDirField || !m.backupDirInput.Focused() {
		t.Fatal("backup folder field should receive input focus")
	}
	want := filepath.Join(dir, "my backups")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(want), Paste: true})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	saved, err := config.Load(m.configPath)
	if err != nil || saved.BackupDir != want || m.mode != browseMode {
		t.Fatalf("save should persist the backup folder: %+v, %v", saved, err)
	}
}

func TestSettingsSavesHistoryHeight(t *testing.T) {
	m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard),
		settings: config.Defaults(), configPath: filepath.Join(t.TempDir(), "config.toml")}
	m.openSettings()
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	saved, err := config.Load(m.configPath)
	if err != nil || saved.HistoryHeight != "three-quarter" || m.mode != browseMode {
		t.Fatalf("save should persist the history height: %+v, %v", saved, err)
	}
}

func TestSettingsCanTurnOffPromptReview(t *testing.T) {
	m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard),
		settings: config.Defaults(), configPath: filepath.Join(t.TempDir(), "config.toml")}
	m.openSettings()
	for range confirmPromptField {
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	saved, err := config.Load(m.configPath)
	if err != nil || saved.ConfirmPrompt || m.mode != browseMode {
		t.Fatalf("save should turn off prompt review: %+v, %v", saved, err)
	}
}
