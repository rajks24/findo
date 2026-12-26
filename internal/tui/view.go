package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/rajks24/findo/internal/store"
)

const (
	ink      = "#EDF1EE"
	muted    = "#A3B2BA"
	rule     = "#526572"
	amber    = "#FFD083"
	mint     = "#8CE4BA"
	sky      = "#9BCFFF"
	lilac    = "#D7BBFF"
	rose     = "#FFAAA7"
	panel    = "#18252C"
	selected = "#28434A"
)

var lightForeground = map[string]string{
	ink: "#1B292F", muted: "#465B66", rule: "#657D8A", amber: "#895511",
	mint: "#146451", sky: "#245D94", lilac: "#634887", rose: "#9D363A",
}

func (m *model) tone(color, text string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: lightForeground[color], Dark: color}).Render(text)
}

func (m *model) bold(color, text string) string {
	return m.renderer.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: lightForeground[color], Dark: color}).Render(text)
}

func (m *model) block(color, background, text string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color(color)).Background(lipgloss.Color(background)).Bold(true).Render(text)
}

func safeText(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\t", "    ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return '�'
		}
		return r
	}, value)
}

func oneLine(value string) string { return strings.ReplaceAll(safeText(value), "\n", " ↵ ") }

func fit(text string, width int) string {
	return ansi.Truncate(text, max(0, width), "…")
}

func pad(text string, width int) string {
	text = fit(text, width)
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func ends(left, right string, width int) string {
	if ansi.StringWidth(right)+3 >= width {
		return fit(left, width)
	}
	return pad(left, width-ansi.StringWidth(right)-2) + "  " + right
}

func kindLabel(kind string) (string, string) {
	switch kind {
	case "cmd":
		return "Command", mint
	case "partial":
		return "Partial", amber
	case "snippet":
		return "Snippet", lilac
	case "note":
		return "Note", sky
	default:
		return "Alias", rose
	}
}

func (m *model) View() string {
	if m.width < 30 || m.height < 12 {
		return fit("Resize terminal · q quits", m.width)
	}
	width := m.width - 4
	pinned := 0
	for _, entry := range m.library.Entries {
		if entry.Pinned {
			pinned++
		}
	}
	brand := m.block("#19262B", amber, " findo ") + m.bold(ink, "  Workbench")
	summary := m.tone(muted, fmt.Sprintf("%d entries  ·  %d pinned", len(m.library.Entries), pinned))
	lines := []string{ends(brand, summary, width), ""}
	footer := m.footer(width)
	bodyHeight := m.height - len(lines) - len(footer)
	var body []string
	switch m.mode {
	case editMode:
		if m.form.preview {
			body = []string{m.bold(mint, "Content preview"), ""}
			body = append(body, m.previewWindow(m.draft(), width, max(1, bodyHeight-3), m.form.previewTop)...)
		} else if bodyHeight < m.form.headerRows()+2 {
			body = []string{m.bold(amber, "Resize the terminal to use the editor"), m.tone(muted, "Esc returns to the library")}
		} else {
			body = m.editorView(width)
		}
	case helpMode:
		body = m.helpView(width)
	case tagMode:
		body = m.tagView(width, bodyHeight)
	case shellAliasesMode:
		body = m.shellAliasesView(width, bodyHeight)
	case settingsMode:
		body = m.settingsView(width)
	case locationsMode:
		body = m.locationsView(width, bodyHeight)
	case readerMode:
		body = m.readerView(width, bodyHeight)
	case removeMode, runMode, insertMode, parameterMode:
		body = m.dialogView(width, bodyHeight)
	default:
		body = m.browseView(width, bodyHeight)
	}
	for i := 0; i < bodyHeight; i++ {
		if i < len(body) {
			lines = append(lines, body[i])
		} else {
			lines = append(lines, "")
		}
	}
	lines = append(lines, footer...)
	for i, line := range lines {
		lines[i] = "  " + fit(line, width)
	}
	return strings.Join(lines, "\n")
}

func (m *model) footer(width int) []string {
	status := m.tone(muted, oneLine(m.path))
	if m.mode == settingsMode {
		status = m.tone(muted, oneLine(m.configPath))
	}
	if m.status != "" {
		color := mint
		if m.failed {
			color = rose
		}
		status = m.tone(color, oneLine(m.status))
	}
	chip := func(key, label string) string { return m.bold(amber, key) + m.tone(ink, " "+label) }
	bar := func(items ...string) string { return strings.Join(items, "   ") }
	first, second := "", ""
	switch m.mode {
	case editMode:
		navigation := "↑/↓ or Tab"
		if width < 45 {
			navigation = "↑/↓"
		}
		if m.form.focus == bodyField {
			navigation = "Tab/⇧Tab"
		}
		first = bar(chip("Ctrl+S", "Save"), chip(navigation, "Fields"), chip("Esc", "Cancel"))
		if width >= 62 {
			first += "   " + chip("F2", "Preview")
		}
		if m.form.preview {
			first = bar(chip("F2 / Esc", "Return to editor"), chip("↑/↓", "Scroll"))
		}
	case helpMode:
		first = chip("Esc", "Back to library")
	case readerMode:
		first = bar(chip("↑/↓", "Line"), chip("Pg↑/↓", "Page"), chip("Esc", "Back"))
		jumps := bar(chip("Home", "Top"), chip("End", "Bottom"))
		if ansi.StringWidth(first)+3+ansi.StringWidth(jumps) <= width {
			first = bar(first, jumps)
		} else {
			second = jumps
		}
		if ansi.StringWidth(first) > width {
			first = bar(chip("↑/↓", "Scroll"), chip("Esc", "Back"))
		}
	case removeMode, runMode:
		first = bar(chip("y", "Confirm"), chip("Esc", "Cancel"), chip("Pg↑/↓", "Scroll"))
	case insertMode:
		sendKey, label := "Enter", "Send to prompt"
		if m.pending.Confirm {
			sendKey = "y"
		}
		if width < 34 {
			label = "Send"
		}
		first = bar(chip(sendKey, label), chip("Esc", "Cancel"))
		if ansi.StringWidth(first)+3+ansi.StringWidth("Pg↑/↓ Scroll") <= width {
			first = bar(first, chip("Pg↑/↓", "Scroll"))
		}
	case parameterMode:
		first = bar(chip("Enter", "Continue"), chip("Esc", "Cancel"))
	case searchMode:
		first = bar(chip("Enter", "Keep filter"), chip("Esc", "Cancel"), chip("↑/↓", "Select"))
	case tagMode:
		action := "Filter"
		if m.tags.adding {
			action = "Add"
		}
		first = bar(chip("Enter", action), chip("Esc", "Cancel"))
		second = chip("↑/↓", "Select")
	case shellAliasesMode:
		first = chip("Esc", "Back")
		if len(m.shellAliases) > 0 {
			first = bar(chip("Enter", "To prompt"), chip("Ctrl+S", "Override"), first)
			navigation := bar(chip("↑/↓", "Browse"), chip("Pg↑/↓", "Page"))
			if ansi.StringWidth(first)+3+ansi.StringWidth(navigation) <= width {
				first = bar(first, navigation)
			} else {
				second = navigation
			}
		}
	case settingsMode:
		change := chip("←/→", "Change")
		if m.settingsField == backupDirField {
			change = chip("Type", "Path")
		}
		first = bar(chip("↑/↓", "Select"), change, chip("Ctrl+S", "Save"), chip("F3", "Paths"), chip("Esc", "Cancel"))
		if ansi.StringWidth(first) > width {
			first = bar(chip("Ctrl+S", "Save"), chip("F3", "Paths"), chip("Esc", "Back"))
			second = bar(chip("↑/↓", "Select"), change)
		}
	case locationsMode:
		first = bar(chip("Ctrl+S", "Save"), chip("Esc", "Back"))
		if width >= 48 {
			first = bar(first, chip("Tab", "Fields"))
		}
	default:
		first = bar(chip("/", "Search"), chip("t", "Tags"), chip("s", "Settings"), chip("←/→ Tab", "Types"), chip("n", "New"), chip("?", "Keys"), chip("q", "Quit"))
		if ansi.StringWidth(first) > width {
			first = bar(chip("/", "Find"), chip("t", "Tags"), chip("s", "Settings"), chip("n", "New"), chip("?", "Keys"))
		}
		if entry, ok := m.current(); ok {
			enter := "Use"
			if m.settings.ConfirmPrompt {
				enter = "Review"
			}
			if entry.Type == "note" {
				enter = "Read"
			}
			second = bar(chip("Enter", enter), chip("f", "Expand"), chip("e", "Edit"), chip("y", "Copy"), chip("p", "Pin"), chip("d", "Remove"))
			if width < 43 {
				second = bar(chip("f", "Expand"), chip("e", "Edit"), chip("y", "Copy"), chip("d", "Remove"))
			}
			if store.RunnableType(entry.Type) {
				second += "   " + chip("r", "Run")
			}
		}
	}
	if second != "" && m.height > 13 {
		return []string{m.tone(rule, strings.Repeat("─", width)), status, first, second}
	}
	return []string{m.tone(rule, strings.Repeat("─", width)), status, first}
}

func (m *model) browseHeader(width, height int) []string {
	var tabs []string
	for i, category := range categories {
		label := " " + category.label + " "
		if i == m.category {
			tabs = append(tabs, m.block("#19262B", mint, label))
		} else {
			tabs = append(tabs, m.tone(muted, label))
		}
	}
	tabBar := strings.Join(tabs, " ")
	if ansi.StringWidth(tabBar) > width {
		tabBar = ends(tabs[m.category], m.tone(muted, "←/→ · Tab/⇧Tab"), width)
	}
	order := sortLabels[m.settings.Sort]
	if strings.TrimSpace(m.search.Value()) != "" {
		order = "Best match"
	}
	if order != "" && ansi.StringWidth(tabBar)+3+ansi.StringWidth(order) <= width {
		tabBar = ends(tabBar, m.tone(muted, order), width)
	}
	lines := []string{tabBar}
	spacious := height >= 12
	if spacious {
		lines = append(lines, "")
	}
	for _, line := range strings.Split(ansi.Wrap(categories[m.category].description, width, ""), "\n") {
		lines = append(lines, m.tone(muted, line))
	}
	if m.activeTag != "" {
		count := fmt.Sprintf("%d of %d entries", len(m.visible), m.tabTotal)
		lines = append(lines, ends(m.bold(sky, "#"+oneLine(m.activeTag)), m.tone(muted, count), width))
	}
	if m.mode == searchMode || strings.TrimSpace(m.search.Value()) != "" {
		if spacious {
			lines = append(lines, "")
		}
		input := strings.TrimRight(m.search.View(), " ")
		lines = append(lines, m.bold(sky, "/ ")+m.tone(rule, "[ ")+input+m.tone(rule, " ]"))
	}
	return append(lines, "")
}

func (m *model) browseView(width, height int) []string {
	lines := m.browseHeader(width, height)
	available := max(1, height-len(lines))
	if len(m.visible) == 0 {
		return append(lines, m.indexView(width, available)...)
	}
	if width < 78 {
		if m.details {
			return append(lines, m.detailView(width, available)...)
		}
		return append(lines, m.indexView(width, available)...)
	}
	leftWidth := min(46, width*38/100)
	rightWidth := width - leftWidth - 3
	left, right := m.indexView(leftWidth, available), m.detailView(rightWidth, available)
	for i := 0; i < available; i++ {
		var a, b string
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		lines = append(lines, pad(a, leftWidth)+m.tone(rule, " │ ")+fit(b, rightWidth))
	}
	return lines
}

func (m *model) indexView(width, height int) []string {
	color := mint
	if m.details {
		color = muted
	}
	label := fmt.Sprintf("%d shown", len(m.visible))
	if len(m.visible) > 0 {
		label = fmt.Sprintf("%d of %d", m.cursor+1, len(m.visible))
	}
	lines := []string{ends(m.bold(color, "LIBRARY"), m.tone(muted, label), width), m.tone(rule, strings.Repeat("─", width))}
	if len(m.visible) == 0 {
		category := categories[m.category]
		message := "No " + strings.ToLower(category.label) + " yet"
		hint := "Press n to add an entry"
		switch {
		case m.activeTag != "" && strings.TrimSpace(m.search.Value()) != "":
			message, hint = "No matching entries", "Change search or press t to change the tag"
		case m.activeTag != "":
			message, hint = "No entries with this tag", "Press t to choose another tag or All tags"
		case strings.TrimSpace(m.search.Value()) != "":
			message, hint = "No matching entries", "Try a different search"
		case category.kind == "*":
			message, hint = "No pinned entries", "Press p on an entry to pin it"
		case category.kind == "":
			message = "Your library is empty"
		}
		return append(lines, "", m.bold(ink, message), m.tone(muted, hint))
	}
	rowHeight := 2
	if height < 13 {
		rowHeight = 1
	}
	rows := max(1, (height-len(lines))/rowHeight)
	start := max(0, min(m.cursor-rows/2, len(m.visible)-rows))
	kind := categories[m.category].kind
	mixed := kind == "" || kind == "*"
	for row := start; row < min(len(m.visible), start+rows); row++ {
		index := m.visible[row]
		entry := m.library.Entries[index]
		marker := " "
		if row == m.cursor {
			marker = "▌"
		}
		pin := ""
		if entry.Pinned {
			pin = "◆ "
		}
		prefix := fmt.Sprintf("%s %3d  ", marker, m.typeNumbers[index])
		label, kindColor := kindLabel(entry.Type)
		badge := ""
		if mixed {
			if entry.Type == "cmd" {
				label = "Cmd"
			}
			badge = pad(label, 7) + " "
		}
		title := pin + oneLine(entry.Name)
		if row == m.cursor {
			lines = append(lines, m.block(ink, selected, pad(prefix+badge+title, width)))
		} else {
			lines = append(lines, fit(m.tone(muted, prefix)+m.tone(kindColor, badge)+m.tone(ink, title), width))
		}
		if rowHeight == 2 {
			meta := strings.Repeat(" ", 7)
			if mixed {
				meta += strings.Repeat(" ", len(badge))
			} else {
				meta += m.tone(kindColor, label)
			}
			if len(entry.Tags) > 0 {
				if !mixed {
					meta += "  "
				}
				meta += m.tone(muted, "#"+oneLine(strings.Join(entry.Tags, " #")))
			}
			lines = append(lines, fit(meta, width))
		}
	}
	return lines
}

type detailPane struct {
	header, metadata          []string
	contentWidth, contentRows int
	frame                     bool
}

func (m *model) detailView(width, height int) []string {
	entry, found := m.current()
	if !found {
		return nil
	}
	pane := m.layoutDetail(entry, width, height)
	lines := pane.header
	if pane.contentRows > 0 {
		content := m.previewWindow(entry, pane.contentWidth, pane.contentRows, m.previewOffset)
		if pane.frame {
			for _, row := range content {
				lines = append(lines, m.tone(rule, "│ ")+pad(row, pane.contentWidth)+m.tone(rule, " │"))
			}
			lines = append(lines, m.tone(rule, "└"+strings.Repeat("─", width-2)+"┘"))
		} else {
			lines = append(lines, content...)
		}
	}
	return append(lines, pane.metadata...)
}

func (m *model) layoutDetail(entry store.Entry, width, height int) detailPane {
	focus, headingColor := "v Scroll · f Expand", muted
	if m.details {
		focus, headingColor = "↑/↓ Scroll · h Back · f Expand", mint
	}
	if width < 42 {
		focus = "f Expand"
	}
	header := []string{ends(m.bold(headingColor, "DETAIL"), m.tone(muted, focus), width), m.tone(rule, strings.Repeat("─", width))}
	roomy := height >= 17
	if roomy {
		header = append(header, "")
	}
	header = append(header, m.bold(ink, oneLine(entry.Name)))
	label, kindColor := kindLabel(entry.Type)
	index := m.visible[m.cursor]
	kind := m.bold(kindColor, fmt.Sprintf("%s #%d", label, m.typeNumbers[index]))
	if entry.Pinned {
		kind += m.tone(amber, "  ◆ Pinned")
	}
	if height >= 5 {
		header = append(header, ends(kind, m.tone(muted, fmt.Sprintf("CLI #%d", index+1)), width))
	}
	if height < 10 {
		var metadata []string
		if height > len(header) && store.RunnableType(entry.Type) {
			metadata = m.detailMetadata(entry, width, max(1, height-len(header)-2))
		}
		return detailPane{
			header: header, metadata: metadata, contentWidth: width,
			contentRows: max(0, height-len(header)-len(metadata)-1),
		}
	}

	// Budget the metadata and description around a readable preview. The
	// same dimensions are used when scrolling the preview.
	contentWidth := width - 4
	previewSize := len(m.previewLines(entry, contentWidth))
	previewReserve := 2 + min(2, previewSize) // frame rows plus visible content
	if previewSize > 2 {
		previewReserve++ // scroll indicator
	}
	metadata := m.detailMetadata(entry, width, height-len(header)-previewReserve)
	if roomy && len(metadata) > 0 {
		metadata = append([]string{""}, metadata...)
	}
	space := max(0, height-len(header)-len(metadata)-previewReserve)
	var description []string
	if entry.Desc != "" {
		for _, line := range strings.Split(ansi.Wrap(oneLine(entry.Desc), min(width, 78), ""), "\n") {
			description = append(description, m.tone(ink, line))
		}
	}
	var tags string
	if len(entry.Tags) > 0 && space > 0 {
		tags = m.tone(sky, "#"+oneLine(strings.Join(entry.Tags, "  #")))
		space--
	}
	descriptionRows := min(len(description), 3, space)
	if descriptionRows > 0 && descriptionRows < len(description) {
		last := descriptionRows - 1
		description[last] = ansi.Truncate(description[last], min(width, 78)-2, "") + m.tone(muted, " …")
	}
	description = description[:descriptionRows]
	space -= len(description)
	if roomy && space > 0 && (len(description) > 0 || tags != "") {
		header = append(header, "")
		space--
	}
	header = append(header, description...)
	if tags != "" {
		header = append(header, tags)
	}
	if roomy && space > 0 {
		header = append(header, "")
	}
	contentLabel := "Content"
	switch entry.Type {
	case "cmd":
		contentLabel = "Shell command"
	case "partial":
		contentLabel = "Unfinished command"
	case "snippet":
		contentLabel = "Snippet content"
	case "note":
		contentLabel = "Note content"
	case "alias":
		contentLabel = "Alias expansion"
	}
	labelText := " " + contentLabel + " "
	header = append(header, m.tone(rule, "┌─")+m.bold(kindColor, labelText)+m.tone(rule, strings.Repeat("─", max(0, width-3-ansi.StringWidth(labelText)))+"┐"))
	contentRows := height - len(header) - len(metadata) - 1 // bottom border
	if previewSize > contentRows {
		contentRows--
	}
	return detailPane{header: header, metadata: metadata, contentWidth: contentWidth, contentRows: contentRows, frame: true}
}

func (m *model) detailMetadata(entry store.Entry, width, maxRows int) []string {
	if maxRows <= 0 {
		return nil
	}
	fields := []string{m.bold(muted, "Added") + m.tone(muted, "  "+entryTime(entry.CreatedAt))}
	if !entry.ModifiedAt.IsZero() {
		fields = append(fields, m.bold(muted, "Modified")+m.tone(muted, "  "+entryTime(entry.ModifiedAt)))
	}
	if entry.Type == "alias" {
		source := entry.AliasSourceLabel()
		if entry.AliasOrigin != store.AliasOverrideFromZsh {
			for _, live := range m.shellAliases {
				if live.Name == entry.Name {
					source += " · zsh takes precedence"
					break
				}
			}
		}
		fields = append(fields, m.bold(muted, "Source")+m.tone(muted, "  "+source))
	}
	status := m.confirmRunStatus(entry)
	if status != "" {
		fields = append(fields, status)
	}
	divider := m.tone(rule, "  │  ")
	lines := []string{fields[0]}
	for _, field := range fields[1:] {
		last := len(lines) - 1
		joined := lines[last] + divider + field
		if ansi.StringWidth(joined) <= width {
			lines[last] = joined
		} else {
			lines = append(lines, field)
		}
	}
	if len(lines) > maxRows && status != "" {
		lines[maxRows-1] = lines[len(lines)-1]
	}
	return lines[:min(len(lines), maxRows)]
}

func (m *model) confirmRunStatus(entry store.Entry) string {
	if !store.RunnableType(entry.Type) {
		return ""
	}
	value, color := "Off", ink
	if entry.Confirm {
		value, color = "On", rose
	}
	return m.bold(muted, "Confirm run") + "  " + m.tone(color, value)
}

func entryTime(value time.Time) string {
	if value.IsZero() {
		return "unknown"
	}
	return value.Local().Format("2006-01-02 15:04:05 MST")
}

const readerHeaderRows = 3

func (m *model) readerView(width, height int) []string {
	entry, ok := m.current()
	if !ok {
		return nil
	}
	label, color := kindLabel(entry.Type)
	title := m.bold(ink, oneLine(entry.Name))
	index := m.visible[m.cursor]
	kind := m.bold(color, fmt.Sprintf("%s #%d", label, m.typeNumbers[index]))
	lines := []string{ends(title, kind, width), m.tone(rule, strings.Repeat("─", width)), m.confirmRunStatus(entry)}
	return append(lines, m.previewWindow(entry, width, max(1, height-readerHeaderRows-1), m.previewOffset)...)
}

func (m *model) previewWindow(entry store.Entry, width, height, offset int) []string {
	lines := m.previewLines(entry, width)
	start := min(offset, max(0, len(lines)-height))
	end := min(len(lines), start+height)
	content := append([]string(nil), lines[start:end]...)
	if len(lines) > height {
		content = append(content, m.tone(muted, fmt.Sprintf("Rows %d–%d of %d  ·  Pg↑/↓", start+1, end, len(lines))))
	}
	return content
}

func (m *model) scrollPreview(key string) {
	entry, found := m.current()
	if !found {
		return
	}
	width := m.width - 4
	capacity := m.height - 2 - len(m.footer(width))
	if m.mode == readerMode {
		capacity -= readerHeaderRows + 1
	} else if m.mode == runMode || m.mode == insertMode {
		entry = m.pending
		entry.Command = m.pendingText
		capacity -= 4
	} else if m.mode == removeMode {
		entry = m.pending
		capacity -= 4
	} else {
		capacity = max(1, capacity-len(m.browseHeader(width, capacity)))
		if width >= 78 {
			width -= min(46, width*38/100) + 3
		}
		pane := m.layoutDetail(entry, width, capacity)
		width, capacity = pane.contentWidth, pane.contentRows
	}
	limit := max(0, len(m.previewLines(entry, width))-max(1, capacity))
	m.previewOffset = min(limit, m.previewOffset)
	amount := 1
	if key == "pgup" || key == "pgdown" {
		amount = max(1, capacity-1)
	}
	switch key {
	case "up", "k", "pgup":
		m.previewOffset = max(0, m.previewOffset-amount)
	case "down", "j", "pgdown":
		m.previewOffset = min(limit, m.previewOffset+amount)
	case "home":
		m.previewOffset = 0
	case "end":
		m.previewOffset = limit
	}
}

func (m *model) helpView(width int) []string {
	lines := []string{m.bold(amber, "Keyboard shortcuts"), ""}
	for _, item := range [][2]string{
		{"↑ ↓ / j k", "Move through the library"}, {"←/→, Tab/⇧Tab", "Cycle entry types and Pinned"},
		{"/", "Fuzzy search contents, names and #tags"}, {"v / h", "Focus detail / return to library"},
		{"t", "Filter by tag across tabs"}, {"F3 in Tags", "Reuse a tag in New or Edit"},
		{"s", "Settings and sort order"},
		{"a", "Browse aliases defined in the current zsh session"},
		{"f / Esc", "Open / close the full-screen reader"}, {"PgUp / PgDn", "Page through the selected entry"},
		{"n / e", "Create / edit an entry"},
		{"Enter", "Review an entry for the shell prompt, or read a note"},
		{"y / p / d", "Copy / pin / confirm removal"}, {"r", "Run after confirmation"},
		{"R / q", "Reload file / quit"},
	} {
		keyWidth := min(18, width/3)
		lines = append(lines, pad(m.bold(sky, item[0]), keyWidth)+m.tone(ink, item[1]))
	}
	return lines
}

func (m *model) dialogView(width, height int) []string {
	name := m.bold(ink, oneLine(m.pending.Name))
	if m.mode == parameterMode {
		parameter := m.parameters[m.parameterIndex]
		defaultValue := "Required value"
		if parameter.HasDefault {
			defaultValue = "Default " + strconv.Quote(parameter.Default) + "  ·  Enter accepts it"
		}
		return []string{
			m.bold(lilac, fmt.Sprintf("Fill snippet · %d of %d", m.parameterIndex+1, len(m.parameters))),
			name, "", m.bold(ink, "<"+parameter.Name+">"), m.parameterInput.View(), m.tone(muted, defaultValue),
		}
	}
	title, color, entry := "Remove entry", rose, m.pending
	switch m.mode {
	case runMode:
		title, entry.Command = "Run in your shell", m.pendingText
	case insertMode:
		title, color, entry.Command = "Send to shell prompt", mint, m.pendingText
	}
	lines := []string{m.bold(color, title), name, ""}
	return append(lines, m.previewWindow(entry, width, max(1, height-4), m.previewOffset)...)
}

func (m *model) editorView(width int) []string {
	title := "New entry"
	if m.form.original != nil {
		title = "Edit entry · " + oneLine(m.form.original.Name)
	}
	if m.form.override != "" {
		title = "Override zsh alias · " + oneLine(m.form.override)
	}
	label := func(field int, text string) string {
		if m.form.focus == field {
			return pad(m.bold(amber, "› "+text), editorLabelWidth)
		}
		return pad(m.tone(muted, "  "+text), editorLabelWidth)
	}
	field := func(index int, name, value string) string {
		edge := rule
		if m.form.focus == index {
			edge = amber
		}
		return label(index, name) + m.tone(edge, "[ ") + pad(strings.TrimRight(value, " "), editorValueWidth(width)) + m.tone(edge, " ]")
	}
	entryType := m.form.entryType()
	kind, kindColor := kindLabel(entryType)
	confirm := "Off"
	confirmHelp := "Off. findo run executes without asking. Space toggles."
	if m.form.confirm {
		confirm = "On"
		confirmHelp = "On. findo run asks before executing. Space toggles."
	}
	hints := [...]string{
		kindField:        "Use ← and → to choose an entry type.",
		nameField:        "Required. Use a unique name.",
		descriptionField: "Optional. Describe what this entry is for.",
		tagsField:        "F3 picks an existing tag. Separate tags with commas.",
		confirmField:     confirmHelp,
		bodyField:        "Home/End jumps to top/bottom (Mac Fn+←/→). F4 clears all. Ctrl+Z undoes. Ctrl+Y redoes. Ctrl+V pastes. Ctrl+T inserts a tab. Enter adds a line.",
	}
	const helpLabelWidth = 8
	hint, continuation, _ := strings.Cut(ansi.Wrap(hints[m.form.focus], width-helpLabelWidth, ""), "\n")
	lines := []string{
		m.bold(mint, title), "",
		field(kindField, "Type", m.bold(kindColor, kind)),
		field(nameField, "Name", m.form.fields[0].View()),
		field(descriptionField, "Description", m.form.fields[1].View()),
		field(tagsField, "Tags", m.form.fields[2].View()),
	}
	if store.RunnableType(entryType) {
		lines = append(lines, field(confirmField, "Confirm run", m.tone(ink, confirm)))
	}
	lines = append(lines,
		"",
		pad(m.bold(sky, "  Help"), helpLabelWidth)+m.tone(muted, hint),
		strings.Repeat(" ", helpLabelWidth)+m.tone(muted, fit(strings.ReplaceAll(continuation, "\n", " "), width-helpLabelWidth)),
		label(bodyField, "Content")+m.tone(rule, strings.Repeat("─", min(width, 100)-editorLabelWidth)),
	)
	return append(lines, m.contentEditorView(m.draft())...)
}
