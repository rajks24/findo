package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/rajks24/findo/internal/config"
	"github.com/rajks24/findo/internal/location"
	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func configCmd() *cobra.Command {
	settings := config.Defaults()
	var showPath, showPaths bool
	var locations location.Defaults
	command := &cobra.Command{
		Use: "config", Short: "Show or change findo settings", Args: cobra.NoArgs,
		Example: "  findo config\n  findo config --paths\n  findo config --library-path \"$HOME/findo/commands.toml\"\n  findo config --preferences-path \"$HOME/findo/config.toml\"\n  findo config --sort newest --start-tab pinned",
		RunE: func(cmd *cobra.Command, _ []string) error {
			flags := cmd.Flags()
			change := flags.Changed("sort") || flags.Changed("pinned-first") || flags.Changed("start-tab") ||
				flags.Changed("backup-dir") || flags.Changed("history-height") || flags.Changed("confirm-prompt")
			changeLocations := flags.Changed("library-path") || flags.Changed("preferences-path")
			if (showPath || showPaths) && (change || changeLocations || (showPath && showPaths)) {
				return fmt.Errorf("use --path or --paths separately from other flags")
			}
			if changeLocations {
				if change {
					return fmt.Errorf("set library and preferences paths separately from other settings")
				}
				if err := config.UpdateLocations(func(current *location.Defaults) {
					if flags.Changed("library-path") {
						current.Library = locations.Library
					}
					if flags.Changed("preferences-path") {
						current.Preferences = locations.Preferences
					}
				}); err != nil {
					return err
				}
				fmt.Fprintln(cmd.ErrOrStderr(), config.LocationNotice)
			}
			path, err := config.Path()
			if err != nil {
				return err
			}
			if showPath {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), path)
				return err
			}
			var effective config.Settings
			if change {
				if flags.Changed("backup-dir") {
					if err := config.CheckBackupDirectory(settings.BackupDir); err != nil {
						return err
					}
				}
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
			if flags.Changed("backup-dir") {
				fmt.Fprintln(cmd.ErrOrStderr(), "Existing backups stay in their previous folder.")
			}
			if showPaths || changeLocations {
				return printConfigPaths(cmd, path, effective, "")
			}
			if err := config.Encode(cmd.OutOrStdout(), effective); err != nil {
				return err
			}
			return printConfigPaths(cmd, path, effective, "# ")
		},
	}
	command.Flags().BoolVar(&showPath, "path", false, "print the settings file path")
	command.Flags().BoolVar(&showPaths, "paths", false, "show the active library, preferences, and backup paths")
	command.Flags().StringVar(&locations.Library, "library-path", "", "set the default library file (empty resets it, FINDO_FILE takes precedence)")
	command.Flags().StringVar(&locations.Preferences, "preferences-path", "", "set the default preferences file (empty resets it, FINDO_CONFIG takes precedence)")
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

func printConfigPaths(cmd *cobra.Command, configPath string, settings config.Settings, prefix string) error {
	library, err := store.Path()
	if err != nil {
		return err
	}
	for _, row := range [][3]string{
		{"Library", library, "FINDO_FILE"},
		{"Preferences", configPath, "FINDO_CONFIG"},
		{"Backups", settings.BackupDirectory(library), ""},
	} {
		source := ""
		if row[2] != "" && os.Getenv(row[2]) != "" {
			source = " (" + row[2] + " override)"
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s%s %q%s\n", prefix, row[0], row[1], source); err != nil {
			return err
		}
	}
	return nil
}
