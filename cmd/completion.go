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

func completeBackupTypes(_ *cobra.Command, args []string, word string) ([]string, cobra.ShellCompDirective) {
	start, prefix := "", word
	if comma := strings.LastIndexByte(word, ','); comma >= 0 {
		start, prefix = word[:comma+1], word[comma+1:]
	}
	used := make(map[string]bool)
	for _, kind := range strings.Split(strings.Join(args, ",")+","+start, ",") {
		used[strings.TrimSpace(kind)] = true
	}
	var candidates []string
	for _, kind := range store.EntryTypes() {
		if !used[kind] && strings.HasPrefix(kind, prefix) {
			candidates = append(candidates, start+kind)
		}
	}
	return candidates, cobra.ShellCompDirectiveNoFileComp
}
