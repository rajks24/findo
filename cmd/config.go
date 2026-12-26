package cmd

import (
	"fmt"
	"strings"

	"github.com/rajks24/findo/internal/config"
	"github.com/spf13/cobra"
)

func configCmd() *cobra.Command {
	settings := config.Defaults()
	var showPath bool
	command := &cobra.Command{
		Use: "config", Short: "Show or change findo settings", Args: cobra.NoArgs,
		Example: "  findo config\n  findo config --sort newest --start-tab pinned\n  findo config --pinned-first=true\n  findo config --path",
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path()
			if err != nil {
				return err
			}
			flags := cmd.Flags()
			change := flags.Changed("sort") || flags.Changed("pinned-first") || flags.Changed("start-tab") ||
				flags.Changed("backup-dir") || flags.Changed("history-height") || flags.Changed("confirm-prompt")
			if showPath {
				if change {
					return fmt.Errorf("--path cannot be combined with setting flags")
				}
				_, err := fmt.Fprintln(cmd.OutOrStdout(), path)
				return err
			}
			var effective config.Settings
			if change {
				effective, err = config.Update(path, func(current *config.Settings) {
					if flags.Changed("sort") {
						current.Sort = settings.Sort
					}
					if flags.Changed("pinned-first") {
						current.PinnedFirst = settings.PinnedFirst
					}
					if flags.Changed("start-tab") {
						current.StartTab = settings.StartTab
					}
					if flags.Changed("backup-dir") {
						current.BackupDir = settings.BackupDir
					}
					if flags.Changed("history-height") {
						current.HistoryHeight = settings.HistoryHeight
					}
					if flags.Changed("confirm-prompt") {
						current.ConfirmPrompt = settings.ConfirmPrompt
					}
				})
			} else {
				effective, err = config.Load(path)
			}
			if err != nil {
				return err
			}
			return config.Encode(cmd.OutOrStdout(), effective)
		},
	}
	command.Flags().BoolVar(&showPath, "path", false, "print the settings file path")
	command.Flags().StringVar(&settings.Sort, "sort", settings.Sort, "default entry order ("+strings.Join(config.SortOrders, ", ")+")")
	command.Flags().BoolVar(&settings.PinnedFirst, "pinned-first", settings.PinnedFirst, "show pinned entries first in the All tab")
	command.Flags().StringVar(&settings.StartTab, "start-tab", settings.StartTab, "initial workbench tab ("+strings.Join(config.StartTabs, ", ")+")")
	command.Flags().StringVar(&settings.BackupDir, "backup-dir", "", "absolute backup folder path (empty uses backups/ beside the library)")
	command.Flags().StringVar(&settings.HistoryHeight, "history-height", settings.HistoryHeight, "history picker window ("+strings.Join(config.HistoryHeights, ", ")+")")
	command.Flags().BoolVar(&settings.ConfirmPrompt, "confirm-prompt", settings.ConfirmPrompt, "ask before the Workbench sends an entry to the shell prompt")
	command.RegisterFlagCompletionFunc("history-height", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return config.HistoryHeights, cobra.ShellCompDirectiveNoFileComp
	})
	return command
}
