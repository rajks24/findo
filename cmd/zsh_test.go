package cmd

import (
	"bytes"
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
