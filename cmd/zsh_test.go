package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rajks24/findo/internal/store"
)

func TestImportAliasesIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.toml")
	t.Setenv("FINDO_FILE", path)
	if err := store.Update(path, func(library *store.Library) (bool, error) {
		library.Entries = append(library.Entries, store.Entry{Name: "gs", Type: "alias", Command: "git status", Tags: []string{"git"}})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	input := "gs\x00git status --short\x00quoted\x00printf '%s\\n' \"two words\"\nprint done\x00empty\x00\x00\x00"
	for _, expected := range []string{"Imported 2 aliases\n", "Imported 0 aliases\n"} {
		root := New()
		root.SetArgs([]string{"import-aliases"})
		root.SetIn(strings.NewReader(input))
		var out, stderr bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&stderr)
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		if out.String() != expected || !strings.Contains(stderr.String(), `Skipped "gs"`) {
			t.Fatalf("stdout = %q, stderr = %q", out.String(), stderr.String())
		}
	}

	library, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.Entry{
		{Name: "gs", Type: "alias", Command: "git status", Tags: []string{"git"}},
		{Name: "quoted", Type: "alias", Command: "printf '%s\\n' \"two words\"\nprint done", AliasOrigin: store.AliasImportedFromZsh},
		{Name: "empty", Type: "alias", AliasOrigin: store.AliasImportedFromZsh},
	}
	if len(library.Entries) != len(want) {
		t.Fatalf("entries = %#v", library.Entries)
	}
	for i, entry := range want {
		if i > 0 {
			if library.Entries[i].CreatedAt.IsZero() || !library.Entries[i].ModifiedAt.IsZero() {
				t.Errorf("newly imported alias has incorrect timestamps: %#v", library.Entries[i])
			}
			entry.CreatedAt = library.Entries[i].CreatedAt
		}
		if !library.Entries[i].Equal(entry) {
			t.Errorf("entry %d = %#v, want %#v", i, library.Entries[i], entry)
		}
	}
}

func TestZshAliasOverrideRestoresExternalDefinition(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is unavailable")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FINDO_TEST_ALIAS_DIR", dir)
	for name, content := range map[string]string{
		"init.zsh": zshIntegration,
		"findo":    "#!/bin/sh\nif [ \"$1\" = _aliases ]; then cat \"$FINDO_TEST_ALIAS_DIR/$FINDO_TEST_SNAPSHOT\"; fi\n",
		"original": "demo\x00print saved\x00\x00\x00",
		"override": "demo\x00print override\x00zsh-override\x00\x00",
		"edited":   "demo\x00print edited\x00zsh-override\x00\x00",
		"empty":    "\x00",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command(zsh, "-fc", `
source "$FINDO_TEST_ALIAS_DIR/init.zsh" || exit 1
unalias run-help which-command
alias 'demo=print external'
export FINDO_TEST_SNAPSHOT=original
_findo_refresh_aliases && [[ ${aliases[demo]} == 'print external' ]] || exit 2
FINDO_TEST_SNAPSHOT=override
_findo_refresh_aliases && [[ ${aliases[demo]} == 'print override' ]] || exit 3
_findo_alias_input
FINDO_TEST_SNAPSHOT=edited
_findo_refresh_aliases && [[ ${aliases[demo]} == 'print edited' ]] || exit 4
FINDO_TEST_SNAPSHOT=empty
findo config --library-path=/alternate/commands.toml && [[ ${aliases[demo]} == 'print external' ]] || exit 5
`)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("zsh alias lifecycle: %v", err)
	}
	if string(output) != "demo\x00print external\x00\x00" {
		t.Fatalf("expected original shell definition in the alias browser, got %q", output)
	}
}
