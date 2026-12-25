# Workbench guide

[README](../README.md) · [CLI reference](cli.md) · [Configuration and backups](configuration.md) · [Shell setup](shell-setup.md)

Run `findo ui` in an interactive terminal. Add a starting query with `findo ui '#git'`. The Workbench uses the same entries as the CLI and has its own search.

![The Snippets tab with a selected entry on the left and its content, tags, and timestamps on the right](images/workbench.png)

## Choose an entry type

| Tab | CLI type | What to save | Example |
| --- | --- | --- | --- |
| Commands | `cmd` | A shell command or script you can execute as written | `git status --short` |
| Partials | `partial` | The beginning of a command you’ll finish at your prompt | `git log --author=` |
| Snippets | `snippet` | Reusable code or text, optionally with placeholders | `git diff --stat <branch=main>...HEAD` |
| Notes | `note` | Reference material, Markdown notes, or checklists | Pull request checklist |
| Aliases | `alias` | A short name and its shell expansion | `gs` for `git status --short` |

**All** combines the five types. **Pinned** shows favorites from any type. The five type tabs show only their own entries and describe their purpose beneath the tab bar. On a wide terminal, the library appears on the left and details on the right. A narrow terminal shows one pane at a time.

The left-hand number is the entry’s position within its type. It starts at 1 and closes gaps after deletion. In All and Pinned, the type label distinguishes entries with the same number. The detail pane also shows **CLI #**, the library-wide number accepted by commands such as `findo show 3`. Both number sequences are based on saved library order. Filtering and sorting preserve the numbers displayed for each entry. Use names when you need references that survive deletion.

## Find entries in a large library

Use tabs for **what an entry is** and tags for **what it relates to**. For example, use `#k8s` on related commands, partials, and notes, then add a second tag such as `#deploy` where it helps.

| Goal | Workbench steps |
| --- | --- |
| Browse all Kubernetes entries | Open **All**, press **t**, and select `#k8s` |
| Find unfinished Kubernetes commands | Keep `#k8s` active and switch to **Partials** |
| Find rollback notes | Switch to **Notes**, press **/**, and search for `rollback` |
| See your favorite deployment entries | Open **Pinned** and select `#deploy` |

The tag picker shows counts for the current tab. Type part of a tag to find it, then press **Enter** to apply one active tag. Matching ignores case. Your tag stays selected as you switch tabs, even when a tab has no matches. Use **All tags** in the picker to clear it. Text search covers names, descriptions, tags, and content within the current filter.

The default order is newest first by creation time. Press **s** to change it. Search ranks results by relevance and uses the saved order for ties. See [sorting options](configuration.md#settings-and-sorting).

## Browse and read

| Shortcut | Action |
| --- | --- |
| **← / →**, **Tab / Shift+Tab** | Cycle through tabs |
| **↑ / ↓**, **k / j** | Move through entries |
| **Home / End** | Jump to the first or last entry when the library has focus |
| **/** or **Ctrl+F** | Search. Press **Enter** to keep the query or **Esc** to return to the previous query |
| **t** | Open the tag picker |
| **p** | Pin or unpin the selected entry |
| **v / h** | Focus the detail pane or return to the library |
| **f** | Open the selected entry in the full-screen reader |
| **n / e** | Open New or Edit |
| **y** | Copy the selected entry. Snippets prompt for values |
| **d**, then **y** | Review and confirm removal |
| **s / R / ? / q** | Settings, reload, keys, or quit |

In the reader or focused detail pane, **↑/↓** scroll by row, **Page Up/Page Down** scroll by page, and **Home/End** jump to the first or last page. The row counter includes wrapped lines. Press **Esc** to leave the reader. Notes support Markdown headings, lists, tables, and fenced code.

| On a compact Mac keyboard | Sends |
| --- | --- |
| **Fn/Globe + ↑** | Page Up |
| **Fn/Globe + ↓** | Page Down |
| **Fn/Globe + ←** | Home |
| **Fn/Globe + →** | End |

If your Mac uses the top row for system controls, hold **Fn/Globe** to send **F2**, **F3**, or **F4**. [Apple keyboard shortcuts](https://support.apple.com/en-us/102650)

## Create and edit

Press **n** for a new entry or **e** to edit the selection. When you start from a type tab, New preselects that type. The form shows contextual help for the focused field.

![The editor with the Content field selected and the shortcuts for moving, undoing, and pasting visible](images/editor.png)

| Shortcut | Action |
| --- | --- |
| **Tab / Shift+Tab** | Move between fields. **↑/↓** move between fields while outside Content |
| **← / →** in Type | Choose the entry type |
| **F3** in Tags | Reuse an existing tag from any type |
| **Space** in Confirm run | Toggle the entry’s CLI confirmation preference |
| **Ctrl+S / Esc** | Save or cancel the draft |
| **F2** | Preview the draft. Press **Esc** or **F2** to return to editing |

The name must be unique across types. Description is optional. Enter tags separated by commas. Notes and Partials omit Confirm run because their normal use is to read or finish their content.

### Edit long content

These shortcuts apply while **Content** has focus.

| Shortcut | Action |
| --- | --- |
| **↑ / ↓** | Move by visible row |
| **Page Up / Page Down** | Move by one editor page |
| **Home / End** | Jump to the start or end of the whole draft |
| **Ctrl+A / Ctrl+E** | Jump to the start or end of the current visible row |
| **Enter / Ctrl+T** | Insert a line break or literal tab |
| Terminal paste shortcut or **Ctrl+V** | Paste text |
| **F4** | Clear the whole draft |
| **Ctrl+Z / Ctrl+Y** | Undo or redo. A paste or clear is a single undo step |

The editor preserves tabs, line endings, blank lines, and trailing spaces in stored content. It wraps long lines for display. Syntax highlighting uses shell syntax by default, can recognize script shebangs, and can be set explicitly with a tag such as `lang:go`, `lang:python`, or `lang:yaml`.

## Choose Enter or Run

| Action | Result |
| --- | --- |
| **Enter** on a command, partial, snippet, or alias | Returns the text for review. With zsh integration it appears at your prompt. In other shells it prints after the Workbench closes |
| **Enter** on a note | Focuses or unfocuses the note detail pane. Use **f** for a full-screen view |
| **r** on a command, snippet, or alias | Always opens a run confirmation. Press **y** to execute or **Esc** to return |
| `findo run` on a command, snippet, or alias | Uses the stored Confirm run setting. With **On**, it asks before executing. With **Off**, it runs directly unless you pass `--confirm` |

With zsh integration, a partial lands at the end so you can finish it. Long or multiline snippets start with the cursor at the beginning for review. Confirmed TUI runs close the Workbench and leave command output in the terminal.
