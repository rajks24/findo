package tui

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
)

func TestTypeNumbersStayConsistentAcrossTabsAndDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	entries := []store.Entry{
		{Name: "first-cmd", Type: "cmd", Command: "echo first"},
		{Name: "first-note", Type: "note", Command: "first note", Pinned: true},
		{Name: "second-cmd", Type: "cmd", Command: "echo second", Pinned: true},
		{Name: "second-note", Type: "note", Command: "second note"},
	}
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Entries = slices.Clone(entries)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	m := &model{path: path, library: store.Library{Entries: entries}, renderer: lipgloss.NewRenderer(io.Discard)}
	m.settings = config.Settings{Sort: "library", PinnedFirst: true, StartTab: "all"}
	m.refresh("")
	if !slices.Equal(m.typeNumbers, []int{1, 1, 2, 2}) || !slices.Equal(m.visible, []int{1, 2, 0, 3}) {
		t.Fatalf("All must keep type numbers while putting pins first, got %v in order %v", m.typeNumbers, m.visible)
	}
	m.category = 1
	m.refresh("")
	if !slices.Equal(m.visible, []int{1, 2}) {
		t.Fatalf("Pinned should show only pinned entries, got %v", m.visible)
	}
	text := strings.Join(m.indexView(55, 8), "\n")
	if !strings.Contains(text, "1  Note") || !strings.Contains(text, "2  Cmd") {
		t.Fatalf("mixed rows must identify their types even in a compact list: %q", text)
	}
	m.category = slices.IndexFunc(categories, func(tab category) bool { return tab.kind == "note" })
	m.refresh("")
	if err := m.mutate(&entries[1], nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.typeNumbers, []int{1, 2, 1}) || !slices.Equal(m.visible, []int{2}) {
		t.Fatalf("after deleting the first note, remaining note must be #1 and command numbers unchanged, got %v / %v", m.typeNumbers, m.visible)
	}
}

func TestEditorArrowKeysMoveWithinContent(t *testing.T) {
	m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard)}
	m.openEditor(nil)
	m.focusEditor(confirmField)
	m.updateEditor(tea.KeyMsg{Type: tea.KeyDown})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("first")})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyEnter})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("second")})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyUp})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyUp})
	if m.form.focus != bodyField || m.form.body.cursorRow() != 0 {
		t.Fatalf("up should keep Content focused on its first line, got field %d, line %d", m.form.focus, m.form.body.cursorRow())
	}
	m.updateEditor(tea.KeyMsg{Type: tea.KeyDown})
	if m.form.focus != bodyField || m.form.body.cursorRow() != 1 || m.form.body.text != "first\nsecond" {
		t.Fatal("down should return to the second line without changing the content")
	}
	m.updateEditor(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.form.focus != confirmField {
		t.Fatal("shift+tab should move focus back to Confirm run")
	}
}

func TestEditorHomeAndEndRevealDraftBoundaries(t *testing.T) {
	content := strings.Repeat("A long line that wraps in the editor window.\r\n", 25) + "last line🙂"
	for _, original := range []*store.Entry{nil, {Name: "notes", Type: "note", Command: content}} {
		m := &model{width: 45, height: 24, renderer: lipgloss.NewRenderer(io.Discard)}
		m.openEditor(original)
		m.focusEditor(bodyField)
		m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("\nUnsaved draft text")})
		if original == nil {
			m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("\n" + content)})
		}
		body := &m.form.body
		wantText, wantHistory := body.text, body.historyNext
		m.updateEditor(tea.KeyMsg{Type: tea.KeyHome})
		m.editorView(m.width - 4)
		if body.cursor != 0 || body.top != 0 {
			t.Fatalf("Home should reveal the start, got cursor %d and top row %d", body.cursor, body.top)
		}
		m.updateEditor(tea.KeyMsg{Type: tea.KeyEnd})
		m.editorView(m.width - 4)
		if body.cursor != len(wantText) || body.top != len(body.rows())-body.height {
			t.Fatalf("End should reveal the end, got cursor %d and top row %d", body.cursor, body.top)
		}
		if body.text != wantText || body.historyNext != wantHistory || m.form.focus != bodyField {
			t.Fatal("jumping should preserve content, undo history, and focus")
		}
	}
}

func TestContentHistoryTreatsPasteAndClearAsSingleEdits(t *testing.T) {
	m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard)}
	original := "first\r\n\tsecond  "
	m.openEditor(&store.Entry{Name: "notes", Type: "note", Command: original})
	press := func(key tea.KeyType) { m.updateEditor(tea.KeyMsg{Type: key}) }
	press(tea.KeyF4)
	if m.form.body.text != original {
		t.Fatal("clear should only work in Content")
	}
	m.focusEditor(bodyField)
	press(tea.KeyLeft)
	cursor := m.form.body.cursor
	paste := "\r\n\tthird\x1a\x19"
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(paste)})
	want := original[:cursor] + paste + original[cursor:]
	if m.form.body.text != want {
		t.Fatal("pasted shortcut bytes should be inserted as text")
	}
	press(tea.KeyCtrlZ)
	if m.form.body.text != original || m.form.body.cursor != cursor {
		t.Fatal("one undo should restore the content and cursor before the paste")
	}
	press(tea.KeyCtrlY)
	press(tea.KeyF4)
	if m.form.body.text != "" {
		t.Fatal("clear should empty the draft")
	}
	press(tea.KeyCtrlZ)
	if m.form.body.text != want {
		t.Fatal("one undo should restore the cleared content byte-for-byte")
	}
	press(tea.KeyCtrlY)
	if m.form.body.text != "" {
		t.Fatal("redo should clear the draft again")
	}
	press(tea.KeyCtrlZ)
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	press(tea.KeyCtrlY)
	if actual := m.form.body.text; actual != original[:cursor]+paste+"z"+original[cursor:] {
		t.Fatalf("new typing should discard the old redo history, got %q", actual)
	}
}

func TestRemovalRejectsEntryChangedAfterSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	original := store.Entry{Name: "checklist", Type: "note", Command: "First draft"}
	changed := original
	changed.Command = "Edited elsewhere"
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Entries = []store.Entry{changed}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	m := &model{path: path, pending: original, mode: removeMode}
	m.updateDialog("y")
	if !m.failed || !strings.Contains(m.status, "changed in another session") {
		t.Fatalf("expected a stale selection error, got %q", m.status)
	}
	library, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Entries) != 1 || !library.Entries[0].Equal(changed) {
		t.Fatalf("expected the newer entry to remain, got %#v", library.Entries)
	}
}

func TestSnippetActionReusesValuesAndRequiresRunConfirmation(t *testing.T) {
	entry := store.Entry{Name: "health", Type: "snippet", Command: "echo <host> <port=3000> <host>"}
	m := &model{parameterInput: textinput.New()}
	m.beginAction(entry, runAction)
	if m.mode != parameterMode || len(m.parameters) != 2 {
		t.Fatalf("expected two parameters, got %#v", m.parameters)
	}
	m.parameterInput.SetValue("local")
	m.updateParameters(tea.KeyMsg{Type: tea.KeyEnter})
	m.updateParameters(tea.KeyMsg{Type: tea.KeyEnter})
	if m.mode != runMode || m.result.Run || m.pendingText != "echo local 3000 local" {
		t.Fatal("expected a confirmation before returning a command for execution")
	}
	m.updateDialog("n")
	if m.mode != browseMode || m.result.Run {
		t.Fatal("declining confirmation should return to browsing without running")
	}
}

func TestShellAliasBrowserSendsSelectedAliasToPrompt(t *testing.T) {
	m := &model{shellAliases: []store.Entry{
		{Name: "another", Command: "echo elsewhere"},
		{Name: "sample-first", Command: "echo first"},
		{Name: "sample-second", Command: "echo second"},
		{Name: "unusual;name", Command: "echo fallback"},
	}}
	m.openShellAliases()
	m.shellAliasQuery.SetValue("missing")
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	if command := m.updateShellAliases(enter); command != nil || m.result != (Result{}) {
		t.Fatalf("no matches should leave the browser open, got %+v", m.result)
	}
	m.shellAliasQuery.SetValue("sample")
	m.updateShellAliases(tea.KeyMsg{Type: tea.KeyDown})
	if command := m.updateShellAliases(enter); command == nil || m.result != (Result{Text: "sample-second"}) {
		t.Fatalf("expected the selected alias name for the shell prompt, got %+v", m.result)
	}

	m.openShellAliases()
	m.shellAliasQuery.SetValue("unusual")
	if command := m.updateShellAliases(enter); command == nil || m.result != (Result{Text: "echo fallback"}) {
		t.Fatalf("expected the expansion for a name containing shell syntax, got %+v", m.result)
	}
}

func TestWorkbenchReviewsBeforeSendingToPrompt(t *testing.T) {
	for _, test := range []struct {
		kind    string
		confirm bool
	}{
		{"cmd", false},
		{"cmd", true},
		{"partial", false},
		{"alias", true},
		{"snippet", false},
		{"snippet", true},
	} {
		t.Run(fmt.Sprintf("%s/confirm=%t", test.kind, test.confirm), func(t *testing.T) {
			kind := test.kind
			entry := store.Entry{Name: "example", Type: kind, Command: "echo sample\r", Confirm: test.confirm}
			if kind == "snippet" {
				entry.Command = "echo <value=sample>\r"
			}
			m := &model{
				settings: config.Defaults(), parameterInput: textinput.New(),
				library: store.Library{Entries: []store.Entry{entry}}, visible: []int{0},
			}
			key := func(event tea.KeyMsg) tea.Cmd {
				_, command := m.Update(event)
				return command
			}
			open := func() {
				key(tea.KeyMsg{Type: tea.KeyEnter})
				if kind == "snippet" {
					if m.mode != parameterMode {
						t.Fatal("snippet should collect values before review")
					}
					key(tea.KeyMsg{Type: tea.KeyEnter})
				}
			}
			open()
			if m.mode != insertMode || m.pendingText != "echo sample\n" || m.result != (Result{}) {
				t.Fatalf("expected a review with normalized content, mode %v, content %q, result %+v", m.mode, m.pendingText, m.result)
			}
			key(tea.KeyMsg{Type: tea.KeyEsc})
			if m.mode != browseMode || m.result != (Result{}) {
				t.Fatal("cancel should return to the library")
			}
			open()
			accept := tea.KeyMsg{Type: tea.KeyEnter}
			if test.confirm {
				if cmd := key(accept); cmd != nil || m.mode != insertMode || m.result != (Result{}) {
					t.Fatal("Confirm run should prevent Enter from sending the entry")
				}
				accept = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
			}
			if cmd := key(accept); cmd == nil {
				t.Fatal("confirmation should close the Workbench")
			}
			if m.result != (Result{Text: "echo sample\n", Snippet: kind == "snippet"}) {
				t.Fatalf("confirmation should send text to the prompt: %+v", m.result)
			}
		})
	}
}

func TestWorkbenchPromptReviewCanBeDisabled(t *testing.T) {
	m := &model{settings: config.Defaults()}
	m.settings.ConfirmPrompt = false
	entry := store.Entry{Name: "example", Type: "cmd", Command: "echo sample", Confirm: true}
	if cmd := m.beginAction(entry, insertAction); cmd == nil || m.result != (Result{Text: entry.Command}) {
		t.Fatalf("expected direct insertion with review off: %+v", m.result)
	}
	m.result = Result{}
	if cmd := m.beginAction(entry, runAction); cmd != nil || m.mode != runMode || m.result != (Result{}) {
		t.Fatal("run should still ask for confirmation")
	}
}
