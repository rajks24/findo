package cmd

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/rajks24/findo/internal/shell"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

//go:embed init.zsh
var zshIntegration string

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use: "init <shell>", Short: "Print the zsh integration", ValidArgs: []string{"zsh"},
		Example: `  eval "$(findo init zsh)"`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageError(cmd, "missing shell. Use zsh for prompt integration.")
			}
			if len(args) != 1 || args[0] != "zsh" {
				return usageError(cmd, "prompt integration expects zsh. For tab completions, use findo completion.")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := io.WriteString(cmd.OutOrStdout(), zshIntegration)
			return err
		},
	}
}

func exportAliasesCmd() *cobra.Command {
	var withOrigin bool
	command := &cobra.Command{
		Use: "_aliases", Hidden: true, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			library, err := readLibrary()
			if err != nil {
				return err
			}
			output := bufio.NewWriter(cmd.OutOrStdout())
			for _, entry := range library.Entries {
				if entry.Type == "alias" {
					if _, err := fmt.Fprintf(output, "%s\x00%s\x00", entry.Name, shell.NormalizeLineEndings(entry.Command)); err != nil {
						return err
					}
					if withOrigin {
						if _, err := output.WriteString(entry.AliasOrigin + "\x00"); err != nil {
							return err
						}
					}
				}
			}
			// An empty name marks a complete snapshot for the shell.
			if err := output.WriteByte(0); err != nil {
				return err
			}
			return output.Flush()
		},
	}
	command.Flags().BoolVar(&withOrigin, "with-origin", false, "include saved alias origins")
	return command
}

func importAliasesCmd() *cobra.Command {
	return &cobra.Command{
		Use: "import-aliases", Short: "Import regular aliases from the current zsh session", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			input := cmd.InOrStdin()
			if file, ok := input.(*os.File); ok {
				if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
					return errors.New("load findo init zsh and run findo import-aliases from zsh")
				}
			}
			aliases, err := readShellAliasSnapshot(input)
			if err == io.EOF {
				return errors.New("load findo init zsh and run findo import-aliases from zsh")
			}
			if err != nil {
				return err
			}
			var imported int
			var conflicts []string
			err = updateLibrary(func(library *store.Library) (bool, error) {
				indices := make(map[string]int, len(library.Entries))
				for i, entry := range library.Entries {
					indices[entry.Name] = i
				}
				for _, entry := range aliases {
					if index, exists := indices[entry.Name]; exists {
						stored := library.Entries[index]
						if stored.Type != "alias" || shell.NormalizeLineEndings(stored.Command) != shell.NormalizeLineEndings(entry.Command) {
							conflicts = append(conflicts, entry.Name)
						}
						continue
					}
					indices[entry.Name] = len(library.Entries)
					entry.AliasOrigin = store.AliasImportedFromZsh
					library.Add(entry)
					imported++
				}
				return imported > 0, nil
			})
			if err != nil {
				return err
			}
			slices.Sort(conflicts)
			for _, name := range conflicts {
				fmt.Fprintf(cmd.ErrOrStderr(), "Skipped %q because the library already uses that name\n", name)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Imported %d aliases\n", imported)
			return err
		},
	}
}

// A nil slice means no shell snapshot was supplied. An empty slice is a
// complete snapshot from a shell with no externally managed regular aliases.
func currentShellAliases() ([]store.Entry, error) {
	if os.Getenv("FINDO_ALIAS_SNAPSHOT") != "1" {
		return nil, nil
	}
	input := os.NewFile(3, "findo shell aliases")
	defer input.Close()
	return readShellAliasSnapshot(input)
}

func readShellAliasSnapshot(input io.Reader) ([]store.Entry, error) {
	reader := bufio.NewReader(input)
	aliases := []store.Entry{}
	for {
		name, err := reader.ReadString(0)
		if err == io.EOF && name == "" && len(aliases) == 0 {
			return nil, io.EOF
		}
		if err != nil {
			return nil, fmt.Errorf("read zsh alias name: %w", err)
		}
		if name == "\x00" {
			return aliases, nil
		}
		value, err := reader.ReadString(0)
		if err != nil {
			return nil, fmt.Errorf("read zsh alias expansion: %w", err)
		}
		aliases = append(aliases, store.Entry{Type: "alias", Name: strings.TrimSuffix(name, "\x00"), Command: strings.TrimSuffix(value, "\x00")})
	}
}

func aliasesCmd() *cobra.Command {
	return &cobra.Command{
		Use: "aliases", Short: "List saved aliases and aliases defined by the current zsh session", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			external, err := currentShellAliases()
			if err != nil {
				return err
			}
			library, err := readLibrary()
			if err != nil {
				return err
			}
			if external == nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "Open an integrated zsh session to include its shell aliases.")
			}
			output := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(output, "NAME\tSOURCE\tEXPANSION")
			for _, entry := range external {
				fmt.Fprintf(output, "%s\tzsh session\t%s\n", pickerText(entry.Name), pickerText(entry.Command))
			}
			for _, entry := range library.Entries {
				if entry.Type == "alias" {
					fmt.Fprintf(output, "%s\t%s\t%s\n", pickerText(entry.Name), entry.AliasSourceLabel(), pickerText(entry.Command))
				}
			}
			return output.Flush()
		},
	}
}
