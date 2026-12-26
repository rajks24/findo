package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func activeBackupDirectory() (string, error) {
	library, err := store.Path()
	if err != nil {
		return "", err
	}
	path, err := config.Path()
	if err != nil {
		return "", err
	}
	settings, err := config.Load(path)
	if err != nil {
		return "", err
	}
	return settings.BackupDirectory(library), nil
}

func backupScope(types []string, separator string) string {
	known := store.EntryTypes()
	if len(types) == len(known) {
		return "all"
	}
	var ordered []string
	for _, kind := range known {
		if slices.Contains(types, kind) {
			ordered = append(ordered, kind)
		}
	}
	return strings.Join(ordered, separator)
}

func readBackup(path string) (store.Backup, error) {
	file, err := os.Open(path)
	if err != nil {
		return store.Backup{}, err
	}
	defer file.Close()
	backup, err := store.DecodeBackup(file)
	if err != nil {
		return store.Backup{}, fmt.Errorf("read backup %s: %w", path, err)
	}
	return backup, nil
}

func backupPathCmd() *cobra.Command {
	return &cobra.Command{
		Use: "path", Short: "Print the active backup folder path", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folder, err := activeBackupDirectory()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), folder)
			return err
		},
	}
}

func backupListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List available backups in the active backup folder", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folder, err := activeBackupDirectory()
			if err != nil {
				return err
			}
			files, err := os.ReadDir(folder)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			type snapshot struct {
				path, scope string
				entries     int
				modified    time.Time
			}
			var backups []snapshot
			for _, file := range files {
				if !strings.EqualFold(filepath.Ext(file.Name()), ".toml") || !file.Type().IsRegular() {
					continue
				}
				info, err := file.Info()
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err != nil {
					return err
				}
				if !info.Mode().IsRegular() {
					continue
				}
				path := filepath.Join(folder, file.Name())
				backup, err := readBackup(path)
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "Skipped %q: %v\n", file.Name(), err)
					continue
				}
				backups = append(backups, snapshot{path, backupScope(backup.Types, ","), len(backup.Entries), info.ModTime()})
			}
			if len(backups) == 0 {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "No backups in %s\n", folder)
				return err
			}
			slices.SortStableFunc(backups, func(a, b snapshot) int { return b.modified.Compare(a.modified) })
			output := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(output, "MODIFIED\tSCOPE\tENTRIES\tPATH")
			for _, backup := range backups {
				fmt.Fprintf(output, "%s\t%s\t%d\t%s\n", backup.modified.Local().Format("2006-01-02 15:04:05 MST"), backup.scope, backup.entries, backup.path)
			}
			return output.Flush()
		},
	}
}

func backupDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <filename-or-path>", Short: "Delete a backup from the active backup folder",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			folder, err := activeBackupDirectory()
			if err != nil {
				return err
			}
			path := filepath.Clean(args[0])
			if !filepath.IsAbs(path) && filepath.Base(path) == path {
				path = filepath.Join(folder, path)
			}
			path, err = filepath.Abs(path)
			if err != nil {
				return err
			}
			if filepath.Dir(path) != folder || !strings.EqualFold(filepath.Ext(path), ".toml") {
				return fmt.Errorf("choose a TOML backup inside %q", folder)
			}
			info, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("%q is not a regular backup file", path)
			}
			if _, err := readBackup(path); err != nil {
				return err
			}
			if err := os.Remove(path); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Deleted backup %s\n", path)
			return err
		},
	}
}
