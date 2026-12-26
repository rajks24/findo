package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rajks24/findo/internal/location"
	"github.com/rajks24/findo/internal/store"
)

const LocationNotice = "Switching locations leaves existing files in place. Missing files start empty or use default preferences."

func UpdateLocations(change func(*location.Defaults)) error {
	return location.Update(change, func(before, after location.Defaults) error {
		dir, err := location.Dir()
		if err != nil {
			return err
		}
		if after.Library != before.Library {
			path := after.Library
			if path == "" {
				path = filepath.Join(dir, "commands.toml")
			}
			if err := checkFile(path); err != nil {
				return err
			}
			if _, err := store.Load(path); err != nil {
				return err
			}
		}
		if after.Preferences != before.Preferences {
			path := after.Preferences
			if path == "" {
				path = filepath.Join(dir, "config.toml")
			}
			if err := checkFile(path); err != nil {
				return err
			}
			if _, err := Load(path); err != nil {
				return err
			}
		}
		return nil
	})
}

func checkFile(path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		// A dangling symlink cannot be written by the shared file writer.
		_, err = os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("cannot use %q as a file", path)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q must be a regular file or a new file path", path)
	}
	return nil
}

func CheckBackupDirectory(path string) error {
	if path == "" {
		return nil
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%q must be a backup directory or a new directory path", path)
	}
	return nil
}
