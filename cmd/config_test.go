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
