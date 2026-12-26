package location

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/rajks24/findo/internal/filetxn"
)

// Defaults is stored at a fixed location so the preferences file can be moved.
type Defaults struct {
	Library     string `toml:"library_path,omitempty"`
	Preferences string `toml:"preferences_path,omitempty"`
}

func Dir() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "findo"), nil
}

func Load() (Defaults, error) {
	dir, err := Dir()
	if err != nil {
		return Defaults{}, err
	}
	return load(filepath.Join(dir, "locations.toml"))
}

func load(path string) (Defaults, error) {
	var defaults Defaults
	meta, err := toml.DecodeFile(path, &defaults)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err == nil && len(meta.Undecoded()) > 0 {
		err = fmt.Errorf("unknown location setting %q", meta.Undecoded()[0])
	}
	if err == nil {
		err = defaults.validate(filepath.Dir(path))
	}
	if err != nil {
		return Defaults{}, fmt.Errorf("read %s: %w", path, err)
	}
	return defaults, nil
}

func Update(change func(*Defaults), check func(before, after Defaults) error) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return filetxn.Update(filepath.Join(dir, "locations.toml"), load, func(defaults *Defaults) (bool, error) {
		original := *defaults
		change(defaults)
		if err := defaults.validate(dir); err != nil {
			return false, err
		}
		return *defaults != original, check(original, *defaults)
	}, func(w io.Writer, defaults Defaults) error {
		return toml.NewEncoder(w).Encode(defaults)
	})
}

func (d Defaults) validate(dir string) error {
	for _, path := range []string{d.Library, d.Preferences} {
		if path != "" && (!filepath.IsAbs(path) || strings.ContainsAny(path, "\x00\r\n") || strings.HasSuffix(filepath.Clean(path), ".lock")) {
			return fmt.Errorf("use an absolute file path or leave it empty to use the default")
		}
	}
	library := cleanOrDefault(d.Library, dir, "commands.toml")
	preferences := cleanOrDefault(d.Preferences, dir, "config.toml")
	seen := make(map[string]bool)
	for _, path := range []string{library, preferences, filepath.Join(dir, "locations.toml")} {
		resolved := canonical(path)
		if seen[resolved] {
			return fmt.Errorf("library, preferences, and locations must use separate files")
		}
		seen[resolved] = true
	}
	return nil
}

// Resolve prioritizes the session's environment, then saved and built-in defaults.
func Resolve(env, filename string, stored func(Defaults) string) (string, error) {
	if override := os.Getenv(env); override != "" {
		return filepath.Abs(override)
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	defaults, err := load(filepath.Join(dir, "locations.toml"))
	if err != nil {
		return "", err
	}
	return cleanOrDefault(stored(defaults), dir, filename), nil
}

func cleanOrDefault(path, dir, filename string) string {
	if path == "" {
		return filepath.Join(dir, filename)
	}
	return filepath.Clean(path)
}

// Resolve symlinks in existing ancestors, including for new destination files.
func canonical(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(canonical(parent), filepath.Base(path))
}
