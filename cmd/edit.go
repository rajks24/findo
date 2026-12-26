package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func editCmd() *cobra.Command {
	return &cobra.Command{
		Use: "edit <name-or-number>", Short: "Edit a saved entry in your editor", Example: "  findo edit status\n  findo edit 2",
		Args: requireEntryRef, ValidArgsFunction: completeEntryNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			entry, err := findEntry(args[0])
			if err != nil {
				return err
			}
			return editEntry(cmd, entry)
		},
	}
}

func editEntry(cmd *cobra.Command, original store.Entry) error {
	dir, err := os.MkdirTemp("", "findo-edit-*")
	if err != nil {
		return err
	}
	keepDraft := false
	defer func() {
		if !keepDraft {
			os.RemoveAll(dir)
		}
	}()
	path := filepath.Join(dir, "entry.toml")
	if err := writeEntryDraft(path, original); err != nil {
		return err
	}

	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	input, output, stderr := cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	terminalInput, inputOK := input.(*os.File)
	terminalError, errorOK := stderr.(*os.File)
	interactive := inputOK && errorOK && term.IsTerminal(terminalInput.Fd()) && term.IsTerminal(terminalError.Fd())
	reader := bufio.NewReader(input)

	reject := func(err error) error {
		if _, statErr := os.Stat(path); statErr == nil {
			keepDraft = true
			return fmt.Errorf("edit not saved: %w\nDraft kept at %q", err, path)
		}
		return fmt.Errorf("edit not saved: %w", err)
	}
	for {
		process := exec.CommandContext(cmd.Context(), "/bin/sh", "-c", `exec `+editor+` "$1"`, "findo edit", path)
		process.Stdin, process.Stdout, process.Stderr = input, output, stderr
		if err := process.Run(); err != nil {
			if keepDraft {
				return reject(fmt.Errorf("editor: %w", err))
			}
			return fmt.Errorf("editor: %w", err)
		}

		edited, err := readEntryDraft(path)
		if err == nil {
			var nameTaken bool
			err = updateLibrary(func(library *store.Library) (bool, error) {
				index := library.Index(original.Name)
				if index < 0 || !library.Entries[index].Equal(original) {
					return false, fmt.Errorf("entry %q changed while you were editing it", original.Name)
				}
				if other := library.Index(edited.Name); other >= 0 && other != index {
					nameTaken = true
					return false, fmt.Errorf("entry name %q is already in use", edited.Name)
				}
				return library.Replace(index, edited), nil
			})
			if err == nil {
				keepDraft = false
				return nil
			}
			if !nameTaken {
				return reject(err)
			}
		}
		if !interactive {
			return reject(err)
		}
		answer, readErr := ask(stderr, reader, fmt.Sprintf("Draft rejected. %v\nReopen the draft to fix it? [y/N] ", err))
		answer = strings.TrimSpace(answer)
		if readErr != nil || (!strings.EqualFold(answer, "y") && !strings.EqualFold(answer, "yes")) {
			return reject(errors.New("draft needs corrections"))
		}
		keepDraft = true
	}
}

func writeEntryDraft(path string, entry store.Entry) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	const guide = `# Keep one [[entries]] block. findo checks the draft when you exit the editor.
# Keep name, type, and command as TOML strings.
# Type can be cmd, partial, snippet, note, or alias.
# Description is optional text. Tags are an array of strings.
# Confirm and pinned use TOML booleans (true or false).
# For commands, snippets, and aliases, confirm = true asks before findo run.
# findo manages the creation and modification timestamps.

`
	entry.CreatedAt, entry.ModifiedAt = time.Time{}, time.Time{}
	entry.AliasOrigin = ""
	if _, err = file.WriteString(guide); err == nil {
		err = store.EncodeEntry(file, entry)
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func readEntryDraft(path string) (store.Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return store.Entry{}, err
	}
	defer file.Close()
	return store.DecodeEntryDraft(file)
}
