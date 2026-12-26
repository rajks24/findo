package store

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const backupVersion = 1

type Backup struct {
	Types   []string
	Entries []Entry
}

type backupDocument struct {
	Version int           `toml:"backup_version"`
	Types   []string      `toml:"types"`
	Entries []backupEntry `toml:"entries"`
}

type backupEntry struct {
	Name        string         `toml:"name"`
	Type        string         `toml:"type"`
	Content     *backupContent `toml:"command"`
	Desc        string         `toml:"description"`
	Tags        []string       `toml:"tags"`
	Confirm     bool           `toml:"confirm"`
	Pinned      bool           `toml:"pinned"`
	AliasOrigin string         `toml:"alias_origin,omitempty"`
	CreatedAt   time.Time      `toml:"created_at,omitempty"`
	ModifiedAt  time.Time      `toml:"modified_at,omitempty"`
}

type backupContent string

// MarshalTOML keeps line feeds readable and escapes bytes that TOML would
// otherwise interpret as delimiters, continuations, or carriage returns.
func (content backupContent) MarshalTOML() ([]byte, error) {
	var text strings.Builder
	delimiter := `"`
	if strings.ContainsRune(string(content), '\n') {
		delimiter = `"""`
	}
	text.WriteString(delimiter)
	if delimiter == `"""` {
		text.WriteByte('\n')
	}
	for _, r := range content {
		switch r {
		case '\n', '\t':
			if r == '\t' && delimiter == `"` {
				text.WriteString(`\t`)
			} else {
				text.WriteRune(r)
			}
		case '\r':
			text.WriteString(`\r`)
		case '\\', '"':
			text.WriteByte('\\')
			text.WriteRune(r)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&text, `\u%04X`, r)
			} else {
				text.WriteRune(r)
			}
		}
	}
	text.WriteString(delimiter)
	return []byte(text.String()), nil
}

func (backup Backup) Select(types []string) (Backup, error) {
	if len(types) == 0 {
		return backup, nil
	}
	for _, kind := range types {
		if !slices.Contains(backup.Types, kind) {
			return Backup{}, fmt.Errorf("backup does not cover entry type %q", kind)
		}
	}
	result := Backup{Types: types}
	for _, entry := range backup.Entries {
		if slices.Contains(types, entry.Type) {
			result.Entries = append(result.Entries, entry)
		}
	}
	return result, nil
}

func NewBackup(library Library, types []string) (Backup, error) {
	return (Backup{Types: EntryTypes(), Entries: library.Entries}).Select(types)
}

func EncodeBackup(writer io.Writer, backup Backup) error {
	document := backupDocument{Version: backupVersion, Types: backup.Types, Entries: make([]backupEntry, 0, len(backup.Entries))}
	for _, entry := range backup.Entries {
		content := backupContent(entry.Command)
		document.Entries = append(document.Entries, backupEntry{
			Name: entry.Name, Type: entry.Type, Content: &content, Desc: entry.Desc,
			Tags: entry.Tags, Confirm: entry.Confirm, Pinned: entry.Pinned, AliasOrigin: entry.AliasOrigin,
			CreatedAt: entry.CreatedAt, ModifiedAt: entry.ModifiedAt,
		})
	}
	return toml.NewEncoder(writer).Encode(document)
}

func DecodeBackup(reader io.Reader) (Backup, error) {
	var document backupDocument
	metadata, err := toml.NewDecoder(reader).Decode(&document)
	if err != nil {
		return Backup{}, err
	}
	if document.Version != backupVersion {
		return Backup{}, fmt.Errorf("unsupported or missing backup_version (expected %d)", backupVersion)
	}
	if keys := metadata.Undecoded(); len(keys) > 0 {
		return Backup{}, fmt.Errorf("unknown TOML key %q", keys[0])
	}
	if len(document.Types) == 0 || !metadata.IsDefined("entries") {
		return Backup{}, fmt.Errorf("a backup must declare its types and entries")
	}
	var checked []string
	for _, kind := range document.Types {
		if !ValidType(kind) || slices.Contains(checked, kind) {
			return Backup{}, fmt.Errorf("invalid or duplicate backup type %q", kind)
		}
		checked = append(checked, kind)
	}
	backup := Backup{Types: document.Types}
	for _, record := range document.Entries {
		if record.Content == nil {
			return Backup{}, fmt.Errorf("entry %q is missing the command field", record.Name)
		}
		entry := Entry{
			Name: record.Name, Type: record.Type, Command: string(*record.Content), Desc: record.Desc,
			Tags: record.Tags, Confirm: record.Confirm, Pinned: record.Pinned, AliasOrigin: record.AliasOrigin,
			CreatedAt: record.CreatedAt, ModifiedAt: record.ModifiedAt,
		}
		if !slices.Contains(backup.Types, entry.Type) {
			return Backup{}, fmt.Errorf("entry %q has type %q outside the backup scope", entry.Name, entry.Type)
		}
		backup.Entries = append(backup.Entries, entry)
	}
	return backup, (Library{Entries: backup.Entries}).validate()
}

func (backup Backup) Restore(library *Library, replace bool) (bool, error) {
	var entries []Entry
	if replace {
		remaining := backup.Entries
		for _, entry := range library.Entries {
			if !slices.Contains(backup.Types, entry.Type) {
				entries = append(entries, entry)
			} else if len(remaining) != 0 {
				entries = append(entries, remaining[0])
				remaining = remaining[1:]
			}
		}
		entries = append(entries, remaining...)
	} else {
		byName := make(map[string]Entry, len(library.Entries))
		for _, entry := range library.Entries {
			byName[entry.Name] = entry
		}
		entries = slices.Clone(library.Entries)
		for _, incoming := range backup.Entries {
			if existing, found := byName[incoming.Name]; !found {
				entries = append(entries, incoming)
			} else if !incoming.Equal(existing) {
				return false, fmt.Errorf("entry %q differs from the backup; use --replace to restore the selected scope or rename the entry in the backup", incoming.Name)
			}
		}
	}
	candidate := Library{Entries: entries}
	if err := candidate.validate(); err != nil {
		return false, err
	}
	changed := !slices.EqualFunc(library.Entries, entries, Entry.Equal)
	*library = candidate
	return changed, nil
}
