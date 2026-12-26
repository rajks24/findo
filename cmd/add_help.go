package cmd

import (
	"fmt"
	"strings"

	"github.com/rajks24/findo/internal/store"
	"github.com/spf13/cobra"
)

type entryHelp struct {
	title, summary, details string
	examples                []string
}

var addTypeHelp = map[string]entryHelp{
	"cmd": {
		title: "Save a command", summary: "A complete shell command or script.",
		details: `Save shell text you can run as written. Use findo run <name> to execute it or
select it in the Workbench to review it at your prompt. Add --confirm to ask
before a CLI run.

Use -l or --last instead of content to save the previous recorded command from an
integrated zsh session.`,
		examples: []string{
			`findo add 'git status --short' --type cmd --name repo-status --tags git`,
			`findo add 'git log -5 --oneline' --type cmd --name recent-commits --confirm`,
			`findo add -l --name previous`,
		},
	},
	"partial": {
		title: "Save a partial command", summary: "An unfinished command to complete at your prompt.",
		details: `Save the text up to the point where you want to continue typing. With zsh
integration, findo run <name> puts it at your prompt with the cursor at the end.
Fill in the rest before pressing Enter. Use findo run --print <name> to print it
in any shell.`,
		examples: []string{
			`findo add 'git log --author=' --type partial --name author-log --tags git`,
			`findo add 'grep -n ' --type partial --name find-lines --desc 'Add a pattern and file'`,
		},
	},
	"snippet": {
		title: "Save a snippet", summary: "Reusable text or code with optional placeholders.",
		details: `Use <name> for a required value or <name=default> for a value you can accept
with Enter. findo prompts for values when you use or copy the snippet. Values
are inserted literally, so include any quoting required by your shell.`,
		examples: []string{
			`findo add 'git diff --stat <branch=main>...HEAD' --type snippet --name branch-review`,
			`findo add 'git log --author="<author>" -<count=5> --oneline' --type snippet --name author-summary`,
		},
	},
	"note": {
		title: "Save a note", summary: "Reference text, checklists, or Markdown.",
		details: `Save text to read in the Notes tab of findo ui. Use findo copy <name> to copy it
or findo show <name> to inspect the entry as TOML. Use the Workbench editor to
paste longer notes.`,
		examples: []string{
			`findo add 'Run the test suite before tagging.' --type note --name 'Release checklist' --tags release`,
			`findo add $'## Review\n- Check the diff\n- Run tests' --type note --name 'Review notes'`,
		},
	},
	"alias": {
		title: "Save an alias", summary: "A named shell shortcut for an expansion.",
		details: `Use --name for the alias and pass the expansion as the content. Enable findo
integration to type the alias directly at your zsh prompt.

  eval "$(findo init zsh)"

An alias you already defined in zsh takes precedence. Use findo show <name>
to inspect the saved expansion.`,
		examples: []string{
			`findo add 'git status --short' --type alias --name fstatus --tags git`,
			`findo add 'ls -lah' --type alias --name fls --desc 'List all files with details'`,
		},
	},
}

func configureAddHelp(command *cobra.Command, entry *store.Entry) {
	var description, examples []string
	for _, kind := range store.EntryTypes() {
		help := addTypeHelp[kind]
		description = append(description, fmt.Sprintf("  %-8s %s", kind, help.summary))
		examples = append(examples, help.examples[0])
	}
	examples = append(examples, addTypeHelp["cmd"].examples[2])
	command.Long = `Save one entry in your library. Quote the content so the shell passes it as a single argument.
The default type is cmd. Use --name to choose a unique name. Aliases require it.
Add --desc or --tags to make the entry easier to find.

Entry types
` + strings.Join(description, "\n") + `

For details and examples for one type, run findo add --type <type> --help.`
	command.Example = "  " + strings.Join(examples, "\n  ")

	defaultHelp := command.HelpFunc()
	command.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if !cmd.Flags().Changed("type") {
			defaultHelp(cmd, args)
			return
		}
		help, found := addTypeHelp[entry.Type]
		long, example := cmd.Long, cmd.Example
		defer func() { cmd.Long, cmd.Example = long, example }()
		if found {
			cmd.Long = help.title + " (" + entry.Type + ")\n\n" + help.details
			cmd.Example = "  " + strings.Join(help.examples, "\n  ")
		} else {
			cmd.Long = fmt.Sprintf("Unknown entry type %q. Choose one of %s.\n\n%s", entry.Type, strings.Join(store.EntryTypes(), ", "), long)
		}
		defaultHelp(cmd, args)
	})
}
