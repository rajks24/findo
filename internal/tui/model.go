package tui

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/shell"
	"github.com/rajks24/findo/internal/snippet"
	"github.com/rajks24/findo/internal/store"
	"github.com/sahilm/fuzzy"
)

type Result struct {
	Text    string
	Run     bool
	Snippet bool
}

func Run(ctx context.Context, path, query string, in io.Reader, out io.Writer, copyText func(string) error, shellAliases []store.Entry) (Result, error) {
	configPath, err := config.Path()
	if err != nil {
		return Result{}, err
	}
	settings, err := config.Load(configPath)
	if err != nil {
		return Result{}, err
	}
	library, err := store.Load(path)
	if err != nil {
		return Result{}, err
	}
	m := &model{
		path: path, library: library, copyText: copyText,
		width: 80, height: 24, renderer: lipgloss.NewRenderer(out),
		search: textinput.New(), parameterInput: textinput.New(),
		configPath: configPath, settings: settings, category: tabIndex(settings.StartTab), shellAliases: shellAliases,
	}
	m.search.Placeholder = "Search library"
	m.search.Prompt = ""
	m.search.SetValue(query)
	m.refresh("")
	program := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out), tea.WithAltScreen())
	_, err = program.Run()
	return m.result, err
}

type mode int

const (
	browseMode mode = iota
	searchMode
	editMode
	helpMode
	readerMode
	removeMode
	runMode
	insertMode
	parameterMode
	tagMode
	settingsMode
	locationsMode
	shellAliasesMode
)

type action int

const (
	insertAction action = iota
	copyAction
	runAction
)

type category struct{ label, kind, description string }

func (tab category) includes(entry store.Entry) bool {
	switch tab.kind {
	case "":
		return true
	case "*":
		return entry.Pinned
	default:
		return entry.Type == tab.kind
	}
}

var categories = []category{
	{"All", "", "Every entry type in one view."},
	{"Pinned", "*", "Favorites from any type. Press p to pin or unpin."},
	{"Commands", "cmd", "Complete shell commands or scripts you can run."},
	{"Partials", "partial", "Unfinished commands to complete at your prompt."},
	{"Snippets", "snippet", "Reusable text or code. Use <name> for a value."},
	{"Notes", "note", "Markdown notes, checklists, and references."},
	{"Aliases", "alias", "Saved zsh shortcuts. Press a to browse aliases defined in this shell."},
}

func tabIndex(label string) int {
	return max(0, slices.IndexFunc(categories, func(tab category) bool {
		return strings.EqualFold(tab.label, label)
	}))
}

type model struct {
	path            string
	library         store.Library
	copyText        func(string) error
	renderer        *lipgloss.Renderer
	width, height   int
	mode            mode
	category        int
	visible         []int
	typeNumbers     []int
	cursor          int
	details         bool
	previewOffset   int
	search          textinput.Model
	oldQuery        string
	activeTag       string
	tabTotal        int
	tags            tagPicker
	configPath      string
	settings        config.Settings
	settingsDraft   config.Settings
	settingsField   int
	locations       locationForm
	shellAliases    []store.Entry
	shellAliasQuery textinput.Model
	shellAliasIndex int
	backupDirInput  textinput.Model
	form            editor
	syntax          syntaxCache
	preview         previewCache
	pending         store.Entry
	pendingText     string
	parameters      []snippet.Parameter
	parameterIndex  int
	parameterInput  textinput.Model
	parameterValues map[string]string
	action          action
	status          string
	failed          bool
	result          Result
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := message.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
		m.search.Width = max(12, min(64, m.width-12))
		m.parameterInput.Width = max(12, min(m.width-12, 72))
		m.tags.input.Width = max(12, min(64, m.width-12))
		m.shellAliasQuery.Width = max(12, min(64, m.width-12))
		m.backupDirInput.Width = max(8, min(56, m.width-4)-17)
		m.locations.resize(m.width - 4)
		m.sizeEditor()
		return m, nil
	}
	if key, ok := message.(tea.KeyMsg); ok && key.String() == "ctrl+c" {
		return m, tea.Quit
	}
	var command tea.Cmd
	switch m.mode {
	case searchMode:
		command = m.updateSearch(message)
	case tagMode:
		command = m.updateTags(message)
	case shellAliasesMode:
		command = m.updateShellAliases(message)
	case settingsMode:
		command = m.updateSettings(message)
	case locationsMode:
		command = m.updateLocations(message)
	case editMode:
		command = m.updateEditor(message)
	case parameterMode:
		command = m.updateParameters(message)
	case readerMode:
		if key, ok := message.(tea.KeyMsg); ok {
			m.updateReader(key.String())
		}
	case helpMode, removeMode, runMode, insertMode:
		if key, ok := message.(tea.KeyMsg); ok {
			command = m.updateDialog(key.String())
		}
	default:
		if key, ok := message.(tea.KeyMsg); ok {
			command = m.updateBrowse(key.String())
		}
	}
	return m, command
}

func (m *model) current() (store.Entry, bool) {
	if len(m.visible) == 0 {
		return store.Entry{}, false
	}
	return m.library.Entries[m.visible[m.cursor]], true
}

func (m *model) refresh(keep string) {
	m.visible = m.visible[:0]
	m.typeNumbers = m.typeNumbers[:0]
	counts := make(map[string]int, len(categories))
	tab := categories[m.category]
	m.tabTotal = 0
	var indexes []int
	query := strings.TrimSpace(m.search.Value())
	for i, entry := range m.library.Entries {
		counts[entry.Type]++
		m.typeNumbers = append(m.typeNumbers, counts[entry.Type])
		if !tab.includes(entry) {
			continue
		}
		m.tabTotal++
		if m.activeTag != "" && !slices.ContainsFunc(entry.Tags, func(tag string) bool { return tagKey(tag) == m.activeTag }) {
			continue
		}
		indexes = append(indexes, i)
	}
	config.Order(indexes, m.library.Entries, m.settings.Sort, tab.kind == "" && m.settings.PinnedFirst)
	if query != "" {
		labels := make([]string, 0, len(indexes))
		for _, index := range indexes {
			entry := m.library.Entries[index]
			labels = append(labels, fmt.Sprintf("%d %s %s %s #%s %s", m.typeNumbers[index], entry.Name, entry.Type, entry.Desc, strings.Join(entry.Tags, " #"), entry.Command))
		}
		for _, match := range fuzzy.Find(query, labels) {
			m.visible = append(m.visible, indexes[match.Index])
		}
	} else {
		m.visible = append(m.visible, indexes...)
	}
	m.cursor = min(m.cursor, max(0, len(m.visible)-1))
	for position, index := range m.visible {
		if m.library.Entries[index].Name == keep {
			m.cursor = position
			break
		}
	}
	m.previewOffset = 0
}

func (m *model) updateBrowse(key string) tea.Cmd {
	entry, found := m.current()
	switch key {
	case "q":
		return tea.Quit
	case "?":
		m.mode = helpMode
	case "/", "ctrl+f":
		m.mode, m.oldQuery = searchMode, m.search.Value()
		return m.search.Focus()
	case "t":
		return m.openTags(false)
	case "a":
		return m.openShellAliases()
	case "s":
		m.openSettings()
	case "esc":
		if m.details {
			m.details = false
		} else if m.search.Value() != "" {
			m.search.Reset()
			m.refresh("")
		} else if m.activeTag != "" {
			m.selectTag("")
		}
	case "right", "left", "tab", "shift+tab":
		direction := 1
		if key == "left" || key == "shift+tab" {
			direction = -1
		}
		m.category = (m.category + direction + len(categories)) % len(categories)
		m.cursor, m.details = 0, false
		m.refresh("")
	case "v", "l":
		m.details = found && (key != "v" || !m.details)
	case "f":
		if found {
			m.mode = readerMode
		}
	case "h":
		m.details = false
	case "up", "k", "down", "j", "home", "end":
		m.navigate(key)
	case "pgup", "pgdown":
		if found && m.width-4 < 78 && !m.details {
			m.details = true
		} else {
			m.scrollPreview(key)
		}
	case "n":
		return m.openEditor(nil)
	case "e":
		if found {
			return m.openEditor(&entry)
		}
	case "p":
		if found {
			changed := entry
			changed.Pinned = !entry.Pinned
			if err := m.mutate(&entry, &changed); err != nil {
				m.setStatus(err.Error(), true)
			} else if changed.Pinned {
				m.setStatus("Pinned "+entry.Name, false)
			} else {
				m.setStatus("Unpinned "+entry.Name, false)
			}
		}
	case "d", "delete":
		if found {
			m.pending, m.mode, m.previewOffset = entry, removeMode, 0
		}
	case "y":
		if found {
			return m.beginAction(entry, copyAction)
		}
	case "enter":
		if found && entry.Type == "note" {
			m.details = !m.details
		} else if found {
			return m.beginAction(entry, insertAction)
		}
	case "r":
		if found {
			return m.beginAction(entry, runAction)
		}
	case "R":
		m.reload(entry.Name)
	}
	return nil
}

func (m *model) updateReader(key string) {
	switch key {
	case "esc", "f", "q":
		m.mode = browseMode
	case "up", "down", "j", "k", "pgup", "pgdown", "home", "end":
		m.scrollPreview(key)
	}
}

func (m *model) navigate(key string) {
	if m.details {
		m.scrollPreview(key)
		return
	}
	switch key {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(max(0, len(m.visible)-1), m.cursor+1)
	case "home":
		m.cursor = 0
	case "end":
		m.cursor = max(0, len(m.visible)-1)
	}
	m.previewOffset = 0
}

func (m *model) updateSearch(message tea.Msg) tea.Cmd {
	if key, ok := message.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			m.search.SetValue(m.oldQuery)
			m.cursor = 0
			m.refresh("")
			fallthrough
		case "enter":
			m.search.Blur()
			m.mode = browseMode
			return nil
		case "up", "down":
			m.navigate(key.String())
			return nil
		}
	}
	previous := m.search.Value()
	var command tea.Cmd
	m.search, command = m.search.Update(message)
	if m.search.Value() != previous {
		m.cursor, m.details = 0, false
		m.refresh("")
	}
	return command
}

func (m *model) mutate(before, after *store.Entry) error {
	var latest store.Library
	err := store.Update(m.path, func(library *store.Library) (bool, error) {
		changed := true
		if before == nil {
			library.Add(*after)
		} else {
			index := library.Index(before.Name)
			if index < 0 || !library.Entries[index].Equal(*before) {
				return false, fmt.Errorf("%q changed in another session. Press R to reload", before.Name)
			}
			if after == nil {
				library.Entries = slices.Delete(library.Entries, index, index+1)
			} else {
				changed = library.Replace(index, *after)
			}
		}
		latest = *library
		return changed, nil
	})
	if err != nil {
		return err
	}
	m.library = latest
	name := ""
	if after != nil {
		name = after.Name
	}
	m.refresh(name)
	return nil
}

func (m *model) setStatus(message string, failed bool) {
	m.status, m.failed = message, failed
}

func (m *model) beginAction(entry store.Entry, chosen action) tea.Cmd {
	if chosen == runAction && !store.RunnableType(entry.Type) {
		if entry.Type == "note" {
			m.setStatus("Notes can be read or copied", true)
		} else {
			m.setStatus("Press Enter to finish this partial at your prompt", true)
		}
		return nil
	}
	m.pending, m.action = entry, chosen
	if entry.Type == "snippet" {
		m.parameters = snippet.Parameters(entry.Command)
		if len(m.parameters) > 0 {
			m.parameterIndex = 0
			m.parameterValues = make(map[string]string, len(m.parameters))
			m.mode = parameterMode
			return m.focusParameter()
		}
	}
	return m.finishAction(entry.Command)
}

func (m *model) focusParameter() tea.Cmd {
	m.parameterInput.Reset()
	m.parameterInput.Placeholder = m.parameters[m.parameterIndex].Default
	m.setStatus("", false)
	return m.parameterInput.Focus()
}

func (m *model) updateParameters(message tea.Msg) tea.Cmd {
	if key, ok := message.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			m.parameterInput.Blur()
			m.setStatus("", false)
			m.mode = browseMode
			return nil
		case "enter":
			parameter := m.parameters[m.parameterIndex]
			value := m.parameterInput.Value()
			if value == "" && !parameter.HasDefault {
				m.setStatus("Enter a value for "+parameter.Name, true)
				return nil
			}
			if value == "" {
				value = parameter.Default
			}
			m.parameterValues[parameter.Name] = value
			m.parameterIndex++
			if m.parameterIndex < len(m.parameters) {
				return m.focusParameter()
			}
			m.parameterInput.Blur()
			return m.finishAction(snippet.Render(m.pending.Command, m.parameterValues))
		}
	}
	var command tea.Cmd
	m.parameterInput, command = m.parameterInput.Update(message)
	return command
}

func (m *model) finishAction(text string) tea.Cmd {
	m.mode = browseMode
	switch m.action {
	case runAction:
		m.pendingText, m.mode, m.previewOffset = shell.NormalizeLineEndings(text), runMode, 0
	case copyAction:
		if err := m.copyText(text); err != nil {
			m.setStatus(err.Error(), true)
		} else {
			m.setStatus("Copied "+m.pending.Name, false)
		}
	case insertAction:
		text = shell.NormalizeLineEndings(text)
		if m.settings.ConfirmPrompt {
			m.pendingText, m.mode, m.previewOffset = text, insertMode, 0
			m.setStatus("", false)
			return nil
		}
		return m.sendToPrompt(text)
	}
	return nil
}

func (m *model) sendToPrompt(text string) tea.Cmd {
	m.result = Result{Text: text, Snippet: m.pending.Type == "snippet"}
	return tea.Quit
}

func (m *model) updateDialog(key string) tea.Cmd {
	if m.mode == helpMode {
		if key == "esc" || key == "?" || key == "q" || key == "enter" {
			m.mode = browseMode
		}
		return nil
	}
	switch key {
	case "up", "down", "j", "k", "home", "end", "pgup", "pgdown":
		m.scrollPreview(key)
	case "esc", "n", "enter":
		if key == "enter" && m.mode == insertMode {
			if m.pending.Confirm {
				return nil
			}
			return m.sendToPrompt(m.pendingText)
		}
		m.mode = browseMode
		m.setStatus("Canceled", false)
	case "y":
		if m.mode == insertMode {
			return m.sendToPrompt(m.pendingText)
		}
		if m.mode == runMode {
			m.result = Result{Text: m.pendingText, Run: true}
			return tea.Quit
		}
		m.mode = browseMode
		if err := m.mutate(&m.pending, nil); err != nil {
			m.setStatus(err.Error(), true)
		} else {
			m.setStatus("Removed "+m.pending.Name, false)
		}
	}
	return nil
}
