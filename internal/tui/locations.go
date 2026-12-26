package tui

import (
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/location"
)

type locationForm struct {
	original location.Defaults
	inputs   [2]textinput.Model
	focus    int
}

func (f *locationForm) resize(width int) {
	for i := range f.inputs {
		f.inputs[i].Width = max(8, width-18)
	}
}

func (m *model) openLocations() tea.Cmd {
	defaults, err := location.Load()
	if err != nil {
		m.setStatus(err.Error(), true)
		return nil
	}
	m.mode = locationsMode
	m.locations = locationForm{original: defaults}
	for i, value := range [2]string{defaults.Library, defaults.Preferences} {
		input := textinput.New()
		input.Prompt = ""
		input.Placeholder = "System default"
		input.SetValue(value)
		m.locations.inputs[i] = input
	}
	m.locations.resize(m.width - 4)
	m.setStatus("", false)
	return m.locations.inputs[0].Focus()
}

func (m *model) updateLocations(message tea.Msg) tea.Cmd {
	form := &m.locations
	if key, ok := message.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			form.inputs[form.focus].Blur()
			m.mode = settingsMode
			m.setStatus("", false)
			return nil
		case "tab", "shift+tab", "up", "down":
			form.inputs[form.focus].Blur()
			form.focus = 1 - form.focus
			return form.inputs[form.focus].Focus()
		case "ctrl+s":
			draft := location.Defaults{Library: form.inputs[0].Value(), Preferences: form.inputs[1].Value()}
			if draft == form.original {
				return nil
			}
			if err := config.UpdateLocations(func(current *location.Defaults) {
				if draft.Library != form.original.Library {
					current.Library = draft.Library
				}
				if draft.Preferences != form.original.Preferences {
					current.Preferences = draft.Preferences
				}
			}); err != nil {
				m.setStatus(err.Error(), true)
				return nil
			}
			form.original = draft
			m.setStatus("Paths saved. Reopen findo to switch.", false)
			return nil
		}
	}
	var command tea.Cmd
	form.inputs[form.focus], command = form.inputs[form.focus].Update(message)
	return command
}

func (m *model) locationsView(width, height int) []string {
	lines := []string{m.bold(mint, "Storage paths")}
	for _, row := range [][3]string{
		{"Library", m.path, "FINDO_FILE"},
		{"Preferences", m.configPath, "FINDO_CONFIG"},
		{"Backups", m.settings.BackupDirectory(m.path), ""},
	} {
		suffix := ""
		if row[2] != "" && os.Getenv(row[2]) != "" {
			suffix = " (" + row[2] + ")"
		}
		lines = append(lines, pad(row[0], 13)+m.tone(sky, oneLine(row[1])+suffix))
	}
	if height >= 9 {
		lines = append(lines, "")
	}
	for i, label := range [2]string{"Default library", "Default prefs"} {
		prefix := "  "
		color := muted
		if i == m.locations.focus {
			prefix, color = "› ", amber
		}
		lines = append(lines, m.tone(color, pad(prefix+label, 18))+m.locations.inputs[i].View())
	}
	lines = append(lines, m.tone(amber, "Files stay where they are."))
	if height >= 9 {
		lines = append(lines, m.tone(muted, fit("Blank resets a default. Missing files start empty or use default preferences.", width)),
			m.tone(muted, fit("Change Backup folder in Settings. Environment variables take precedence.", width)))
	}
	return lines
}
