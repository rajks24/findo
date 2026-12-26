package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

var historyDisplayEscapes = strings.NewReplacer(`\\`, `\`, `\"`, `"`)

const historyPositionCommand = `if [ "$FZF_MATCH_COUNT" = 0 ]; then
  printf '0/0'
else
  printf '%s/%s' "$FZF_POS" "$FZF_MATCH_COUNT"
fi
if [ "$FZF_MATCH_COUNT" != "$FZF_TOTAL_COUNT" ]; then
  printf ' · %s total' "$FZF_TOTAL_COUNT"
fi`

func historyCmd() *cobra.Command {
	entry := store.Entry{Type: "cmd"}
	command := &cobra.Command{
		Use:   "history [query]",
		Short: "Recall or save a command from zsh history",
		Long: "Browse recorded zsh commands in fzf. Press Enter to put the selected command on your editable shell prompt, then press Enter at the prompt to run it. " +
			"Press Ctrl+S to save it as a Command entry with any supplied metadata, or Esc to cancel. Requires findo zsh integration and fzf.",
		Args: cobra.ArbitraryArgs,
		Example: "  findo history\n" +
			"  findo history -n repo-status -d 'Check changed files' -t git,review\n" +
			"  findo history 'git status' --name repo-status --description 'Check changed files' --tags git,review",
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("FINDO_HISTORY_INPUT") != "1" {
				return errors.New("history needs the findo integration in an interactive zsh session. Run eval \"$(command findo init zsh)\" in zsh, then retry findo history")
			}
			history, err := readHistory(cmd.InOrStdin())
			if err != nil {
				return err
			}
			if len(history) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "No commands recorded in zsh history yet.")
				return err
			}
			path, err := config.Path()
			if err != nil {
				return err
			}
			settings, err := config.Load(path)
			if err != nil {
				return err
			}
			labels := make([]string, 0, len(history))
			options := historyPickerOptions(settings.HistoryHeight)
			infoCommand := historySupportsInfoCommand(cmd)
			if infoCommand {
				options = append(options, "--info-command="+historyPositionCommand)
			} else {
				options = append(options, "--info=hidden")
			}
			for i, text := range history {
				label := historyDisplayEscapes.Replace(pickerText(text))
				if !infoCommand {
					label = fmt.Sprintf("%d/%d  %s", i+1, len(history), label)
				}
				labels = append(labels, label)
			}
			output, err := pickCandidates(cmd, labels, strings.Join(args, " "), "Search › ", false, options...)
			if err != nil || output == "" {
				return err
			}
			key, choice, _ := strings.Cut(output, "\n")
			index, err := candidateIndex(choice, len(labels))
			if err != nil {
				return err
			}
			entry.Command = history[index]
			switch key {
			case "ctrl-s":
				return saveEntry(cmd, entry)
			case "", "enter":
				destination := cmd.OutOrStdout()
				if os.Getenv("FINDO_HISTORY_PROMPT") == "1" {
					prompt := os.NewFile(3, "findo history prompt")
					defer prompt.Close()
					destination = prompt
				}
				_, err := fmt.Fprintln(destination, entry.Command)
				return err
			default:
				return errors.New("fzf returned an invalid history action")
			}
		},
	}
	addMetadataFlags(command, &entry, "unique entry name")
	command.Flags().StringVar(&entry.Desc, "description", "", "alias for --desc")
	command.Flags().BoolVar(&entry.Confirm, "confirm", false, "ask before executing the saved command with findo run")
	return command
}

func historySupportsInfoCommand(cmd *cobra.Command) bool {
	fzf := exec.CommandContext(cmd.Context(), "fzf", "--help")
	fzf.Env = pickerEnvironment()
	help, err := fzf.Output()
	return err == nil && strings.Contains(string(help), "--info-command")
}

func historyPickerOptions(size string) []string {
	options := []string{
		"--border=rounded",
		"--padding=0,1",
		"--layout=default",
		"--info=inline",
		"--header-first",
		"--header=Command history  ·  ↑ Older  ↓ Newer  ·  Enter To prompt  ·  Ctrl+S Save  ·  Esc Cancel",
		"--expect=ctrl-s",
		"--pointer=▌",
		"--color=border:66,header:74,prompt:75:bold,pointer:215,info:245",
	}
	var height string
	switch size {
	case "quarter":
		height = "25%"
	case "three-quarter":
		height = "75%"
	case "full":
		return options
	default:
		height = "50%"
	}
	return append(options, "--height="+height, "--min-height=5")
}

func readHistory(input io.Reader) ([]string, error) {
	reader := bufio.NewReader(input)
	var history []string
	for {
		text, err := reader.ReadString(0)
		if errors.Is(err, io.EOF) && text == "" {
			return history, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read zsh history: %w", err)
		}
		text = strings.TrimSuffix(text, "\x00")
		if strings.TrimSpace(text) != "" {
			history = append(history, text)
		}
	}
}
