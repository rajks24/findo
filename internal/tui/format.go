package tui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/rajks24/findo/internal/store"
)

type syntaxSpan struct {
	end   int
	style chroma.TokenType
}

type syntaxCache struct {
	text, language string
	spans          []syntaxSpan
}

type previewCache struct {
	text, language, kind string
	width                int
	lines                []string
}

func entryLanguage(entry store.Entry) string {
	if entry.Type == "note" {
		return "markdown"
	}
	for _, tag := range entry.Tags {
		if language, ok := strings.CutPrefix(tag, "lang:"); ok && lexers.Get(language) != nil {
			return language
		}
	}
	if header, ok := strings.CutPrefix(entry.Command, "#!"); ok {
		if end := strings.IndexAny(header, "\r\n"); end >= 0 {
			header = header[:end]
		}
		for _, word := range strings.Fields(header) {
			name := strings.TrimRight(filepath.Base(word), "0123456789.")
			if lexers.Get(name) != nil {
				return name
			}
		}
	}
	return "bash"
}

// Normalize line endings for renderers while retaining the positions of CRLF
// pairs so syntax colors can be mapped back to the original byte offsets.
func displayLineEndings(text string) (string, []int) {
	if !strings.ContainsRune(text, '\r') {
		return text, nil
	}
	var output strings.Builder
	output.Grow(len(text))
	var pairs []int
	for {
		index := strings.IndexByte(text, '\r')
		if index < 0 {
			output.WriteString(text)
			return output.String(), pairs
		}
		output.WriteString(text[:index])
		if index+1 < len(text) && text[index+1] == '\n' {
			pairs = append(pairs, output.Len())
			index++
		}
		output.WriteByte('\n')
		text = text[index+1:]
	}
}

func (m *model) syntaxSpans(text, language string) []syntaxSpan {
	if cache := &m.syntax; cache.text == text && cache.language == language {
		return cache.spans
	}
	m.syntax = syntaxCache{text: text, language: language}
	lexer := lexers.Get(language)
	if lexer == nil || len(text) > 256*1024 {
		return nil
	}
	source, pairs := displayLineEndings(text)
	iterator, err := chroma.Coalesce(lexer).Tokenise(&chroma.TokeniseOptions{State: "root"}, source)
	if err != nil {
		return nil
	}
	var spans []syntaxSpan
	offset, extra := 0, 0
	for token := iterator(); token != chroma.EOF; token = iterator() {
		// Some lexers append a newline. Only color matching source bytes.
		end := offset + len(token.Value)
		if end > len(source) || source[offset:end] != token.Value {
			break
		}
		for extra < len(pairs) && pairs[extra] < end {
			extra++
		}
		spans = append(spans, syntaxSpan{end: end + extra, style: token.Type})
		offset = end
	}
	m.syntax.spans = spans
	return spans
}

func (m *model) syntaxStyle(style chroma.TokenType, text string) string {
	switch {
	case style == chroma.GenericHeading || style == chroma.GenericSubheading:
		return m.bold(sky, text)
	case style == chroma.GenericStrong:
		return m.bold(ink, text)
	case style == chroma.GenericEmph:
		return m.renderer.NewStyle().Italic(true).Render(text)
	case style.InCategory(chroma.Comment):
		return m.tone(muted, text)
	case style.InCategory(chroma.Keyword):
		return m.tone(lilac, text)
	case style.InSubCategory(chroma.LiteralString):
		return m.tone(mint, text)
	case style.InSubCategory(chroma.LiteralNumber) || style.InSubCategory(chroma.NameVariable):
		return m.tone(amber, text)
	case style.InSubCategory(chroma.NameBuiltin) || style.InSubCategory(chroma.NameFunction) || style == chroma.NameClass:
		return m.tone(sky, text)
	case style.InCategory(chroma.Operator):
		return m.tone(rose, text)
	default:
		return m.tone(ink, text)
	}
}

func (m *model) renderSourceRow(row contentRow, spans []syntaxSpan, cursor int) string {
	var output, segment strings.Builder
	span, _ := slices.BinarySearchFunc(spans, row.start, func(span syntaxSpan, offset int) int {
		if span.end <= offset {
			return -1
		}
		return 1
	})
	style := chroma.Text
	flush := func() {
		if segment.Len() != 0 {
			output.WriteString(m.syntaxStyle(style, segment.String()))
			segment.Reset()
		}
	}
	for _, cell := range row.cells {
		if cell.start == cursor {
			flush()
			output.WriteString(m.bold(amber, "|"))
		}
		for span < len(spans) && spans[span].end <= cell.start {
			span++
		}
		nextStyle := chroma.Text
		if span < len(spans) {
			nextStyle = spans[span].style
		}
		if nextStyle != style {
			flush()
			style = nextStyle
		}
		segment.WriteString(cell.text)
	}
	flush()
	if cursor == row.end {
		output.WriteString(m.bold(amber, "|"))
	}
	return output.String()
}

func (m *model) contentEditorView(entry store.Entry) []string {
	body := &m.form.body
	body.reveal()
	rows := body.rows()
	cursorRow := body.cursorRow()
	spans := m.syntaxSpans(entry.Command, entryLanguage(entry))
	var lines []string
	for i := body.top; i < min(len(rows), body.top+body.height); i++ {
		cursor := -1
		if m.form.focus == bodyField && i == cursorRow {
			cursor = body.cursor
		}
		lines = append(lines, m.sourceGutter(rows[i], cursor >= 0)+m.renderSourceRow(rows[i], spans, cursor))
	}
	return lines
}

func (m *model) sourceGutter(row contentRow, focused bool) string {
	number := "      "
	if row.number != 0 {
		number = fmt.Sprintf("%6d", row.number)
	}
	color := muted
	if focused {
		color = amber
	}
	return m.tone(color, number+" │ ")
}

func (m *model) previewLines(entry store.Entry, width int) []string {
	language := entryLanguage(entry)
	cache := &m.preview
	if cache.text == entry.Command && cache.kind == entry.Type && cache.width == width && cache.language == language {
		return cache.lines
	}
	var lines []string
	if entry.Type == "note" {
		lines = m.markdownLines(entry.Command, width)
	}
	if lines == nil {
		spans := m.syntaxSpans(entry.Command, language)
		for _, row := range layoutContent(entry.Command, max(4, width-9)).rows {
			lines = append(lines, m.sourceGutter(row, false)+m.renderSourceRow(row, spans, -1))
		}
	}
	*cache = previewCache{text: entry.Command, kind: entry.Type, language: language, width: width, lines: lines}
	return lines
}

func (m *model) markdownLines(text string, width int) []string {
	if len(text) > 256*1024 {
		return nil
	}
	style := "dark"
	if !m.renderer.HasDarkBackground() {
		style = "light"
	}
	profile := m.renderer.ColorProfile()
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(style),
		glamour.WithColorProfile(profile),
		glamour.WithWordWrap(max(10, width-4)),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return nil
	}
	source, _ := displayLineEndings(text)
	source = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		return visibleRune(r)
	}, source)
	rendered, err := renderer.Render(source)
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.Trim(visibleMarkdown(rendered, profile != termenv.Ascii), "\n"), "\n")
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}
	return lines
}

var sgr = regexp.MustCompile(`^\x1b\[[0-9:;]*m`)

// Limit terminal formatting from the Markdown renderer to styling sequences.
// Markdown entities and links can otherwise introduce terminal controls.
func visibleMarkdown(text string, color bool) string {
	var output strings.Builder
	for len(text) > 0 {
		if text[0] == '\x1b' {
			if style := sgr.FindString(text); style != "" {
				if color {
					output.WriteString(style)
				}
				text = text[len(style):]
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(text)
		switch r {
		case '\n':
			output.WriteByte('\n')
		case '\t':
			output.WriteString("    ")
		default:
			output.WriteRune(visibleRune(r))
		}
		text = text[size:]
	}
	return output.String()
}
