package tui

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rajks24/findo/internal/store"
)

func TestTagFilterCombinesWithTabsAndSearch(t *testing.T) {
	m := &model{width: 100, height: 24, renderer: lipgloss.NewRenderer(io.Discard), search: textinput.New()}
	m.library.Entries = []store.Entry{
		{Name: "deploy", Type: "cmd", Tags: []string{"k8s", "K8S"}, Pinned: true},
		{Name: "other", Type: "cmd", Tags: []string{"k8s-extra", "prod"}},
		{Name: "rollback", Type: "note", Tags: []string{"K8s"}},
		{Name: "setup", Type: "note", Tags: []string{"k8s", "prod"}},
	}
	m.refresh("")
	key := func(kind tea.KeyType) { m.Update(tea.KeyMsg{Type: kind}) }
	typeText := func(value string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}) }

	typeText("t")
	if m.mode != tagMode || len(m.tags.matches) != 4 || m.tags.matches[1].count != 3 {
		t.Fatalf("All should count each entry once per tag: %+v", m.tags.matches)
	}
	typeText("#K8")
	key(tea.KeyEnter)
	if m.activeTag != "k8s" || !slices.Equal(m.visible, []int{3, 2, 0}) {
		t.Fatalf("tag should match exactly and ignore case: %q %v", m.activeTag, m.visible)
	}
	key(tea.KeyRight)
	if !slices.Equal(m.visible, []int{0}) {
		t.Fatalf("Pinned should intersect with the active tag: %v", m.visible)
	}
	typeText("t")
	if len(m.tags.matches) != 2 || m.tags.matches[1].count != 1 {
		t.Fatalf("picker should count tags within Pinned: %+v", m.tags.matches)
	}
	key(tea.KeyEsc)
	for range 4 {
		key(tea.KeyRight)
	}
	typeText("/")
	typeText("rollback")
	key(tea.KeyEnter)
	if !slices.Equal(m.visible, []int{2}) || !strings.Contains(m.View(), "1 of 2 entries") {
		t.Fatalf("Notes should combine search and tag, with a count for the tab: %v", m.visible)
	}
	key(tea.KeyRight)
	if len(m.visible) != 0 || m.activeTag != "k8s" {
		t.Fatal("an empty tab should retain the tag")
	}
	key(tea.KeyLeft)
	typeText("t")
	key(tea.KeyUp)
	key(tea.KeyEnter)
	if m.activeTag != "" || m.search.Value() != "rollback" || !slices.Equal(m.visible, []int{2}) {
		t.Fatal("All tags should clear the tag while retaining the search")
	}
}

func TestEditorCanReuseTagFromAnotherType(t *testing.T) {
	original := store.Entry{Name: "notes", Type: "note", Tags: []string{"ops"}, Command: "Draft"}
	for _, entry := range []*store.Entry{nil, &original} {
		m := &model{width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard), category: 5}
		m.library.Entries = []store.Entry{
			original,
			{Name: "deploy", Type: "cmd", Tags: []string{"K8s"}},
		}
		m.openEditor(entry)
		m.focusEditor(tagsField)
		m.form.fields[tagsField-nameField].SetValue("ops,")
		m.Update(tea.KeyMsg{Type: tea.KeyF3})
		if m.mode != tagMode || len(m.tags.matches) != 1 || m.tags.matches[0].name != "K8s" {
			t.Fatalf("picker should suggest unused tags from every type: %+v", m.tags.matches)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.mode != editMode || m.form.focus != tagsField || !slices.Equal(m.draft().Tags, []string{"ops", "K8s"}) {
			t.Fatalf("picker should return to Tags and append the selection: %+v", m.draft())
		}
		if entry != nil && m.draft().Command != entry.Command {
			t.Fatal("the existing draft content should be retained")
		}
	}
}
