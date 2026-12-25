package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rajks24/findo/internal/filetxn"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func backupCmd() *cobra.Command {
	var types []string
	command := &cobra.Command{
		Use:   "backup [file]",
		Short: "Save an editable TOML backup of your entries",
		Long:  "Save entry fields and original content to a new TOML file. Without a path, writes a timestamped file in the backups folder beside the library.",
		Args:  cobra.MaximumNArgs(1),
		Example: "  findo backup\n" +
			"  findo backup ./release-backup.toml --type cmd,partial",
		RunE: func(cmd *cobra.Command, args []string) error {
			kinds, err := backupTypes(cmd, types)
			if err != nil {
				return err
			}
			libraryPath, err := store.Path()
			if err != nil {
				return err
			}
			library, err := store.Load(libraryPath)
			if err != nil {
				return err
			}
			path := filepath.Join(filepath.Dir(libraryPath), "backups", "findo-"+time.Now().UTC().Format("20060102T150405.000000000Z")+".toml")
			if len(args) != 0 {
				path, err = filepath.Abs(args[0])
				if err != nil {
					return err
				}
			}
			backup, err := store.NewBackup(library, kinds)
			if err != nil {
				return err
			}
			if err := filetxn.Create(path, func(writer io.Writer) error {
				return store.EncodeBackup(writer, backup)
			}); err != nil {
				return fmt.Errorf("write backup %s: %w", path, err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Backed up %d entries to %s\n", len(backup.Entries), path)
			return err
		},
	}
	addBackupTypeFlag(command, &types)
	return command
}

func restoreCmd() *cobra.Command {
	var types []string
	var replace, dryRun bool
	command := &cobra.Command{
		Use:   "restore <file>",
		Short: "Restore entries from a findo backup",
		Long:  "Validate a findo backup and add missing entries. Identical entries are skipped. Use --replace to restore the exact entries for the selected backup types, including removing entries of those types absent from the backup.",
		Args:  cobra.ExactArgs(1),
		Example: "  findo restore ./release-backup.toml\n" +
			"  findo restore ./release-backup.toml --type note --replace --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			kinds, err := backupTypes(cmd, types)
			if err != nil {
				return err
			}
			file, err := os.Open(args[0])
			if err != nil {
				return err
			}
			backup, err := store.DecodeBackup(file)
			file.Close()
			if err != nil {
				return fmt.Errorf("read backup %s: %w", args[0], err)
			}
			backup, err = backup.Select(kinds)
			if err != nil {
				return err
			}
			path, err := store.Path()
			if err != nil {
				return err
			}
			var summary string
			change := func(library *store.Library) (bool, error) {
				before := library.Entries
				changed, err := backup.Restore(library, replace)
				if err == nil {
					summary = restoreSummary(before, library.Entries, changed)
				}
				return changed, err
			}
			if dryRun {
				library, err := store.Load(path)
				if err != nil {
					return err
				}
				if _, err := change(&library); err != nil {
					return err
				}
			} else if err := store.Update(path, change); err != nil {
				return err
			}
			label := "Restore complete"
			if dryRun {
				label = "Dry run"
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s (%s) · %s\n", label, strings.Join(backup.Types, ", "), summary)
			return err
		},
	}
	addBackupTypeFlag(command, &types)
	command.Flags().BoolVar(&replace, "replace", false, "replace entries in the selected scope, removing entries absent from the backup")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "validate and report changes without writing the library")
	return command
}

func addBackupTypeFlag(command *cobra.Command, types *[]string) {
	command.Flags().StringSliceVar(types, "type", nil, "entry types (cmd, partial, snippet, note, alias); repeat or separate with commas")
	command.RegisterFlagCompletionFunc("type", completeEntryTypes)
}

func backupTypes(cmd *cobra.Command, values []string) ([]string, error) {
	if len(values) == 0 && cmd.Flags().Changed("type") {
		return nil, fmt.Errorf("--type needs at least one entry type")
	}
	var types []string
	for _, kind := range values {
		kind = strings.TrimSpace(kind)
		if !store.ValidType(kind) {
			return nil, fmt.Errorf("unknown entry type %q", kind)
		}
		if !slices.Contains(types, kind) {
			types = append(types, kind)
		}
	}
	return types, nil
}

func restoreSummary(before, after []store.Entry, changed bool) string {
	if !changed {
		return "no changes"
	}
	previous := make(map[string]store.Entry, len(before))
	for _, entry := range before {
		previous[entry.Name] = entry
	}
	var added, updated int
	for _, entry := range after {
		if old, found := previous[entry.Name]; !found {
			added++
		} else if !old.Equal(entry) {
			updated++
		}
		delete(previous, entry.Name)
	}
	if added+updated+len(previous) == 0 {
		return "entry order changed"
	}
	return fmt.Sprintf("%d added, %d updated, %d removed", added, updated, len(previous))
}
