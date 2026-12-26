package store

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
	"github.com/rajks24/findo/internal/filetxn"
)

type Entry struct {
	Name        string    `toml:"name"`
	Type        string    `toml:"type"`
	Command     string    `toml:"command"`
	Desc        string    `toml:"description,omitempty"`
	Tags        []string  `toml:"tags,omitempty"`
	Confirm     bool      `toml:"confirm,omitempty"`
	Pinned      bool      `toml:"pinned,omitempty"`
	AliasOrigin string    `toml:"alias_origin,omitempty"`
	CreatedAt   time.Time `toml:"created_at,omitempty"`
	ModifiedAt  time.Time `toml:"modified_at,omitempty"`
}

func (entry Entry) Equal(other Entry) bool {
	return entry.Name == other.Name && entry.Type == other.Type && entry.Command == other.Command &&
		entry.Desc == other.Desc && entry.Confirm == other.Confirm && entry.Pinned == other.Pinned && entry.AliasOrigin == other.AliasOrigin && slices.Equal(entry.Tags, other.Tags) &&
		entry.CreatedAt.Equal(other.CreatedAt) && entry.ModifiedAt.Equal(other.ModifiedAt)
}

type Library struct {
	Entries []Entry `toml:"entries"`
}

func (library *Library) Add(entry Entry) {
	entry.CreatedAt = time.Now().UTC()
	entry.ModifiedAt = time.Time{}
	library.Entries = append(library.Entries, entry)
}

func (library *Library) Replace(index int, entry Entry) bool {
	previous := library.Entries[index]
	if entry.Type == "alias" && entry.AliasOrigin == "" {
		entry.AliasOrigin = previous.AliasOrigin
	}
	if entry.AliasOrigin == AliasOverrideFromZsh && entry.Name != previous.Name {
		entry.AliasOrigin = AliasImportedFromZsh
	}
	entry.CreatedAt, entry.ModifiedAt = previous.CreatedAt, previous.ModifiedAt
	if entry.Equal(previous) {
		return false
	}
	entry.ModifiedAt = time.Now().UTC()
	library.Entries[index] = entry
	return true
}

func Path() (string, error) {
	if path := os.Getenv("FINDO_FILE"); path != "" {
		return filepath.Abs(path)
	}
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "commands.toml"), nil
}

func ConfigDir() (string, error) {
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, "findo"), nil
}

func EntryTypes() []string {
	return []string{"cmd", "partial", "snippet", "note", "alias"}
}

func ValidType(kind string) bool {
	return slices.Contains(EntryTypes(), kind)
}

func RunnableType(kind string) bool {
	return kind == "cmd" || kind == "snippet" || kind == "alias"
}

const (
	AliasImportedFromZsh = "zsh"
	AliasOverrideFromZsh = "zsh-override"
)

func (entry Entry) AliasSourceLabel() string {
	switch entry.AliasOrigin {
	case AliasOverrideFromZsh:
		return "Override of zsh alias"
	case AliasImportedFromZsh:
		return "Imported from zsh"
	}
	return "findo library"
}

func (entry Entry) validate() error {
	if entry.Name == "" || !utf8.ValidString(entry.Name) || strings.ContainsRune(entry.Name, 0) {
		return fmt.Errorf("invalid entry name %q", entry.Name)
	}
	if !ValidType(entry.Type) {
		return fmt.Errorf("entry %q has invalid type %q (use %s)", entry.Name, entry.Type, strings.Join(EntryTypes(), ", "))
	}
	if entry.AliasOrigin != "" && (entry.Type != "alias" || (entry.AliasOrigin != AliasImportedFromZsh && entry.AliasOrigin != AliasOverrideFromZsh)) {
		return fmt.Errorf("entry %q has invalid alias_origin %q", entry.Name, entry.AliasOrigin)
	}
	if !utf8.ValidString(entry.Command) || strings.ContainsRune(entry.Command, 0) {
		return fmt.Errorf("entry %q has an invalid command", entry.Name)
	}
	if entry.Type == "alias" {
		if strings.ContainsRune(entry.Name, '=') {
			return fmt.Errorf("invalid alias name %q", entry.Name)
		}
	} else {
		if strings.TrimSpace(entry.Name) != entry.Name || strings.ContainsFunc(entry.Name, unicode.IsControl) {
			return fmt.Errorf("invalid entry name %q", entry.Name)
		}
		if strings.TrimSpace(entry.Command) == "" {
			return fmt.Errorf("entry %q needs content", entry.Name)
		}
	}
	return nil
}

func (library Library) validate() error {
	names := make(map[string]bool, len(library.Entries))
	for _, entry := range library.Entries {
		if err := entry.validate(); err != nil {
			return err
		}
		if names[entry.Name] {
			return fmt.Errorf("duplicate entry name %q", entry.Name)
		}
		names[entry.Name] = true
	}
	return nil
}

func (library Library) Index(name string) int {
	for i, entry := range library.Entries {
		if entry.Name == name {
			return i
		}
	}
	return -1
}

func Decode(reader io.Reader) (Library, error) {
	library, _, err := decode(reader)
	if err != nil {
		return Library{}, err
	}
	return library, library.validate()
}

func DecodeEntryDraft(reader io.Reader) (Entry, error) {
	library, metadata, err := decode(reader)
	if err != nil {
		return Entry{}, err
	}
	if len(library.Entries) != 1 {
		return Entry{}, errors.New("the draft must contain exactly one [[entries]] block")
	}
	var fields = make(map[string]bool)
	for _, key := range metadata.Keys() {
		if len(key) == 2 && key[0] == "entries" {
			fields[key[1]] = true
		}
	}
	for _, field := range []string{"name", "type", "command"} {
		if !fields[field] {
			return Entry{}, fmt.Errorf("missing required field %q", field)
		}
	}
	if fields["created_at"] || fields["modified_at"] {
		return Entry{}, errors.New("findo manages created_at and modified_at. Remove them from the draft")
	}
	if fields["alias_origin"] {
		return Entry{}, errors.New("findo manages alias_origin. Remove it from the draft")
	}
	entry := library.Entries[0]
	return entry, entry.validate()
}

func decode(reader io.Reader) (Library, toml.MetaData, error) {
	var library Library
	metadata, err := toml.NewDecoder(reader).Decode(&library)
	if err != nil {
		return Library{}, metadata, err
	}
	if keys := metadata.Undecoded(); len(keys) > 0 {
		return Library{}, metadata, fmt.Errorf("unknown TOML key %q", keys[0])
	}
	return library, metadata, nil
}

func Encode(writer io.Writer, library Library) error {
	if err := library.validate(); err != nil {
		return err
	}
	return toml.NewEncoder(writer).Encode(library)
}

// EncodeEntry shows the confirmation setting even when it is off. The
// library encoder keeps using the compact representation on disk.
func EncodeEntry(writer io.Writer, entry Entry) error {
	if err := entry.validate(); err != nil {
		return err
	}
	type entryDocument struct {
		Entry
		ExplicitConfirm *bool `toml:"confirm,omitempty"`
	}
	document := entryDocument{Entry: entry}
	if RunnableType(entry.Type) && !entry.Confirm {
		document.ExplicitConfirm = &entry.Confirm
	}
	return toml.NewEncoder(writer).Encode(struct {
		Entries []entryDocument `toml:"entries"`
	}{Entries: []entryDocument{document}})
}

func Load(path string) (Library, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Library{}, nil
	}
	if err != nil {
		return Library{}, err
	}
	defer file.Close()
	library, err := Decode(file)
	if err != nil {
		return Library{}, fmt.Errorf("read %s: %w", path, err)
	}
	return library, nil
}

// Update serializes library changes and publishes them atomically.
func Update(path string, change func(*Library) (bool, error)) error {
	return filetxn.Update(path, Load, change, Encode)
}
