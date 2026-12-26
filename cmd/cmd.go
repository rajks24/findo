package cmd

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func New() *cobra.Command {
	var printOnly bool
	root := &cobra.Command{
		Use:          "findo",
		Short:        "Save it once, find it fast.",
		Long:         "A terminal command manager to save, search and use your commands, snippets, notes and aliases.",
		Example:      "  findo ui\n  findo --print git status",
		SilenceUsage: true,
		Args: func(cmd *cobra.Command, args []string) error {
			if printOnly {
				return nil
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if printOnly {
				return pick(cmd, args, true)
			}
			return cmd.Help()
		},
	}
	root.Flags().BoolVar(&printOnly, "print", false, "print the first fuzzy match without opening the picker")
	root.AddCommand(addCmd(), historyCmd(), searchCmd(), uiCmd(), configCmd(), backupCmd(), restoreCmd(), useCmd("run"), useCmd("copy"), listCmd(), showCmd(), editCmd(), removeCmd(), initCmd(), aliasesCmd(), importAliasesCmd(), exportAliasesCmd())
	return root
}

func readLibrary() (store.Library, error) {
	path, err := store.Path()
	if err != nil {
		return store.Library{}, err
	}
	return store.Load(path)
}

func updateLibrary(change func(*store.Library) (bool, error)) error {
	path, err := store.Path()
	if err != nil {
		return err
	}
	return store.Update(path, change)
}

func findEntry(ref string) (store.Entry, error) {
	library, err := readLibrary()
	if err != nil {
		return store.Entry{}, err
	}
	index, err := entryIndex(library, ref)
	if err != nil {
		return store.Entry{}, err
	}
	return library.Entries[index], nil
}

func entryIndex(library store.Library, ref string) (int, error) {
	if index := library.Index(ref); index >= 0 {
		return index, nil
	}
	digits := strings.TrimPrefix(ref, "#")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return -1, fmt.Errorf("entry %q not found", ref)
	}
	number, err := strconv.Atoi(digits)
	if err != nil || number < 1 || number > len(library.Entries) {
		if len(library.Entries) == 0 {
			return -1, errors.New("library has no saved entries")
		}
		return -1, fmt.Errorf("entry number %q is out of range. Use a number from 1 to %d as shown by findo list", ref, len(library.Entries))
	}
	return number - 1, nil
}

func usageError(cmd *cobra.Command, message string) error {
	return fmt.Errorf("%s\n\nUsage:\n  %s\n\nExample:\n%s", message, cmd.UseLine(), cmd.Example)
}

func requireEntryRef(cmd *cobra.Command, args []string) error {
	switch {
	case len(args) == 0 || args[0] == "":
		return usageError(cmd, `missing saved entry name or number. Run "findo list" to see your entries.`)
	case len(args) > 1:
		return usageError(cmd, "expected one entry name or number. Quote a name that contains spaces.")
	}
	return nil
}

var nonNameChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func addCmd() *cobra.Command {
	entry := store.Entry{}
	var last bool
	command := &cobra.Command{
		Use:   "add [content]",
		Short: "Save a command, partial, snippet, note, or alias",
		RunE: func(cmd *cobra.Command, args []string) error {
			switch {
			case last && len(args) != 0:
				return usageError(cmd, "provide a command or use --last")
			case len(args) > 1:
				return usageError(cmd, "quote the command so findo receives it as one argument")
			case last:
				previous, integrationLoaded := os.LookupEnv("FINDO_LAST_COMMAND")
				if !integrationLoaded {
					return errors.New(`--last needs the findo integration in your current zsh session.

Run this in zsh:
  eval "$(command findo init zsh)"

Then run the command you want to save, followed by:
  findo add --last --name previous

For other shells, pass the command directly to findo add.`)
				}
				entry.Command = previous
				if entry.Command == "" {
					return errors.New("no previous command is available in zsh history. Run the command you want to save without a leading space, then retry findo add --last")
				}
			case len(args) == 1:
				entry.Command = args[0]
			default:
				return usageError(cmd, "missing command. Provide a quoted command or use --last")
			}
			if entry.Type == "alias" && entry.Name == "" {
				return errors.New("use --name to name the alias")
			}
			return saveEntry(cmd, entry)
		},
	}
	addMetadataFlags(command, &entry, "unique entry name (required for aliases)")
	command.Flags().StringVar(&entry.Type, "type", "cmd", "entry type (cmd, partial, snippet, note, alias)")
	command.RegisterFlagCompletionFunc("type", completeEntryTypes)
	command.Flags().BoolVar(&entry.Confirm, "confirm", false, "ask before running a cmd, snippet, or alias with findo run")
	command.Flags().BoolVarP(&last, "last", "l", false, "save the previous command from your zsh history")
	configureAddHelp(command, &entry)
	return command
}

func addMetadataFlags(command *cobra.Command, entry *store.Entry, nameHelp string) {
	command.Flags().StringVarP(&entry.Name, "name", "n", "", nameHelp)
	command.Flags().StringVarP(&entry.Desc, "desc", "d", "", "searchable description")
	command.Flags().StringSliceVarP(&entry.Tags, "tags", "t", nil, "comma-separated tags")
}

func saveEntry(cmd *cobra.Command, entry store.Entry) error {
	var tags []string
	for _, tag := range entry.Tags {
		tag = strings.TrimSpace(tag)
		if tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	entry.Tags = tags
	err := updateLibrary(func(library *store.Library) (bool, error) {
		if entry.Name == "" {
			base := "command"
			if fields := strings.Fields(entry.Command); len(fields) > 0 {
				if slug := strings.Trim(nonNameChars.ReplaceAllString(fields[0], "-"), "-"); slug != "" {
					base = slug
				}
			}
			entry.Name = base
			for suffix := 2; library.Index(entry.Name) >= 0; suffix++ {
				entry.Name = fmt.Sprintf("%s-%d", base, suffix)
			}
		} else if library.Index(entry.Name) >= 0 {
			return false, fmt.Errorf("entry %q already exists", entry.Name)
		}
		library.Add(entry)
		return true, nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Saved %q\n", entry.Name)
	return err
}

func listCmd() *cobra.Command {
	var tag, kind, order string
	command := &cobra.Command{
		Use: "list", Short: "List saved entries", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if kind != "" && !store.ValidType(kind) {
				return fmt.Errorf("unknown entry type %q", kind)
			}
			path, err := config.Path()
			if err != nil {
				return err
			}
			settings, err := config.Load(path)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("sort") {
				settings.Sort = order
				if err := settings.Validate(); err != nil {
					return err
				}
			}
			library, err := readLibrary()
			if err != nil {
				return err
			}
			var indexes []int
			for i, entry := range library.Entries {
				if (tag != "" && !slices.Contains(entry.Tags, tag)) || (kind != "" && entry.Type != kind) {
					continue
				}
				indexes = append(indexes, i)
			}
			config.Order(indexes, library.Entries, settings.Sort, false)
			for _, index := range indexes {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), entrySummary(index+1, library.Entries[index])); err != nil {
					return err
				}
			}
			return nil
		},
	}
	command.Flags().StringVar(&tag, "tag", "", "filter by tag")
	command.Flags().StringVar(&kind, "type", "", "filter by entry type")
	command.Flags().StringVar(&order, "sort", "", "override the configured order for this list ("+strings.Join(config.SortOrders, ", ")+")")
	command.RegisterFlagCompletionFunc("type", completeEntryTypes)
	return command
}

func showCmd() *cobra.Command {
	return &cobra.Command{
		Use: "show <name-or-number>", Short: "Show a saved entry as TOML", Example: "  findo show status\n  findo show 2",
		Args: requireEntryRef, ValidArgsFunction: completeEntryNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			entry, err := findEntry(args[0])
			if err != nil {
				return err
			}
			if !entry.CreatedAt.IsZero() {
				entry.CreatedAt = entry.CreatedAt.Local()
			}
			if !entry.ModifiedAt.IsZero() {
				entry.ModifiedAt = entry.ModifiedAt.Local()
			}
			return store.EncodeEntry(cmd.OutOrStdout(), entry)
		},
	}
}
