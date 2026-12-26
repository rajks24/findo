package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rajks24/findo/internal/store"
)

func TestRunNormalizesShellLineEndings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	t.Setenv("FINDO_FILE", path)
	t.Setenv("SHELL", "/bin/sh")
	stored := "# comment\r  printf '%s\\n' first\r\nprintf '%s\\n' second"
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Add(store.Entry{Name: "multiline", Type: "cmd", Command: stored})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"run", "1"}, "first\nsecond\n"},
		{[]string{"run", "1", "--print"}, "# comment\n  printf '%s\\n' first\nprintf '%s\\n' second\n"},
		{[]string{"copy", "1", "--print"}, stored + "\n"},
	} {
		root := New()
		var output bytes.Buffer
		root.SetArgs(step.args)
		root.SetOut(&output)
		if err := root.Execute(); err != nil || output.String() != step.want {
			t.Errorf("%v returned %q, %v; want %q", step.args, output.String(), err, step.want)
		}
	}
}

func TestBareCommandShowsHelp(t *testing.T) {
	t.Setenv("FINDO_FILE", filepath.Join(t.TempDir(), "commands.toml"))
	help := func(args []string) string {
		t.Helper()
		root := New()
		var output bytes.Buffer
		root.SetArgs(args)
		root.SetOut(&output)
		root.SetErr(&output)
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return output.String()
	}

	got := help([]string{})
	if want := help([]string{"-h"}); got != want || !strings.Contains(got, "Available Commands:") {
		t.Fatalf("bare findo produced %q, want the command help %q", got, want)
	}
}

func TestRootPrintAcceptsQuery(t *testing.T) {
	t.Setenv("FINDO_FILE", filepath.Join(t.TempDir(), "commands.toml"))
	root := New()
	root.SetArgs([]string{"--print", "git", "status"})
	if err := root.Execute(); err != nil {
		t.Fatalf("print with a query should accept positional words: %v", err)
	}
}

func TestEntryNumbersFollowLibraryOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	t.Setenv("FINDO_FILE", path)
	t.Setenv("FINDO_CONFIG", filepath.Join(filepath.Dir(path), "config.toml"))
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Entries = []store.Entry{
			{Name: "first", Type: "cmd", Command: "echo first"},
			{Name: "middle", Type: "cmd", Command: "echo middle"},
			{Name: "last", Type: "cmd", Command: "echo last", Tags: []string{"keep"}},
		}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"list", "--tag", "keep"}, "3  last"},
		{[]string{"rm", "2"}, `Removed "middle"`},
		{[]string{"list", "--tag", "keep"}, "2  last"},
		{[]string{"show", "2"}, `name = "last"`},
	} {
		root := New()
		var output bytes.Buffer
		root.SetArgs(step.args)
		root.SetOut(&output)
		if err := root.Execute(); err != nil {
			t.Fatalf("%v: %v", step.args, err)
		}
		if !strings.Contains(output.String(), step.want) {
			t.Errorf("%v produced %q, want %q", step.args, output.String(), step.want)
		}
	}
}

func TestMissingArgumentsShowUsage(t *testing.T) {
	for _, name := range []string{"show", "edit", "copy", "run", "init"} {
		t.Run(name, func(t *testing.T) {
			root := New()
			root.SetArgs([]string{name})
			var stderr bytes.Buffer
			root.SetErr(&stderr)
			if err := root.Execute(); err == nil {
				t.Fatal("expected a missing argument error")
			}
			missing := "missing saved entry name"
			if name == "init" {
				missing = "missing shell"
			}
			for _, want := range []string{missing, "\nUsage:\n  findo " + name, "\nExample:\n"} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("expected %q in error output, got %q", want, stderr.String())
				}
			}
		})
	}
}

func TestAddHelpUsesSelectedType(t *testing.T) {
	for _, test := range []struct {
		flags []string
		want  []string
	}{
		{[]string{"-h"}, []string{"Entry types", "--type <type> --help", "repo-status", "author-log", "branch-review", "Release checklist", "fstatus", "--last"}},
		{[]string{"--type", "cmd", "-h"}, []string{"Save a command (cmd)", "recent-commits", "--confirm"}},
		{[]string{"--type", "partial", "-h"}, []string{"Save a partial command (partial)", "cursor at the end", "find-lines"}},
		{[]string{"--type", "snippet", "-h"}, []string{"Save a snippet (snippet)", "<name=default>", "author-summary"}},
		{[]string{"--type", "note", "-h"}, []string{"Save a note (note)", "Notes tab", "Review notes"}},
		{[]string{"--help", "--type=alias"}, []string{"Save an alias (alias)", "Use --name", "findo init zsh", "fstatus"}},
		{[]string{"--type", "unknown", "-h"}, []string{"Unknown entry type", "Entry types"}},
	} {
		t.Run(strings.Join(test.flags, " "), func(t *testing.T) {
			command := New()
			var output bytes.Buffer
			command.SetOut(&output)
			command.SetArgs(append([]string{"add"}, test.flags...))
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
			help := strings.Join(strings.Fields(output.String()), " ")
			for _, want := range test.want {
				if !strings.Contains(help, want) {
					t.Errorf("help missing %q:\n%s", want, &output)
				}
			}
		})
	}
}
