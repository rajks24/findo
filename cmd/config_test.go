package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigAndListSortKeepEntryNumbers(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "config.toml")
	library := filepath.Join(dir, "commands.toml")
	t.Setenv("FINDO_CONFIG", settings)
	t.Setenv("FINDO_FILE", library)
	if err := os.WriteFile(library, []byte(`
[[entries]]
name = "legacy"
type = "note"
command = "Legacy"
[[entries]]
name = "first"
type = "note"
command = "First"
created_at = 2025-01-01T00:00:00Z
[[entries]]
name = "latest"
type = "note"
command = "Latest"
created_at = 2026-01-01T00:00:00Z
`), 0600); err != nil {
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
	check := func(want string, args ...string) {
		t.Helper()
		out, err := run(args...)
		if err != nil || !strings.HasPrefix(out, want) {
			t.Fatalf("%v = %q, %v; want prefix %q", args, out, err, want)
		}
	}
	check("sort = \"newest\"", "config")
	check(settings, "config", "--path")
	check("3  latest", "list", "--type", "note")
	check("sort = \"oldest\"", "config", "--sort", "oldest", "--start-tab", "notes")
	check("2  first", "list", "--type", "note")
	check("1  legacy", "list", "--sort", "library")
	check("2  first", "list")
	if _, err := run("config", "--sort", "wrong"); err == nil {
		t.Fatal("an invalid sort should be rejected")
	}
	out, err := run("config")
	if err != nil || !strings.Contains(out, "sort = \"oldest\"") || !strings.Contains(out, "start_tab = \"notes\"") {
		t.Fatalf("invalid save or list override changed settings: %q, %v", out, err)
	}
	check("[[entries]]\n  name = \"latest\"", "show", "3")
}

func TestStorageDefaultsSwitchWithoutMovingData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("FINDO_FILE", "")
	t.Setenv("FINDO_CONFIG", "")
	run := func(args ...string) (string, error) {
		root := New()
		var out bytes.Buffer
		root.SetArgs(args)
		root.SetOut(&out)
		root.SetErr(&out)
		err := root.Execute()
		return out.String(), err
	}
	check := func(want string, args ...string) {
		t.Helper()
		got, err := run(args...)
		if err != nil || !strings.Contains(got, want) {
			t.Fatalf("%v = %q, %v; want %q", args, got, err, want)
		}
	}
	defaults := filepath.Join(dir, "findo")
	check(filepath.Join(defaults, "commands.toml"), "config", "--paths")
	check("Saved", "add", "echo original", "--name", "original")
	check(`sort = "name"`, "config", "--sort", "name")
	newLibrary := filepath.Join(dir, "workspace", "library.toml")
	newPrefs := filepath.Join(dir, "prefs.toml")
	check("existing files in place", "config", "--library-path", newLibrary, "--preferences-path", newPrefs)
	check(newPrefs, "config", "--path")
	check(filepath.Join(dir, "workspace", "backups"), "backup", "path")
	check(`sort = "newest"`, "config")
	if _, err := run("show", "original"); err == nil {
		t.Fatal("expected a separate library at the new path")
	}
	check("Saved", "add", "echo alternate", "--name", "alternate")
	if _, err := run("config", "--preferences-path", newLibrary); err == nil {
		t.Fatal("library and preferences paths must be distinct")
	}
	if _, err := run("config", "--library-path", dir); err == nil {
		t.Fatal("expected a file path, not a directory")
	}
	t.Setenv("FINDO_FILE", filepath.Join(defaults, "commands.toml"))
	check("FINDO_FILE override", "config", "--paths")
	check("echo original", "show", "original")
	t.Setenv("FINDO_FILE", "")
	check("echo alternate", "show", "alternate")
	check(filepath.Join(defaults, "commands.toml"), "config", "--library-path=", "--preferences-path=")
	check(`sort = "name"`, "config")
	check("echo original", "show", "original")
}
