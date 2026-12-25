package store

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestEntryDraftRequiresValidEditableFields(t *testing.T) {
	for _, test := range []struct {
		name, fields, wantError string
	}{
		{"missing alias command", `name = "shortcut"
type = "alias"`, `missing required field "command"`},
		{"explicit empty alias", `name = "shortcut"
type = "alias"
command = ""`, ""},
		{"wrong field type", `name = "shortcut"
type = "cmd"
command = "echo hello"
confirm = "yes"`, "destination has type boolean"},
		{"unknown field", `name = "shortcut"
type = "cmd"
command = "echo hello"
tag = ["example"]`, `unknown TOML key "entries.tag"`},
		{"managed date", `name = "shortcut"
type = "cmd"
command = "echo hello"
created_at = 2026-12-25T12:50:53Z`, "findo manages created_at and modified_at"},
		{"invalid entry type", `name = "shortcut"
type = "shell"
command = "echo hello"`, `invalid type "shell"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := DecodeEntryDraft(strings.NewReader("[[entries]]\n" + test.fields))
			if test.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("expected %q, got %v", test.wantError, err)
			}
		})
	}
}

func TestEntryTimestampsSurviveRenamingAndRoundTrip(t *testing.T) {
	var library Library
	library.Add(Entry{Name: "before", Type: "cmd", Command: "echo hello"})
	original := library.Entries[0]
	if original.CreatedAt.IsZero() || !original.ModifiedAt.IsZero() {
		t.Fatalf("unexpected timestamps for a new entry: %#v", original)
	}
	if library.Replace(0, original) {
		t.Fatal("saving without changes must not update timestamps")
	}
	rename := original
	rename.Name = "after"
	if !library.Replace(0, rename) {
		t.Fatal("expected the rename to count as a change")
	}
	updated := library.Entries[0]
	if !updated.CreatedAt.Equal(original.CreatedAt) || updated.ModifiedAt.Before(original.CreatedAt) {
		t.Fatalf("rename changed the creation time or failed to record modification: %#v", updated)
	}
	var encoded bytes.Buffer
	if err := Encode(&encoded, library); err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(&encoded)
	if err != nil || len(decoded.Entries) != 1 || !decoded.Entries[0].Equal(updated) {
		t.Fatalf("timestamps did not round-trip: %#v, %v", decoded, err)
	}

	legacy := updated
	legacy.CreatedAt, legacy.ModifiedAt = time.Time{}, time.Time{}
	library.Entries[0] = legacy
	legacy.Desc = "edited"
	library.Replace(0, legacy)
	if !library.Entries[0].CreatedAt.IsZero() || library.Entries[0].ModifiedAt.IsZero() {
		t.Fatal("editing a legacy entry must only record its modification time")
	}
}

func TestEncodeEntryShowsConfirmationForRunnableTypes(t *testing.T) {
	for _, kind := range EntryTypes() {
		t.Run(kind, func(t *testing.T) {
			for _, confirm := range []bool{false, true} {
				entry := Entry{Name: "example", Type: kind, Command: "echo hello", Confirm: confirm}
				var draft bytes.Buffer
				if err := EncodeEntry(&draft, entry); err != nil {
					t.Fatal(err)
				}
				text := draft.String()
				if RunnableType(kind) && !confirm && !strings.Contains(text, "confirm = false\n") {
					t.Fatalf("off must be explicit in a runnable entry, got %q", text)
				}
				decoded, err := DecodeEntryDraft(&draft)
				if err != nil || !decoded.Equal(entry) {
					t.Fatalf("entry did not round-trip: %q, %v", text, err)
				}
			}
		})
	}
}
