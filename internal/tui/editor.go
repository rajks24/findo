package tui

import (
	"io"
	"slices"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/rajks24/findo/internal/store"
)

const (
	kindField = iota
	nameField
	descriptionField
	tagsField
	confirmField
	bodyField
	fieldCount
)

const editorLabelWidth = 15

type editor struct {
	original   *store.Entry
	override   string
	fields     [3]textinput.Model
	initial    [3]string
	body       contentEditor
	kind       int
	focus      int
	confirm    bool
	preview    bool
	previewTop int
}

func (form *editor) entryType() string {
	return store.EntryTypes()[form.kind]
}

func (form *editor) headerRows() int {
	if store.RunnableType(form.entryType()) {
		return 11
	}
	return 10
}

func (m *model) openEditor(original *store.Entry) tea.Cmd {
	return m.openEntryEditor(original, original)
}

func (m *model) openEntryEditor(original, initial *store.Entry) tea.Cmd {
	m.form = editor{original: original, body: newContentEditor("")}
	// Bubbles reverses the character under a visible cursor. Suppress that
	// formatting so a steady bar can be drawn before the original character.
	cursorRenderer := lipgloss.NewRenderer(io.Discard)
	cursorRenderer.SetColorProfile(termenv.Ascii)
	bar := m.bold(amber, "|")
	cursorStyle := cursorRenderer.NewStyle().Transform(func(char string) string {
		return bar + char
	})
	for i := range m.form.fields {
		m.form.fields[i] = textinput.New()
		m.form.fields[i].Cursor.SetMode(cursor.CursorStatic)
		m.form.fields[i].Cursor.Style = cursorStyle
		m.form.fields[i].Prompt = ""
	}
	kind := categories[m.category].kind
	if initial != nil {
		kind = initial.Type
		m.form.fields[0].SetValue(initial.Name)
		m.form.fields[1].SetValue(initial.Desc)
		m.form.fields[2].SetValue(strings.Join(initial.Tags, ", "))
		m.form.body = newContentEditor(initial.Command)
		m.form.confirm = initial.Confirm
		for i, input := range m.form.fields {
			m.form.initial[i] = input.Value()
		}
	}
	m.form.kind = max(0, slices.Index(store.EntryTypes(), kind))
	m.mode = editMode
	m.setStatus("", false)
	m.sizeEditor()
	return m.focusEditor(nameField)
}

func (m *model) sizeEditor() {
	if m.mode != editMode {
		return
	}
	width := m.width - 4
	for i := range m.form.fields {
		// Leave one cell for the insertion bar even when the input is full.
		m.form.fields[i].Width = editorValueWidth(width) - 1
	}
	m.form.body.resize(max(8, min(width, 100)-9), max(2, m.height-m.form.headerRows()-5))
}

func editorValueWidth(width int) int {
	return max(2, min(52, width-editorLabelWidth-4))
}

func (m *model) focusEditor(field int) tea.Cmd {
	m.form.focus = field
	for i := range m.form.fields {
		m.form.fields[i].Blur()
	}
	switch field {
	case nameField, descriptionField, tagsField:
		return m.form.fields[field-nameField].Focus()
	}
	return nil
}

func (m *model) moveEditorFocus(direction int) tea.Cmd {
	field := (m.form.focus + direction + fieldCount) % fieldCount
	if field == confirmField && !store.RunnableType(m.form.entryType()) {
		field += direction
	}
	return m.focusEditor(field)
}

func (m *model) updateEditor(message tea.Msg) tea.Cmd {
	if key, ok := message.(tea.KeyMsg); ok {
		if m.form.preview {
			m.updateDraftPreview(key.String())
			return nil
		}
		if m.form.focus == bodyField && key.Paste {
			m.pasteContent(string(key.Runes))
			return nil
		}
		switch key.String() {
		case "f2":
			m.form.preview, m.form.previewTop = true, 0
			return nil
		case "f3":
			if m.form.focus == tagsField {
				return m.openTags(true)
			}
		case "esc":
			if m.form.override != "" {
				m.mode = shellAliasesMode
				return m.shellAliasQuery.Focus()
			}
			m.mode = browseMode
			m.setStatus("Edit canceled", false)
			return nil
		case "ctrl+s":
			return m.saveEditor()
		case "ctrl+v":
			if m.form.focus == bodyField {
				text, err := clipboard.ReadAll()
				if err != nil {
					m.setStatus("Could not read clipboard. Use your terminal’s paste shortcut", true)
				} else {
					m.pasteContent(text)
				}
				return nil
			}
		case "up":
			if m.form.focus != bodyField {
				if m.form.focus > kindField {
					return m.moveEditorFocus(-1)
				}
				return nil
			}
		case "down", "enter":
			if m.form.focus != bodyField {
				return m.moveEditorFocus(1)
			}
		case "tab":
			return m.moveEditorFocus(1)
		case "shift+tab":
			return m.moveEditorFocus(-1)
		}
		if m.form.focus == kindField {
			switch key.String() {
			case "left":
				m.form.kind = (m.form.kind + len(store.EntryTypes()) - 1) % len(store.EntryTypes())
				m.sizeEditor()
			case "right", " ":
				m.form.kind = (m.form.kind + 1) % len(store.EntryTypes())
				m.sizeEditor()
			}
		}
		if m.form.focus == confirmField && key.String() == " " {
			m.form.confirm = !m.form.confirm
		}
	}
	var command tea.Cmd
	switch m.form.focus {
	case nameField, descriptionField, tagsField:
		input := &m.form.fields[m.form.focus-nameField]
		*input, command = input.Update(message)
	case bodyField:
		if key, ok := message.(tea.KeyMsg); ok {
			m.form.body.update(key)
		}
	}
	return command
}

func (m *model) updateDraftPreview(key string) {
	step := max(1, m.height-10)
	switch key {
	case "f2", "esc":
		m.form.preview = false
	case "down", "j":
		m.form.previewTop++
	case "up", "k":
		m.form.previewTop--
	case "pgdown":
		m.form.previewTop += step
	case "pgup":
		m.form.previewTop -= step
	}
	width := max(10, m.width-4)
	steps := len(m.previewLines(m.draft(), width)) - max(1, m.height-8)
	m.form.previewTop = max(0, min(m.form.previewTop, steps))
}

func (m *model) pasteContent(text string) {
	if !supportedPaste(text) {
		m.setStatus("Content must be UTF-8 text without NUL bytes", true)
		return
	}
	body := &m.form.body
	body.replace(body.cursor, body.cursor, text)
	m.setStatus("", false)
}

func (m *model) draft() store.Entry {
	entry := store.Entry{
		Name: strings.TrimSpace(m.form.fields[0].Value()),
		Type: m.form.entryType(),
		Desc: m.form.fields[1].Value(), Command: m.form.body.text, Confirm: m.form.confirm,
	}
	for _, tag := range strings.Split(m.form.fields[2].Value(), ",") {
		if tag = strings.TrimSpace(tag); tag != "" && !slices.Contains(entry.Tags, tag) {
			entry.Tags = append(entry.Tags, tag)
		}
	}
	return entry
}

func (m *model) saveEditor() tea.Cmd {
	entry := m.draft()
	if entry.Name == "" {
		m.setStatus("Enter a name before saving", true)
		return m.focusEditor(nameField)
	}
	if original := m.form.original; original != nil {
		entry.Pinned = original.Pinned
		if m.form.fields[0].Value() == m.form.initial[0] {
			entry.Name = original.Name
		}
		if m.form.fields[1].Value() == m.form.initial[1] {
			entry.Desc = original.Desc
		}
		if m.form.fields[2].Value() == m.form.initial[2] {
			entry.Tags = original.Tags
		}
	}
	if m.form.override != "" && entry.Type == "alias" {
		if m.form.fields[0].Value() == m.form.initial[0] {
			entry.Name = m.form.override
		}
		entry.AliasOrigin = store.AliasImportedFromZsh
		if entry.Name == m.form.override {
			entry.AliasOrigin = store.AliasOverrideFromZsh
		}
	}
	if err := m.mutate(m.form.original, &entry); err != nil {
		m.setStatus(err.Error(), true)
		return nil
	}
	m.mode = browseMode
	m.details = false
	status := "Saved " + entry.Name
	if shown, ok := m.current(); !ok || shown.Name != entry.Name {
		if m.activeTag == "" {
			m.category = 0
			m.search.Reset()
			m.refresh(entry.Name)
		} else {
			status += " · outside current filters"
		}
	}
	m.setStatus(status, false)
	return nil
}
