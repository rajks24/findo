package tui

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/rajks24/findo/internal/store"
)

func TestPastedContentRoundTripsThroughEditor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	m := &model{path: path, width: 80, height: 24, renderer: lipgloss.NewRenderer(io.Discard)}
	m.openEditor(nil)
	m.form.fields[0].SetValue("script")
	m.focusEditor(bodyField)
	text := "#!/bin/sh\r\n\r\n\tprintf 'hello'  \r\n\t\tprintf '世界'\r\n"
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})
	m.updateEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("bad\x00paste"), Paste: true})
	if !m.failed || m.form.body.text != text {
		t.Fatal("the editor must reject a NUL paste without altering the previous text")
	}
	m.saveEditor()
	library, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Entries) != 1 || library.Entries[0].Command != text {
		t.Fatalf("stored text differs from the pasted source: %#v", library.Entries)
	}
	m.openEditor(&library.Entries[0])
	if m.form.body.text != text {
		t.Fatal("opening the entry changed its formatting")
	}
}

func TestSourceAndMarkdownRendering(t *testing.T) {
	m := &model{renderer: lipgloss.NewRenderer(io.Discard)}
	spans := m.syntaxSpans("package main\n\tconst label = \"hello\"\n", "go")
	var keyword, literal bool
	for _, span := range spans {
		keyword = keyword || span.style.InCategory(chroma.Keyword)
		literal = literal || span.style.InSubCategory(chroma.LiteralString)
	}
	if !keyword || !literal {
		t.Fatalf("expected Go keyword and string styles, got %#v", spans)
	}
	markdown := strings.Join(m.markdownLines("# Heading\n\n**Important** text", 70), "\n")
	if !strings.Contains(markdown, "Heading") || !strings.Contains(markdown, "Important text") || strings.Contains(markdown, "**Important**") {
		t.Fatalf("Markdown emphasis was not rendered: %q", markdown)
	}
	if got := visibleMarkdown("\x1b[2J\x1b[31mtext\x1b[0m", true); strings.Contains(got, "\x1b[2J") || !strings.Contains(got, "\x1b[31m") {
		t.Fatalf("expected styling but no screen controls, got %q", got)
	}
}

func TestDetailAndRemovalPreviewPreservePastedFormatting(t *testing.T) {
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.TrueColor)
	renderer.SetHasDarkBackground(true)
	for _, entry := range []store.Entry{
		{Name: "Checklist", Type: "note", Command: "**Cloud and Platform**\rAzure and GCP\r\r**Build**\rGitHub Actions"},
		{Name: "Script", Type: "snippet", Tags: []string{"lang:go"}, Command: "package main\r\n\r\nfunc main() {\r\n\tprintln(\"hello\")\r\n}"},
	} {
		t.Run(entry.Name, func(t *testing.T) {
			m := &model{renderer: renderer, library: store.Library{Entries: []store.Entry{entry}}, pending: entry, mode: removeMode}
			m.refresh("")
			for _, view := range [][]string{m.detailView(85, 26), m.dialogView(85, 26)} {
				output := strings.Join(view, "\n")
				if strings.ContainsAny(output, "\r␍") {
					t.Fatalf("preview displayed the source's carriage returns: %q", output)
				}
				if entry.Type == "note" {
					lines := strings.Split(ansi.Strip(output), "\n")
					for i, line := range lines {
						lines[i] = strings.Trim(line, " │")
					}
					plain := strings.Join(lines, "\n")
					if !strings.Contains(plain, "Cloud and Platform\nAzure and GCP\n\nBuild\nGitHub Actions") {
						t.Errorf("note lost its paragraph layout: %q", plain)
					}
				} else if !strings.Contains(output, m.tone(lilac, "func")) || !strings.Contains(output, m.tone(mint, `"hello"`)) {
					t.Errorf("code lost syntax colors after CRLF line breaks: %q", output)
				}
			}
		})
	}
}

func TestEntryViewsShowConfirmRunForRunnableTypes(t *testing.T) {
	for _, kind := range store.EntryTypes() {
		for _, confirm := range []bool{false, true} {
			entry := store.Entry{Name: "Example", Type: kind, Command: "example content", Confirm: confirm}
			m := &model{
				renderer: lipgloss.NewRenderer(io.Discard),
				library:  store.Library{Entries: []store.Entry{entry}},
			}
			m.refresh("")
			for _, lines := range [][]string{m.detailView(85, 24), m.detailView(32, 6), m.readerView(85, 24)} {
				output := ansi.Strip(strings.Join(lines, "\n"))
				if !store.RunnableType(kind) {
					if strings.Contains(output, "Confirm run") {
						t.Errorf("%s should omit the setting: %q", kind, output)
					}
					continue
				}
				want := "Confirm run  Off"
				if confirm {
					want = "Confirm run  On"
				}
				if !strings.Contains(output, want) {
					t.Errorf("%s should show %q: %q", kind, want, output)
				}
			}
		}
	}
}

func TestDetailMetadataGroupsConfirmationWithTimestamps(t *testing.T) {
	m := &model{renderer: lipgloss.NewRenderer(io.Discard)}
	entry := store.Entry{
		Type: "cmd", Confirm: true,
		CreatedAt:  time.Date(2026, time.January, 12, 14, 0, 0, 0, time.UTC),
		ModifiedAt: time.Date(2026, time.January, 13, 14, 0, 0, 0, time.UTC),
	}
	added := "Added  " + entryTime(entry.CreatedAt)
	modified := "Modified  " + entryTime(entry.ModifiedAt)
	status := "Confirm run  On"
	divider := "  │  "
	for _, test := range []struct {
		width, rows int
		want        string
	}{
		{120, 3, added + divider + modified + divider + status},
		{45, 3, added + "\n" + modified + "\n" + status},
		{45, 1, status},
	} {
		output := ansi.Strip(strings.Join(m.detailMetadata(entry, test.width, test.rows), "\n"))
		if output != test.want {
			t.Errorf("metadata at width %d and %d rows = %q, want %q", test.width, test.rows, output, test.want)
		}
	}
}
