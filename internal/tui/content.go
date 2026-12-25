package tui

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rivo/uniseg"
)

const (
	tabStop             = 4
	contentHistoryLimit = 256
)

type contentCell struct {
	start, width int
	text         string
}

type contentRow struct {
	start, end int
	number     int
	cells      []contentCell
}

type contentLayout struct {
	rows  []contentRow
	stops []int
}

// layoutContent keeps offsets in the original text. Tab expansion, soft wraps,
// and visible representations of control characters are for display only.
func layoutContent(text string, width int) contentLayout {
	var layout contentLayout
	row := contentRow{number: 1}
	column, lineColumn, number := 0, 0, 1
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		start, end := graphemes.Positions()
		layout.stops = append(layout.stops, start)
		value := graphemes.Str()
		if value == "\n" || value == "\r\n" || value == "\r" {
			row.end = start
			layout.rows = append(layout.rows, row)
			number++
			row = contentRow{start: end, number: number}
			column, lineColumn = 0, 0
			continue
		}
		if value == "\t" {
			value = strings.Repeat(" ", tabStop-lineColumn%tabStop)
		} else {
			value = strings.Map(visibleRune, value)
		}
		cells := uniseg.StringWidth(value)
		if column > 0 && column+cells > width {
			row.end = start
			layout.rows = append(layout.rows, row)
			row = contentRow{start: start}
			column = 0
		}
		row.cells = append(row.cells, contentCell{start: start, text: value, width: cells})
		column += cells
		lineColumn += cells
	}
	row.end = len(text)
	layout.rows = append(layout.rows, row)
	layout.stops = append(layout.stops, len(text))
	return layout
}

func visibleRune(r rune) rune {
	switch {
	case r < 0x20:
		return 0x2400 + r
	case r == 0x7f:
		return '␡'
	case unicode.IsControl(r):
		return '�'
	default:
		return r
	}
}

type contentEditor struct {
	text          string
	cursor, top   int
	goal          int
	width, height int
	layout        *contentLayout
	eol           string
	history       []contentEdit
	historyNext   int
}

type contentEdit struct {
	start                     int
	removed, inserted         string
	cursorBefore, cursorAfter int
	eolBefore, eolAfter       string
}

func newContentEditor(text string) contentEditor {
	return contentEditor{text: text, cursor: len(text), goal: -1, width: 64, height: 8, eol: lineEnding(text)}
}

func lineEnding(text string) string {
	eol := "\n"
	if first := strings.IndexAny(text, "\r\n"); first >= 0 && text[first] == '\r' {
		eol = "\r"
		if strings.HasPrefix(text[first:], "\r\n") {
			eol = "\r\n"
		}
	}
	return eol
}

func (b *contentEditor) resize(width, height int) {
	if width != b.width {
		b.layout = nil
		b.goal = -1
	}
	b.width, b.height = width, height
}

func (b *contentEditor) rows() []contentRow {
	if b.layout == nil {
		layout := layoutContent(b.text, b.width)
		b.layout = &layout
	}
	return b.layout.rows
}

func (b *contentEditor) cursorRow() int {
	rows := b.rows()
	index, found := slices.BinarySearchFunc(rows, b.cursor, func(row contentRow, offset int) int {
		return row.start - offset
	})
	if !found {
		index--
	}
	return max(0, index)
}

func (b *contentEditor) replace(start, end int, text string) {
	removed := b.text[start:end]
	if removed == text {
		return
	}
	edit := contentEdit{start: start, removed: strings.Clone(removed), inserted: text, cursorBefore: b.cursor, eolBefore: b.eol}
	if b.text == "" && strings.ContainsAny(text, "\r\n") {
		b.eol = lineEnding(text)
	}
	b.apply(start, end, text, start+len(text))
	edit.cursorAfter, edit.eolAfter = b.cursor, b.eol
	clear(b.history[b.historyNext:])
	b.history = append(b.history[:b.historyNext], edit)
	if len(b.history) > contentHistoryLimit {
		b.history = slices.Delete(b.history, 0, 1)
	}
	b.historyNext = len(b.history)
}

func (b *contentEditor) apply(start, end int, text string, cursor int) {
	b.text = b.text[:start] + text + b.text[end:]
	b.layout, b.goal = nil, -1
	b.rows()
	index, _ := slices.BinarySearch(b.layout.stops, cursor)
	b.cursor = b.layout.stops[index]
}

func (b *contentEditor) undo() {
	if b.historyNext == 0 {
		return
	}
	b.historyNext--
	edit := b.history[b.historyNext]
	b.apply(edit.start, edit.start+len(edit.inserted), edit.removed, edit.cursorBefore)
	b.eol = edit.eolBefore
}

func (b *contentEditor) redo() {
	if b.historyNext == len(b.history) {
		return
	}
	edit := b.history[b.historyNext]
	b.apply(edit.start, edit.start+len(edit.removed), edit.inserted, edit.cursorAfter)
	b.eol = edit.eolAfter
	b.historyNext++
}

func (b *contentEditor) reveal() {
	row := b.cursorRow()
	b.top = min(b.top, row)
	b.top = max(b.top, row-b.height+1)
	b.top = min(b.top, max(0, len(b.rows())-b.height))
}

func (b *contentEditor) moveVertical(delta int) {
	rows, current := b.rows(), b.cursorRow()
	target := max(0, min(len(rows)-1, current+delta))
	if target == current {
		return
	}
	row := rows[target]
	if b.goal < 0 {
		b.goal = 0
		for _, cell := range rows[current].cells {
			if cell.start >= b.cursor {
				break
			}
			b.goal += cell.width
		}
	}
	b.cursor = row.start
	column := 0
	for _, cell := range row.cells {
		b.cursor = cell.start
		if column+cell.width > b.goal {
			return
		}
		column += cell.width
	}
	// A soft-wrapped row shares its end offset with the next row's start.
	if target+1 == len(rows) || rows[target+1].start != row.end {
		b.cursor = row.end
	}
}

func (b *contentEditor) update(key tea.KeyMsg) {
	if !key.Alt && (key.Type == tea.KeyRunes || key.Type == tea.KeySpace) {
		b.replace(b.cursor, b.cursor, string(key.Runes))
		return
	}
	switch key.String() {
	case "f4":
		b.replace(0, len(b.text), "")
	case "ctrl+z":
		b.undo()
	case "ctrl+y":
		b.redo()
	case "up", "ctrl+p":
		b.moveVertical(-1)
	case "down", "ctrl+n":
		b.moveVertical(1)
	case "pgup":
		b.moveVertical(-b.height)
	case "pgdown":
		b.moveVertical(b.height)
	default:
		b.goal = -1
		rows := b.rows()
		position, _ := slices.BinarySearch(b.layout.stops, b.cursor)
		previous := b.layout.stops[max(0, position-1)]
		next := b.layout.stops[min(len(b.layout.stops)-1, position+1)]
		switch key.String() {
		case "enter":
			b.replace(b.cursor, b.cursor, b.eol)
		case "ctrl+t":
			b.replace(b.cursor, b.cursor, "\t")
		case "left", "ctrl+b":
			b.cursor = previous
		case "right", "ctrl+f":
			b.cursor = next
		case "alt+left", "alt+b", "alt+backspace", "ctrl+w":
			prefix := strings.TrimRightFunc(b.text[:b.cursor], unicode.IsSpace)
			start := len(strings.TrimRightFunc(prefix, func(r rune) bool { return !unicode.IsSpace(r) }))
			index, _ := slices.BinarySearch(b.layout.stops, start)
			start = b.layout.stops[index]
			if key.String() == "alt+left" || key.String() == "alt+b" {
				b.cursor = start
			} else {
				b.replace(start, b.cursor, "")
			}
		case "alt+right", "alt+f", "alt+delete", "alt+d":
			suffix := strings.TrimLeftFunc(b.text[b.cursor:], unicode.IsSpace)
			end := len(b.text)
			if index := strings.IndexFunc(suffix, unicode.IsSpace); index >= 0 {
				end = len(b.text) - len(suffix) + index
			}
			index, _ := slices.BinarySearch(b.layout.stops, end)
			end = b.layout.stops[index]
			if key.String() == "alt+right" || key.String() == "alt+f" {
				b.cursor = end
			} else {
				b.replace(b.cursor, end, "")
			}
		case "backspace", "ctrl+h":
			b.replace(previous, b.cursor, "")
		case "delete", "ctrl+d":
			b.replace(b.cursor, next, "")
		case "ctrl+a":
			b.cursor = rows[b.cursorRow()].start
		case "ctrl+e":
			b.cursor = rows[b.cursorRow()].end
		case "home", "ctrl+home", "alt+<":
			b.cursor = 0
		case "end", "ctrl+end", "alt+>":
			b.cursor = len(b.text)
		case "ctrl+u":
			b.replace(rows[b.cursorRow()].start, b.cursor, "")
		case "ctrl+k":
			b.replace(b.cursor, rows[b.cursorRow()].end, "")
		}
	}
}

func supportedPaste(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}
