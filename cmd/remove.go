package cmd

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "rm [name-or-number]",
		Short:             "Remove a saved entry by name, number, or picker",
		Example:           "  findo rm\n  findo rm status\n  findo rm 2",
		ValidArgsFunction: completeEntryNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return pickRemoval(cmd)
			}
			if err := requireEntryRef(cmd, args); err != nil {
				return err
			}
			return removeEntry(cmd, args[0], nil)
		},
	}
}

func pickRemoval(cmd *cobra.Command) error {
	library, err := readLibrary()
	if err != nil {
		return err
	}
	if len(library.Entries) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No saved entries to remove.")
		return err
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return usageError(cmd, `the removal picker needs an interactive terminal. Run "findo list", then pass a name or number to findo rm.`)
	}
	defer tty.Close()

	index, err := selectEntry(cmd, library.Entries, "", "Remove entry> ", false)
	if err != nil || index < 0 {
		return err
	}
	entry := library.Entries[index]
	answer, err := ask(tty, bufio.NewReader(tty), entrySummary(index+1, entry)+"\nRemove this entry? [y/N] ")
	if err != nil {
		return err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer != "y" && answer != "yes" {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "Removal canceled.")
		return err
	}
	return removeEntry(cmd, entry.Name, &entry)
}

func removeEntry(cmd *cobra.Command, ref string, selected *store.Entry) error {
	var name string
	err := updateLibrary(func(library *store.Library) (bool, error) {
		index, err := entryIndex(*library, ref)
		if selected != nil && (err != nil || !library.Entries[index].Equal(*selected)) {
			return false, fmt.Errorf("entry %q changed or was removed after selection. Run findo rm again", selected.Name)
		}
		if err != nil {
			return false, err
		}
		name = library.Entries[index].Name
		library.Entries = slices.Delete(library.Entries, index, index+1)
		return true, nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Removed %q\n", name)
	return err
}
