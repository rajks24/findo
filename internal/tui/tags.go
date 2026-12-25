package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type tagOption struct {
	key, name string
	count     int
}

type tagPicker struct {
	input   textinput.Model
	options []tagOption
	matches []tagOption
	cursor  int
	adding  bool
}

func tagKey(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}

func (m *model) openTags(adding bool) tea.Cmd {
	tab := categories[m.category]
	excluded := make(map[string]bool)
	if adding {
		for _, tag := range m.draft().Tags {
			excluded[tagKey(tag)] = true
		}
	}
	options := make(map[string]tagOption)
	for _, entry := range m.library.Entries {
		if !adding && !tab.includes(entry) {
			continue
		}
		seen := make(map[string]bool, len(entry.Tags))
		for _, tag := range entry.Tags {
			key := tagKey(tag)
			if key == "" || seen[key] || excluded[key] || (adding && strings.Contains(tag, ",")) {
				continue
			}
			seen[key] = true
			option := options[key]
			if option.count == 0 {
				option.key, option.name = key, strings.TrimSpace(tag)
			}
			option.count++
			options[key] = option
		}
	}
	picker := tagPicker{input: textinput.New(), adding: adding}
	picker.input.Prompt = ""
	picker.input.Placeholder = "Find a tag"
	picker.input.Width = max(12, min(64, m.width-12))
	for _, option := range options {
		picker.options = append(picker.options, option)
	}
	slices.SortFunc(picker.options, func(a, b tagOption) int { return strings.Compare(a.key, b.key) })
	picker.filter()
	if !adding && m.activeTag != "" {
		index := slices.IndexFunc(picker.matches, func(option tagOption) bool { return option.key == m.activeTag })
		picker.cursor = max(0, index)
	}
	m.tags, m.mode = picker, tagMode
	return m.tags.input.Focus()
}

func (p *tagPicker) filter() {
	query := strings.TrimPrefix(tagKey(p.input.Value()), "#")
	p.matches = p.matches[:0]
	if !p.adding && query == "" {
		p.matches = append(p.matches, tagOption{name: "All tags"})
	}
	for _, option := range p.options {
		if strings.Contains(option.key, query) {
			p.matches = append(p.matches, option)
		}
	}
	p.cursor = 0
}

func (m *model) updateTags(message tea.Msg) tea.Cmd {
	picker := &m.tags
	if key, ok := message.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			return m.closeTags()
		case "enter":
			if len(picker.matches) == 0 {
				return nil
			}
			option := picker.matches[picker.cursor]
			if picker.adding {
				input := &m.form.fields[tagsField-nameField]
				tags := strings.TrimSpace(input.Value())
				if tags != "" && !strings.HasSuffix(tags, ",") {
					tags += ","
				}
				input.SetValue(strings.TrimSpace(tags + " " + option.name))
				input.CursorEnd()
			} else {
				m.selectTag(option.key)
			}
			return m.closeTags()
		case "up":
			picker.cursor = max(0, picker.cursor-1)
			return nil
		case "down":
			picker.cursor = min(max(0, len(picker.matches)-1), picker.cursor+1)
			return nil
		}
	}
	before := picker.input.Value()
	var command tea.Cmd
	picker.input, command = picker.input.Update(message)
	if picker.input.Value() != before {
		picker.filter()
	}
	return command
}

func (m *model) closeTags() tea.Cmd {
	adding := m.tags.adding
	m.tags = tagPicker{}
	m.mode = browseMode
	if adding {
		m.mode = editMode
		m.sizeEditor()
		return m.focusEditor(tagsField)
	}
	return nil
}

func (m *model) selectTag(key string) {
	if key == m.activeTag {
		return
	}
	entry, _ := m.current()
	m.activeTag, m.cursor, m.details = key, 0, false
	m.refresh(entry.Name)
}

func (m *model) tagView(width, height int) []string {
	picker := &m.tags
	title := "Tags · " + categories[m.category].label
	if picker.adding {
		title = "Add an existing tag"
	}
	lines := []string{m.bold(mint, title), m.bold(sky, "/ ") + picker.input.View(), ""}
	if len(picker.matches) == 0 {
		return append(lines, m.tone(muted, "No matching tags"))
	}
	rows := max(1, height-len(lines))
	start := max(0, min(picker.cursor-rows/2, len(picker.matches)-rows))
	for i := start; i < min(len(picker.matches), start+rows); i++ {
		option := picker.matches[i]
		name, count := option.name, ""
		if option.key != "" {
			name = "#" + oneLine(name)
			count = fmt.Sprint(option.count)
		}
		marker := "  "
		if !picker.adding && option.key == m.activeTag {
			marker = "✓ "
		}
		row := ends(marker+name, count, width)
		if i == picker.cursor {
			row = m.block(ink, selected, row)
		}
		lines = append(lines, row)
	}
	return lines
}
