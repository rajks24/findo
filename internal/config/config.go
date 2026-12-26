package config

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/rajks24/findo/internal/filetxn"
	"github.com/rajks24/findo/internal/store"
)

type Settings struct {
	Sort          string `toml:"sort"`
	PinnedFirst   bool   `toml:"pinned_first"`
	StartTab      string `toml:"start_tab"`
	BackupDir     string `toml:"backup_dir"`
	HistoryHeight string `toml:"history_height"`
	ConfirmPrompt bool   `toml:"confirm_prompt"`
}

var SortOrders = []string{"newest", "oldest", "modified", "name", "library"}
var StartTabs = []string{"all", "pinned", "commands", "partials", "snippets", "notes", "aliases"}
var HistoryHeights = []string{"quarter", "half", "three-quarter", "full"}

func Defaults() Settings {
	return Settings{Sort: "newest", StartTab: "all", HistoryHeight: "half", ConfirmPrompt: true}
}

func Path() (string, error) {
	if path := os.Getenv("FINDO_CONFIG"); path != "" {
		return filepath.Abs(path)
	}
	dir, err := store.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

func (s Settings) Validate() error {
	if !slices.Contains(SortOrders, s.Sort) {
		return fmt.Errorf("invalid sort %q (use %s)", s.Sort, strings.Join(SortOrders, ", "))
	}
	if !slices.Contains(StartTabs, s.StartTab) {
		return fmt.Errorf("invalid start_tab %q (use %s)", s.StartTab, strings.Join(StartTabs, ", "))
	}
	if s.BackupDir != "" && (!filepath.IsAbs(s.BackupDir) || strings.ContainsAny(s.BackupDir, "\x00\r\n")) {
		return fmt.Errorf("backup_dir must be an absolute folder path or empty to use the default")
	}
	if !slices.Contains(HistoryHeights, s.HistoryHeight) {
		return fmt.Errorf("invalid history_height %q (use %s)", s.HistoryHeight, strings.Join(HistoryHeights, ", "))
	}
	return nil
}

func (s Settings) BackupDirectory(libraryPath string) string {
	if s.BackupDir != "" {
		return filepath.Clean(s.BackupDir)
	}
	return filepath.Join(filepath.Dir(libraryPath), "backups")
}

func Load(path string) (Settings, error) {
	settings := Defaults()
	metadata, err := toml.DecodeFile(path, &settings)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err == nil {
		if unknown := metadata.Undecoded(); len(unknown) > 0 {
			err = fmt.Errorf("unknown setting %q", unknown[0].String())
		} else {
			err = settings.Validate()
		}
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read %s: %w", path, err)
	}
	return settings, nil
}

func Encode(w io.Writer, settings Settings) error {
	return toml.NewEncoder(w).Encode(settings)
}

func Update(path string, change func(*Settings)) (Settings, error) {
	var effective Settings
	err := filetxn.Update(path, Load, func(current *Settings) (bool, error) {
		change(current)
		effective = *current
		return true, current.Validate()
	}, Encode)
	return effective, err
}

// Order changes display order while retaining each entry's library index.
func Order(indexes []int, entries []store.Entry, order string, pinnedFirst bool) {
	slices.SortFunc(indexes, func(i, j int) int {
		a, b := entries[i], entries[j]
		if pinnedFirst && a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		switch order {
		case "library":
			return cmp.Compare(i, j)
		case "name":
			if result := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); result != 0 {
				return result
			}
			return cmp.Compare(i, j)
		case "oldest":
			return compareDates(a.CreatedAt, b.CreatedAt, i, j, false)
		case "modified":
			return compareDates(lastChange(a), lastChange(b), i, j, true)
		default:
			return compareDates(a.CreatedAt, b.CreatedAt, i, j, true)
		}
	})
}

func lastChange(entry store.Entry) time.Time {
	if entry.ModifiedAt.IsZero() {
		return entry.CreatedAt
	}
	return entry.ModifiedAt
}

func compareDates(a, b time.Time, i, j int, descending bool) int {
	if a.IsZero() != b.IsZero() {
		if a.IsZero() {
			return 1
		}
		return -1
	}
	if result := a.Compare(b); result != 0 {
		if descending {
			return -result
		}
		return result
	}
	if descending {
		return cmp.Compare(j, i)
	}
	return cmp.Compare(i, j)
}
