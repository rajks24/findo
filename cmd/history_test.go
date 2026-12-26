package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rajks24/findo/internal/store"
)

func TestHistorySavesExactSelection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "commands.toml")
	t.Setenv("FINDO_FILE", path)
	t.Setenv("FINDO_CONFIG", filepath.Join(dir, "config.toml"))
	t.Setenv("FINDO_HISTORY_INPUT", "1")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	selected := "printf '%s\\n' 'two words'\n\tprintf '%s' 'done'  "
	var output bytes.Buffer
	run := func(flags ...string) error {
		output.Reset()
		root := New()
		root.SetArgs(append([]string{"history"}, flags...))
		root.SetIn(strings.NewReader("echo newer\x00" + selected + "\x00"))
		root.SetOut(&output)
		root.SetErr(&bytes.Buffer{})
		return root.Execute()
	}
	fzf := filepath.Join(dir, "fzf")
	if err := os.WriteFile(fzf, []byte("#!/bin/sh\nexit 130\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := run("-n", "selected", "-d", "Short description", "-t", "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("cancel should not write the library: %v", err)
	}
	if err := os.WriteFile(fzf, []byte("#!/bin/sh\nprintf '%s\\n' \"$FINDO_TEST_HISTORY_KEY\"\nsed -n '2p'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FINDO_TEST_HISTORY_KEY", "")
	if err := run("-n", "selected", "-d", "Short description", "-t", "demo"); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != selected+"\n" {
		t.Fatalf("recall output = %q, want original command", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("recall should not write the library: %v", err)
	}
	t.Setenv("FINDO_TEST_HISTORY_KEY", "ctrl-s")
	if err := run("-n", "selected", "-d", "Short description", "-t", "demo"); err != nil {
		t.Fatal(err)
	}
	if err := run("--name", "selected-long", "--description", "Long description", "--tags", "demo"); err != nil {
		t.Fatal(err)
	}
	library, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Entries) != 2 {
		t.Fatalf("saved %d entries, want two", len(library.Entries))
	}
	for i, want := range [][2]string{{"selected", "Short description"}, {"selected-long", "Long description"}} {
		entry := library.Entries[i]
		if entry.Type != "cmd" || entry.Name != want[0] || entry.Desc != want[1] || entry.Command != selected ||
			len(entry.Tags) != 1 || entry.Tags[0] != "demo" {
			t.Fatalf("unexpected saved entry: %+v", entry)
		}
	}
}

func TestHistoryUsesConfiguredHeight(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	t.Setenv("FINDO_CONFIG", configPath)
	t.Setenv("FINDO_HISTORY_INPUT", "1")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	trace := filepath.Join(dir, "fzf-args")
	t.Setenv("FINDO_TEST_FZF_ARGS", trace)
	if err := os.WriteFile(filepath.Join(dir, "fzf"), []byte(`#!/bin/sh
if [ "$1" = --help ]; then
  [ "$FINDO_TEST_FZF_INFO" = 1 ] && printf '%s\n' --info-command
  exit 0
fi
printf '%s\n' "$@" > "$FINDO_TEST_FZF_ARGS"
exit 130
`), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("sort = \"name\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		root := New()
		root.SetArgs(args)
		root.SetIn(strings.NewReader("echo recorded\x00"))
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		return root.Execute()
	}
	for _, test := range []struct{ size, flag string }{
		{"", "--height=50%"},
		{"quarter", "--height=25%"},
		{"half", "--height=50%"},
		{"three-quarter", "--height=75%"},
		{"full", ""},
	} {
		t.Setenv("FINDO_TEST_FZF_INFO", "1")
		if test.size != "" {
			if err := run("config", "--history-height", test.size); err != nil {
				t.Fatal(err)
			}
		}
		if err := run("history"); err != nil {
			t.Fatal(err)
		}
		args, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		for _, option := range []string{"--border=rounded", "--layout=default", "--header=Command history", "--expect=ctrl-s", "--info-command=", "$FZF_POS"} {
			if !strings.Contains(string(args), option) {
				t.Errorf("size %q missing layout option %q", test.size, option)
			}
		}
		var actual string
		for _, arg := range strings.Split(string(args), "\n") {
			if strings.HasPrefix(arg, "--height=") {
				actual = arg
			}
		}
		if actual != test.flag {
			t.Errorf("size %q gave %q, want %q", test.size, actual, test.flag)
		}
	}
	if err := run("config", "--history-height", "large"); err == nil {
		t.Fatal("invalid picker size should be rejected")
	}
}
