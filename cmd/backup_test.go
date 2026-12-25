package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rajks24/findo/internal/store"
)

func TestBackupAndRestorePreserveEntries(t *testing.T) {
	dir := t.TempDir()
	libraryPath := filepath.Join(dir, "commands.toml")
	backupPath := filepath.Join(dir, "backup.toml")
	filteredPath := filepath.Join(dir, "filtered.toml")
	t.Setenv("FINDO_FILE", libraryPath)
	t.Setenv("SHELL", "/bin/sh")
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.FixedZone("AEDT", 11*60*60))
	entries := []store.Entry{
		{Name: "script", Type: "cmd", Command: "\n# Example\r\nprintf '%s\\n' \\\n\t'hello'  \n", Desc: "Multi-line", Tags: []string{"example", "lang:sh"}, Pinned: true, CreatedAt: stamp, ModifiedAt: stamp.Add(time.Hour)},
		{Name: "prefix", Type: "partial", Command: "printf "},
		{Name: "template", Type: "snippet", Command: "printf '%s' '<value=hello>'", Confirm: true},
		{Name: "read me", Type: "note", Command: "\n\t\"\"\"\n[[entries]]\rtext\x1b\x7f\n\n"},
		{Name: "empty-alias", Type: "alias", Command: ""},
	}
	if err := store.Update(libraryPath, func(library *store.Library) (bool, error) {
		library.Entries = entries
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		root := New()
		var output bytes.Buffer
		root.SetArgs(args)
		root.SetOut(&output)
		root.SetErr(&output)
		err := root.Execute()
		return output.String(), err
	}
	require := func(args ...string) string {
		t.Helper()
		output, err := run(args...)
		if err != nil {
			t.Fatalf("%v: %v (%s)", args, err, output)
		}
		return output
	}
	checkEntries := func(want []store.Entry) {
		t.Helper()
		current, err := store.Load(libraryPath)
		if err != nil || !slices.EqualFunc(current.Entries, want, store.Entry.Equal) {
			t.Fatalf("restored library differs: %v, %+v", err, current.Entries)
		}
	}
	require("backup", backupPath)
	require("backup", filteredPath, "--type", "cmd", "--type", "note")
	data, err := os.ReadFile(backupPath)
	if err != nil || !bytes.Contains(data, []byte("# Example\\r\n")) {
		t.Fatalf("expected a readable multiline backup: %v\n%s", err, data)
	}
	if _, err := run("backup", backupPath); err == nil {
		t.Fatal("backup should refuse to overwrite an existing file")
	}
	if err := os.Remove(libraryPath); err != nil {
		t.Fatal(err)
	}
	require("restore", backupPath)
	checkEntries(entries)
	if got := require("run", "script"); got != "hello\n" {
		t.Fatalf("restored shell script printed %q", got)
	}
	require("restore", backupPath)
	checkEntries(entries)

	changed := slices.Clone(entries)
	changed[0].Command = "echo changed"
	changed[1].Desc = "keep me"
	changed = append(changed, store.Entry{Name: "extra", Type: "cmd", Command: "echo extra"})
	if err := store.Update(libraryPath, func(library *store.Library) (bool, error) {
		library.Entries = changed
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := run("restore", filteredPath, "--type", "alias", "--replace"); err == nil {
		t.Fatal("a filtered backup must not replace a type outside its scope")
	}
	if _, err := run("restore", filteredPath, "--type=", "--replace"); err == nil {
		t.Fatal("an empty explicit type filter must not fall back to the full backup scope")
	}
	if _, err := run("restore", filteredPath, "--type", "cmd"); err == nil {
		t.Fatal("default restore must refuse a same-name entry with different data")
	}
	if got := require("restore", filteredPath, "--type", "cmd", "--replace", "--dry-run"); !strings.Contains(got, "0 added, 1 updated, 1 removed") {
		t.Fatalf("unexpected restore preview %q", got)
	}
	checkEntries(changed)
	require("restore", filteredPath, "--type", "cmd", "--replace")
	want := slices.Clone(entries)
	want[1] = changed[1]
	checkEntries(want)

	f, err := os.OpenFile(backupPath, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("\n[[entries]]\nname = \"added by hand\"\ntype = \"note\"\ncommand = \"new text\"\n")
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("append to backup: %v, %v", err, closeErr)
	}
	require("restore", backupPath, "--type", "note")
	checkEntries(append(want, store.Entry{Name: "added by hand", Type: "note", Command: "new text"}))
}

func TestRestoreValidatesScopeBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "commands.toml")
	snapshot := filepath.Join(dir, "notes.toml")
	t.Setenv("FINDO_FILE", path)
	note := store.Entry{Name: "notes", Type: "note", Command: "Original"}
	command := store.Entry{Name: "keep", Type: "cmd", Command: "printf 'kept'"}
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Entries = []store.Entry{note, command}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		root := New()
		root.SetArgs(args)
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		return root.Execute()
	}
	for _, text := range []string{
		"backup_version = 1\ntypes = [\"note\"]\n",
		"backup_version = 1\ntypes = [\"note\"]\n[[entries]]\nname = \"notes\"\ntype = \"note\"\ncommand = \"edited\"\npin = true\n",
		"backup_version = 1\ntypes = [\"note\"]\n[[entries]]\nname = \"keep\"\ntype = \"note\"\ncommand = \"conflict\"\n",
	} {
		if err := os.WriteFile(snapshot, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if err := run("restore", snapshot, "--replace"); err == nil {
			t.Fatalf("expected a validation error for %q", text)
		}
		library, err := store.Load(path)
		if err != nil || !slices.EqualFunc(library.Entries, []store.Entry{note, command}, store.Entry.Equal) {
			t.Fatalf("rejected backup changed the library: %+v, %v", library, err)
		}
	}
	empty := filepath.Join(dir, "empty-aliases.toml")
	if err := run("backup", empty, "--type", "alias"); err != nil {
		t.Fatal(err)
	}
	if err := run("restore", empty, "--replace"); err != nil {
		t.Fatal(err)
	}
	library, err := store.Load(path)
	if err != nil || !slices.EqualFunc(library.Entries, []store.Entry{note, command}, store.Entry.Equal) {
		t.Fatalf("empty scoped backup changed other types: %+v, %v", library, err)
	}
}
