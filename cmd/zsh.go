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
	return &cobra.Command{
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
				}
			}
			// An empty name marks a complete snapshot for the shell.
			if err := output.WriteByte(0); err != nil {
				return err
			}
			return output.Flush()
		},
	}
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
			reader := bufio.NewReader(input)
			var aliases []store.Entry
			for {
				name, err := reader.ReadString(0)
				if errors.Is(err, io.EOF) && name == "" && len(aliases) == 0 {
					return errors.New("load findo init zsh and run findo import-aliases from zsh")
				}
				if err != nil {
					return fmt.Errorf("read alias name: %w", err)
				}
				if name == "\x00" {
					break
				}
				value, err := reader.ReadString(0)
				if err != nil {
					return fmt.Errorf("read alias value: %w", err)
				}
				aliases = append(aliases, store.Entry{Type: "alias", Name: strings.TrimSuffix(name, "\x00"), Command: strings.TrimSuffix(value, "\x00")})
			}
			var imported int
			var conflicts []string
			err := updateLibrary(func(library *store.Library) (bool, error) {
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
