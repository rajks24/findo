package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rajks24/findo/internal/shell"
	"github.com/rajks24/findo/internal/store"
)

var shellAliasWord = regexp.MustCompile(`^[\pL\pN_+./:-]+$`)

func (m *model) openShellAliases() tea.Cmd {
	m.mode, m.shellAliasIndex = shellAliasesMode, 0
	m.shellAliasQuery = textinput.New()
	m.shellAliasQuery.Prompt = "/ "
	m.shellAliasQuery.Placeholder = "Find by name or expansion"
	m.shellAliasQuery.Width = max(12, min(64, m.width-12))
	if len(m.shellAliases) == 0 {
		return nil
	}
	return m.shellAliasQuery.Focus()
}

func (m *model) matchingShellAliases() []store.Entry {
	query := strings.ToLower(strings.TrimSpace(m.shellAliasQuery.Value()))
	if query == "" {
		return m.shellAliases
	}
	var matches []store.Entry
	for _, entry := range m.shellAliases {
		if strings.Contains(strings.ToLower(entry.Name), query) || strings.Contains(strings.ToLower(entry.Command), query) {
			matches = append(matches, entry)
		}
	}
	return matches
}

func (m *model) updateShellAliases(message tea.Msg) tea.Cmd {
	if key, ok := message.(tea.KeyMsg); ok {
		delta, page := 0, max(1, m.height-10)
		switch key.String() {
		case "esc":
			m.shellAliasQuery.Blur()
			m.mode = browseMode
			return nil
		case "enter", "ctrl+s":
			matches := m.matchingShellAliases()
			if m.shellAliasIndex >= len(matches) {
				return nil
			}
			entry := matches[m.shellAliasIndex]
			if key.String() == "ctrl+s" {
				var saved *store.Entry
				if index := m.library.Index(entry.Name); index >= 0 {
					saved = &m.library.Entries[index]
					if saved.Type != "alias" {
						m.setStatus("The library already uses "+entry.Name+" for another entry type", true)
						return nil
					}
					entry = *saved
				}
				m.shellAliasQuery.Blur()
				m.openEntryEditor(saved, &entry)
				m.form.override = entry.Name
				return m.focusEditor(bodyField)
			}
			text := entry.Name
			// zsh expands unquoted alias words. A definition containing shell
			// syntax can be listed as an alias but its name isn't a single word.
			if !shellAliasWord.MatchString(text) {
				text = shell.NormalizeLineEndings(entry.Command)
			}
			if text == "" {
				m.setStatus("This alias has no command to send", true)
				return nil
			}
			m.shellAliasQuery.Blur()
			m.result = Result{Text: text}
			return tea.Quit
		case "up":
			delta = -1
		case "down":
			delta = 1
		case "pgup":
			delta = -page
		case "pgdown":
			delta = page
		}
		if delta != 0 {
			m.shellAliasIndex = max(0, min(m.shellAliasIndex+delta, len(m.matchingShellAliases())-1))
			return nil
		}
	}
	previous := m.shellAliasQuery.Value()
	var command tea.Cmd
	m.shellAliasQuery, command = m.shellAliasQuery.Update(message)
	if m.shellAliasQuery.Value() != previous {
		m.shellAliasIndex = 0
	}
	return command
}

func (m *model) shellAliasesView(width, height int) []string {
	title := m.bold(mint, "Shell aliases")
	if m.shellAliases == nil {
		return []string{title, "", m.tone(muted, "Open the Workbench from an integrated zsh session to browse its aliases.")}
	}
	if len(m.shellAliases) == 0 {
		return []string{title, "", m.tone(muted, "This zsh session has no externally defined regular aliases.")}
	}
	matches := m.matchingShellAliases()
	lines := []string{
		ends(title, m.tone(muted, fmt.Sprintf("%d shown", len(matches))), width),
		m.tone(muted, "Current zsh session · * has a findo override"),
		m.shellAliasQuery.View(),
		m.tone(rule, strings.Repeat("─", width)),
	}
	if len(matches) == 0 {
		return append(lines, m.tone(muted, "No matching aliases"))
	}
	rows := max(1, height-len(lines))
	start := max(0, min(m.shellAliasIndex-rows/2, len(matches)-rows))
	nameWidth := min(22, width/3)
	for i := start; i < min(len(matches), start+rows); i++ {
		entry := matches[i]
		name := oneLine(entry.Name)
		if index := m.library.Index(entry.Name); index >= 0 && m.library.Entries[index].AliasOrigin == store.AliasOverrideFromZsh {
			name += " *"
		}
		label := pad(name, nameWidth) + "  " + oneLine(entry.Command)
		if i == m.shellAliasIndex {
			label = m.block(ink, selected, pad(label, width))
		}
		lines = append(lines, label)
	}
	return lines
}
