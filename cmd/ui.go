package cmd

import (
	"errors"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/rajks24/findo/internal/store"
	"github.com/rajks24/findo/internal/tui"
	"github.com/spf13/cobra"
)

func uiCmd() *cobra.Command {
	return &cobra.Command{
		Use: "ui [query]", Short: "Open the full-screen library and editor",
		Example: "  findo ui\n  findo ui '#git'",
		RunE: func(cmd *cobra.Command, args []string) error {
			input, inputOK := cmd.InOrStdin().(*os.File)
			output, outputOK := cmd.ErrOrStderr().(*os.File)
			if !inputOK || !outputOK || !term.IsTerminal(input.Fd()) || !term.IsTerminal(output.Fd()) {
				return errors.New("findo ui needs an interactive terminal. Use findo list or findo search --print in scripts")
			}
			path, err := store.Path()
			if err != nil {
				return err
			}
			aliases, err := currentShellAliases()
			if err != nil {
				return err
			}
			result, err := tui.Run(cmd.Context(), path, strings.Join(args, " "), input, output, copyText, aliases)
			if err != nil {
				return err
			}
			if result.Run {
				process := shellProcess(cmd.Context(), result.Text)
				// Keep stdout available for the zsh prompt integration.
				process.Stdin, process.Stdout, process.Stderr = cmd.InOrStdin(), cmd.ErrOrStderr(), cmd.ErrOrStderr()
				return process.Run()
			}
			if result.Text != "" {
				return writeSelection(cmd, result.Text, result.Snippet)
			}
			return nil
		},
	}
}
