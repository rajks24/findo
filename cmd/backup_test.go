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
		{Name: "empty-alias", Type: "alias", Command: "", AliasOrigin: store.AliasImportedFromZsh},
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

func TestBackupInventoryUsesConfiguredFolder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FINDO_FILE", filepath.Join(dir, "commands.toml"))
	t.Setenv("FINDO_CONFIG", filepath.Join(dir, "config.toml"))
	run := func(args ...string) (string, error) {
		root := New()
		buffer := &bytes.Buffer{}
		root.SetOut(buffer)
		root.SetErr(buffer)
		root.SetArgs(args)
		err := root.Execute()
		return buffer.String(), err
	}
	must := func(args ...string) string {
		t.Helper()
		out, err := run(args...)
		if err != nil {
			t.Fatalf("%v: %v (%s)", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	folder := filepath.Join(dir, "backups")
	if got := must("backup", "path"); got != folder {
		t.Fatalf("default backup folder = %q, want %q", got, folder)
	}
	if got := must("backup", "list"); !strings.Contains(got, "No backups") {
		t.Fatalf("missing default folder: %q", got)
	}

	must("add", "sample note", "--name", "notes", "--type", "note")
	must("add", "printf sample", "--name", "sample")
	must("backup", "all")
	must("backup", "type", "note", "cmd")
	must("backup", "type", "note")
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 3 {
		t.Fatalf("backup files: %v, %v", files, err)
	}
	legacy := filepath.Join(folder, "findo-20260101T010000.000000000Z.toml")
	if !strings.HasPrefix(files[0].Name(), "findo-all-") ||
		!strings.HasPrefix(files[1].Name(), "findo-cmd-note-") ||
		!strings.HasPrefix(files[2].Name(), "findo-note-") {
		t.Fatalf("automatic names should include canonical scopes: %v", files)
	}
	if err := os.Rename(filepath.Join(folder, files[0].Name()), legacy); err != nil {
		t.Fatal(err)
	}
	inventory := must("backup", "list")
	for _, expected := range []string{"all", "cmd,note", filepath.Join(folder, files[2].Name()), legacy} {
		if !strings.Contains(inventory, expected) {
			t.Fatalf("missing %q in inventory: %s", expected, inventory)
		}
	}
	must("backup", "delete", legacy)
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("deleted file remains: %v", err)
	}

	override := filepath.Join(dir, "custom backups")
	must("config", "--backup-dir", override)
	must("backup", "type", "note")
	if got := must("backup", "path"); got != override {
		t.Fatalf("custom backup folder = %q", got)
	}
	outside := filepath.Join(folder, files[2].Name())
	if _, err := run("backup", "delete", outside); err == nil {
		t.Fatal("delete should reject a backup outside the active folder")
	}
	if err := os.Symlink(outside, filepath.Join(override, "link.toml")); err != nil {
		t.Fatal(err)
	}
	if _, err := run("backup", "delete", "link.toml"); err == nil {
		t.Fatal("delete should reject symlinks")
	}
	if got := must("restore", outside, "--dry-run"); !strings.Contains(got, "no changes") {
		t.Fatalf("restore must accept files outside the active inventory: %s", got)
	}
	must("config", "--backup-dir=")
	if got := must("backup", "path"); got != folder {
		t.Fatalf("reset backup folder = %q, want %q", got, folder)
	}
}

func TestBackupTypeOutputAndCompletion(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FINDO_FILE", filepath.Join(dir, "commands.toml"))
	t.Setenv("FINDO_CONFIG", filepath.Join(dir, "config.toml"))
	run := func(args ...string) (string, error) {
		root := New()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(args)
		err := root.Execute()
		return out.String(), err
	}
	path := filepath.Join(dir, "selected.toml")
	if _, err := run("backup", "type", "cmd,note", "--output", path); err != nil {
		t.Fatal(err)
	}
	backup, err := readBackup(path)
	if err != nil || !slices.Equal(backup.Types, []string{"cmd", "note"}) {
		t.Fatalf("scoped backup = %+v, %v", backup, err)
	}
	if _, err := run("backup", "type"); err == nil {
		t.Fatal("backup type requires at least one entry type")
	}

	for _, test := range []struct {
		args []string
		want []string
	}{
		{[]string{"backup", ""}, []string{"all", "delete", "list", "path", "type"}},
		{[]string{"backup", "type", ""}, []string{"cmd", "partial", "snippet", "note", "alias"}},
		{[]string{"backup", "type", "cmd", ""}, []string{"partial", "snippet", "note", "alias"}},
		{[]string{"backup", "type", "cmd,no"}, []string{"cmd,note"}},
		{[]string{"backup", "--type", "cmd,no"}, []string{"cmd,note"}},
	} {
		out, err := run(append([]string{"__complete"}, test.args...)...)
		var candidates []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			if !strings.HasPrefix(line, ":") {
				value, _, _ := strings.Cut(line, "\t")
				candidates = append(candidates, value)
			}
		}
		if err != nil || !slices.Equal(candidates, test.want) {
			t.Errorf("completion %v = %v, %v; want %v", test.args, candidates, err, test.want)
		}
	}
}
