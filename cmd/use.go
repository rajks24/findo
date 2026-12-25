package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/rajks24/findo/internal/shell"
	"github.com/rajks24/findo/internal/snippet"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func resolve(entry store.Entry, defaultsOnly bool) (string, error) {
	if entry.Type != "snippet" {
		return entry.Command, nil
	}
	parameters := snippet.Parameters(entry.Command)
	if len(parameters) == 0 {
		return entry.Command, nil
	}
	var tty *os.File
	var reader *bufio.Reader
	if !defaultsOnly {
		var err error
		tty, err = os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return "", errors.New("snippet needs a terminal to ask for values. Use --print to apply defaults")
		}
		defer tty.Close()
		reader = bufio.NewReader(tty)
	}
	values := make(map[string]string, len(parameters))
	for _, parameter := range parameters {
		value := parameter.Default
		if !defaultsOnly {
			label := parameter.Name
			if parameter.HasDefault {
				label += " [" + value + "]"
			}
			answer, err := ask(tty, reader, label+": ")
			if err != nil {
				return "", err
			}
			if answer != "" {
				value = answer
			}
		}
		if value == "" && !parameter.HasDefault {
			return "", fmt.Errorf("placeholder <%s> needs a value. Use an interactive terminal to supply it", parameter.Name)
		}
		values[parameter.Name] = value
	}
	return snippet.Render(entry.Command, values), nil
}

func copyText(text string) error {
	if clipboard.Unsupported {
		return errors.New("clipboard is unavailable. Use findo copy --print to output the text")
	}
	return clipboard.WriteAll(text)
}

func shellProcess(ctx context.Context, text string) *exec.Cmd {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	return exec.CommandContext(ctx, shell, "-c", text)
}

func ask(tty io.Writer, reader *bufio.Reader, prompt string) (string, error) {
	if _, err := fmt.Fprint(tty, prompt); err != nil {
		return "", err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read terminal input: %w", err)
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

func useCmd(verb string) *cobra.Command {
	var printOnly, confirm bool
	short := "Run a saved entry or finish a partial at your prompt"
	if verb == "copy" {
		short = "Copy a saved entry to the clipboard"
	}
	command := &cobra.Command{
		Use: verb + " <name-or-number>", Short: short, Example: "  findo " + verb + " status\n  findo " + verb + " 2",
		Args: requireEntryRef, ValidArgsFunction: completeEntryNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			entry, err := findEntry(args[0])
			if err != nil {
				return err
			}
			if verb == "run" && !printOnly {
				switch entry.Type {
				case "partial":
					return insertPartial(entry.Command)
				case "note":
					return fmt.Errorf("%q is a note. Use findo show or findo copy to read it", entry.Name)
				}
			}
			text, err := resolve(entry, printOnly)
			if err != nil {
				return err
			}
			if verb == "run" && entry.Type != "note" {
				text = shell.NormalizeLineEndings(text)
			}
			if printOnly {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), text)
				return err
			}
			if verb == "copy" {
				return copyText(text)
			}
			if confirm || entry.Confirm {
				tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
				if err != nil {
					return errors.New("run requires a terminal to confirm this command")
				}
				defer tty.Close()
				answer, err := ask(tty, bufio.NewReader(tty), text+"\nRun this command? [y/N] ")
				if err != nil {
					return err
				}
				answer = strings.ToLower(strings.TrimSpace(answer))
				if answer != "y" && answer != "yes" {
					return nil
				}
			}
			process := shellProcess(cmd.Context(), text)
			process.Stdin, process.Stdout, process.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
			return process.Run()
		},
	}
	command.Flags().BoolVar(&printOnly, "print", false, "print the entry with snippet defaults")
	if verb == "run" {
		command.Flags().BoolVar(&confirm, "confirm", false, "ask for confirmation before execution")
	}
	return command
}

func insertPartial(text string) error {
	if os.Getenv("FINDO_PARTIAL_PROMPT") != "1" {
		return errors.New(`load the zsh integration to finish this partial at your prompt.

  eval "$(command findo init zsh)"

Then retry findo run, or use findo run --print <name-or-number> to print the partial.`)
	}
	// The zsh wrapper leaves stdout connected to the terminal and reads
	// prompt text separately from descriptor 3.
	prompt := os.NewFile(3, "findo prompt")
	defer prompt.Close()
	_, err := fmt.Fprintln(prompt, shell.NormalizeLineEndings(text))
	return err
}
