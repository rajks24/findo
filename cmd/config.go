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
			change := flags.Changed("sort") || flags.Changed("pinned-first") || flags.Changed("start-tab")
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
	return command
}
