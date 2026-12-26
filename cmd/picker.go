package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/rajks24/findo/internal/shell"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func entrySummary(number int, entry store.Entry) string {
	parts := []string{strconv.Itoa(number), entry.Name, "[" + entry.Type + "]"}
	if entry.Desc != "" {
		parts = append(parts, entry.Desc)
	}
	if len(entry.Tags) > 0 {
		parts = append(parts, "#"+strings.Join(entry.Tags, " #"))
	}
	parts = append(parts, entry.Command)
	return pickerText(strings.Join(parts, "  "))
}

func pickerText(text string) string {
	quoted := strconv.QuoteToGraphic(text)
	return quoted[1 : len(quoted)-1]
}

func searchCmd() *cobra.Command {
	var printOnly bool
	command := &cobra.Command{
		Use: "search [text]", Short: "Find and select an entry", Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return pick(cmd, args, printOnly)
		},
	}
	command.Flags().BoolVar(&printOnly, "print", false, "print the first fuzzy match without opening the picker")
	return command
}

func pick(cmd *cobra.Command, args []string, printOnly bool) error {
	library, err := readLibrary()
	if err != nil {
		return err
	}
	if len(library.Entries) == 0 {
		if printOnly {
			return nil
		}
		return errors.New("library is empty; save an entry with findo add")
	}
	index, err := selectEntry(cmd, library.Entries, strings.Join(args, " "), "findo> ", printOnly)
	if err != nil || index < 0 {
		return err
	}
	entry := library.Entries[index]
	if entry.Type == "note" && !printOnly {
		return fmt.Errorf("%q is a note. Use findo ui to read it or findo copy to copy it", entry.Name)
	}
	text, err := resolve(entry, printOnly)
	if err != nil {
		return err
	}
	if entry.Type != "note" {
		text = shell.NormalizeLineEndings(text)
	}
	return writeSelection(cmd, text, entry.Type == "snippet" && !printOnly)
}

func writeSelection(cmd *cobra.Command, text string, snippet bool) error {
	if snippet && os.Getenv("FINDO_ZSH_PICK") == "1" {
		// A leading NUL marks a snippet on the private zsh selection channel.
		// Entry validation excludes NUL from the content itself.
		text = "\x00" + text
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), text)
	return err
}

func selectEntry(cmd *cobra.Command, entries []store.Entry, query, prompt string, filter bool) (int, error) {
	labels := make([]string, 0, len(entries))
	for i, entry := range entries {
		labels = append(labels, entrySummary(i+1, entry))
	}
	output, err := pickCandidates(cmd, labels, query, prompt, filter)
	if err != nil || output == "" {
		return -1, err
	}
	return candidateIndex(output, len(labels))
}

func pickCandidates(cmd *cobra.Command, labels []string, query, prompt string, filter bool, options ...string) (string, error) {
	flags := []string{"--delimiter=\t", "--with-nth=2..", "--no-multi"}
	flags = append(flags, options...)
	if filter {
		flags = append(flags, "--filter="+query)
	} else {
		flags = append(flags, "--query="+query, "--prompt="+prompt)
	}
	fzf := exec.CommandContext(cmd.Context(), "fzf", flags...)
	if errors.Is(fzf.Err, exec.ErrNotFound) {
		return "", errors.New("fzf is required for the picker. Install it and put it on PATH")
	}
	// Keep the selection protocol independent of options such as --print-query or --expect.
	fzf.Env = pickerEnvironment()
	var candidates strings.Builder
	for i, label := range labels {
		fmt.Fprintf(&candidates, "%d\t%s\n", i, label)
	}
	fzf.Stdin, fzf.Stderr = strings.NewReader(candidates.String()), cmd.ErrOrStderr()
	output, err := fzf.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
			return "", nil
		}
		return "", fmt.Errorf("fzf: %w", err)
	}
	return string(output), nil
}

func candidateIndex(output string, count int) (int, error) {
	first, _, _ := strings.Cut(output, "\n")
	index, _, _ := strings.Cut(first, "\t")
	i, err := strconv.Atoi(index)
	if err != nil || i < 0 || i >= count {
		return -1, errors.New("fzf returned an invalid selection")
	}
	return i, nil
}

func pickerEnvironment() []string {
	return append(os.Environ(), "FZF_DEFAULT_OPTS=", "FZF_DEFAULT_OPTS_FILE=")
}
