package cmd

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

func completeEntryNames(_ *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	library, err := readLibrary()
	if err != nil {
		cobra.CompError(err.Error())
		return nil, cobra.ShellCompDirectiveError
	}
	var names []string
	for i, entry := range library.Entries {
		if strings.HasPrefix(entry.Name, prefix) && !strings.ContainsFunc(entry.Name, unicode.IsControl) {
			names = append(names, fmt.Sprintf("%s\t%d [%s]", entry.Name, i+1, entry.Type))
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func completeEntryTypes(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return store.EntryTypes(), cobra.ShellCompDirectiveNoFileComp
}
