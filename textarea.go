package onyx

import (
	"strings"
	"unicode"
)

// TextArea is a multi-line plain-text editor. Keep a TextArea value in your
// app and call Draw each frame with a pointer to it. It fills the area it is
// given; wrap it in Height when a fixed number of rows is wanted.
type TextArea struct {
	Disabled    bool
	Style       Style
	Placeholder string
	// TabWidth is the number of spaces inserted for a tab or a pasted tab.
	// Zero uses 4.
	TabWidth int
	// Wrap soft-wraps long lines at the area width. When false, long lines
	// scroll horizontally.
	Wrap bool

	text       string
	cursor     int // grapheme cluster index
	anchor     int // selection anchor cluster index; anchor == cursor means none
	undo       []textAreaState
	redo       []textAreaState
	focused    bool
	changed    bool
	scrollRow  int // first visible visual row
	scrollCol  int // horizontal cell offset when Wrap is false
	freeScroll bool
	dragging   bool
}

type textAreaState struct {
	text   string
	cursor int
}

const maxTextAreaUndo = 200

// Focused reports whether the text area owns focus this frame.
func (a *TextArea) Focused() bool { return a.focused }

// Changed reports whether this frame edited the text.
func (a *TextArea) Changed() bool { return a.changed }

// Text returns the current text.
func (a *TextArea) Text() string { return a.text }

// SelectedText returns the currently selected text, or an empty string.
func (a *TextArea) SelectedText() string {
	clusters := splitGraphemes(a.text)
	cursor := min(max(a.cursor, 0), len(clusters))
	if a.anchor < 0 || a.anchor > len(clusters) || a.anchor == cursor {
		return ""
	}
	start, end := a.anchor, cursor
	if start > end {
		start, end = end, start
	}
	return strings.Join(clusters[start:end], "")
}

// SetText replaces the text and clamps the caret.
func (a *TextArea) SetText(text string) {
	a.text = normalizeNewlines(text)
	clusters := splitGraphemes(a.text)
	a.cursor = min(max(a.cursor, 0), len(clusters))
	a.anchor = -1
	a.undo = nil
	a.redo = nil
	a.dragging = false
	a.scrollRow = 0
	a.scrollCol = 0
	a.freeScroll = false
}

// Clear empties the text area.
func (a *TextArea) Clear() {
	a.text = ""
	a.cursor = 0
	a.anchor = -1
	a.undo = nil
	a.redo = nil
	a.dragging = false
	a.scrollRow = 0
	a.scrollCol = 0
	a.freeScroll = false
}

func (a *TextArea) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

// Draw claims focus, handles editing, places the cursor, and draws the
// visible lines.
func (a *TextArea) Draw(f *Frame, area Rect) {
	a.changed = false
	if a.Disabled {
		a.focused = false
		a.dragging = false
	} else {
		a.focused = f.Focus(a, area)
		if a.focused {
			a.handleKeys(f, area)
		}
	}
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	clusters := splitGraphemes(a.text)
	cursor := min(max(a.cursor, 0), len(clusters))
	anchor := min(max(a.anchor, -1), len(clusters))
	content := textAreaContent(area)
	rows := textAreaRows(clusters, content.Width, a.Wrap)
	maxRow := max(len(rows)-area.Height, 0)
	a.scrollRow = min(max(a.scrollRow, 0), maxRow)
	if a.Wrap {
		a.scrollCol = 0
	} else {
		a.scrollCol = max(a.scrollCol, 0)
	}

	if !a.Disabled {
		if mm := f.Mouse(); mm.Known && area.Contains(mm.X, mm.Y) {
			if w := f.takeWheel(); w != 0 {
				a.scrollRow = min(max(a.scrollRow-w, 0), maxRow)
				a.freeScroll = true
			}
		}
		mm := f.Mouse()
		if mm.Clicked && mm.Button == ButtonLeft && area.Contains(mm.X, mm.Y) {
			a.cursor = a.cursorAtMouse(area, rows, mm.X, mm.Y)
			cursor = a.cursor
			a.anchor = cursor
			anchor = cursor
			a.dragging = true
			a.freeScroll = false
			f.ConsumeMouse()
		} else if a.dragging && mm.Down && mm.Button == ButtonLeft {
			a.cursor = a.cursorAtMouse(area, rows, mm.X, mm.Y)
			cursor = a.cursor
			a.freeScroll = false
			f.ConsumeMouse()
		}
		if mm.Released && mm.Button == ButtonLeft {
			if a.dragging {
				f.ConsumeMouse()
			}
			a.dragging = false
		}
	}

	row, col := rowForCursor(rows, cursor)
	selStart, selEnd, selOK := selectionRange(anchor, cursor, len(clusters))
	var cursorCell int
	if a.focused {
		cursorCell = clustersWidth(rows[row].clusters[:min(col, len(rows[row].clusters))])
		if !a.freeScroll {
			if row < a.scrollRow {
				a.scrollRow = row
			}
			if row >= a.scrollRow+area.Height {
				a.scrollRow = row - area.Height + 1
			}
			if !a.Wrap {
				if cursorCell < a.scrollCol {
					a.scrollCol = cursorCell
				}
				if cursorCell >= a.scrollCol+content.Width {
					a.scrollCol = cursorCell - content.Width
					if col < len(rows[row].clusters) {
						a.scrollCol++
					}
				}
			}
		}
	}

	th := f.Theme()
	rest := mergeStyle(th.Text, a.Style)
	st := fieldTextStyle(f, rest, a.Disabled)
	bg := fieldBackground(f, rest)
	selStyle := mergeStyle(rest, th.Selection)
	selStyle.Bold = true
	buf := f.Buffer()
	fillField(buf, area, bg)
	drawFieldBar(buf, f, area, bg, a.focused)
	if a.text == "" && a.Placeholder != "" {
		ph := st
		ph.Dim = true
		buf.PutString(content.X, area.Y, TruncateText(a.Placeholder, content.Width, ""), ph)
	}
	for screenRow := 0; screenRow < area.Height; screenRow++ {
		idx := a.scrollRow + screenRow
		if idx >= len(rows) {
			break
		}
		txtRow := rows[idx]
		y := area.Y + screenRow
		cell := 0
		for j, cluster := range txtRow.clusters {
			w := TextWidth(cluster)
			if w == 0 {
				continue
			}
			if !a.Wrap {
				if cell+w <= a.scrollCol {
					cell += w
					continue
				}
				if cell < a.scrollCol {
					cell += w
					continue
				}
			}
			x := content.X + cell
			if !a.Wrap {
				x -= a.scrollCol
			}
			if x+w > content.X+content.Width {
				break
			}
			style := st
			if selOK && !a.Disabled {
				if pos := txtRow.start + j; pos >= selStart && pos < selEnd {
					style = selStyle
				}
			}
			buf.Put(x, y, Cell{Sym: cluster, Style: style})
			cell += w
		}
	}
	if a.focused {
		screenRow := row - a.scrollRow
		if screenRow >= 0 && screenRow < area.Height && content.Width > 0 {
			x := content.X + cursorCell
			if !a.Wrap {
				x -= a.scrollCol
			}
			x = min(max(x, content.X), content.X+content.Width-1)
			f.SetCursor(x, area.Y+screenRow)
		}
	}
}

// textAreaContent returns the inner text area after field padding.
func textAreaContent(area Rect) Rect {
	padL, padR := fieldPadding(area.Width)
	return Rect{
		X:      area.X + padL,
		Y:      area.Y,
		Width:  max(area.Width-padL-padR, 0),
		Height: area.Height,
	}
}

// cursorAtMouse maps a pointer position in the text area to a cluster index.
func (a *TextArea) cursorAtMouse(area Rect, rows []textRow, mx, my int) int {
	y := min(max(my, area.Y), area.Y+area.Height-1)
	rowIdx := min(max(a.scrollRow+(y-area.Y), 0), len(rows)-1)
	content := textAreaContent(area)
	x := max(mx-content.X, 0)
	if !a.Wrap {
		x += a.scrollCol
	}
	row := rows[rowIdx]
	clusters := splitGraphemes(a.text)
	return min(row.start+clusterAtCell(row.clusters, x), len(clusters))
}

// textAreaHandles reports whether TextArea uses k. Other named keys stay
// available to the application after Frame.Draw.
func textAreaHandles(k Key) bool {
	if k.IsRune() {
		return true
	}
	switch k {
	case KeyEnter, KeyBackspace, KeyDelete, KeyCtrlD, KeyCtrlBackspace, KeyCtrlDelete,
		KeyLeft, KeyCtrlB, KeyCtrlLeft, KeyCtrlRight, KeyRight, KeyCtrlF,
		KeyUp, KeyCtrlUp, KeyDown, KeyCtrlDown, KeyPageUp, KeyPageDown,
		KeyShiftLeft, KeyShiftRight, KeyShiftUp, KeyShiftDown, KeyShiftHome, KeyShiftEnd,
		KeyHome, KeyCtrlA, KeyEnd, KeyCtrlE, KeyCtrlHome, KeyCtrlEnd,
		KeyCtrlU, KeyCtrlK, KeyCtrlW,
		KeyCtrlZ, KeyCtrlY, KeyCtrlX, KeyCtrlInsert, KeyCtrlShiftC, KeyShiftDelete:
		return true
	}
	return false
}

func (a *TextArea) handleKeys(f *Frame, area Rect) {
	keys := f.Keys()
	pastes := f.ConsumePastes()
	if len(keys) == 0 && len(pastes) == 0 {
		return
	}
	oldText := a.text
	clusters := splitGraphemes(a.text)
	cursor := min(max(a.cursor, 0), len(clusters))
	anchor := min(max(a.anchor, -1), len(clusters))
	handled := false
	snapshotTaken := false
	rowsDirty := true
	var rows []textRow

	getRows := func() []textRow {
		if rowsDirty {
			rows = textAreaRows(clusters, textAreaContent(area).Width, a.Wrap)
			rowsDirty = false
		}
		return rows
	}
	ensureUndo := func() {
		if snapshotTaken {
			return
		}
		a.undo = append(a.undo, textAreaState{text: strings.Join(clusters, ""), cursor: cursor})
		if len(a.undo) > maxTextAreaUndo {
			copy(a.undo, a.undo[len(a.undo)-maxTextAreaUndo:])
			a.undo = a.undo[:maxTextAreaUndo]
		}
		a.redo = nil
		snapshotTaken = true
	}
	restore := func(s textAreaState) {
		clusters = splitGraphemes(s.text)
		cursor = min(max(s.cursor, 0), len(clusters))
		anchor = -1
		rowsDirty = true
	}
	doUndo := func() {
		if len(a.undo) == 0 {
			return
		}
		cur := textAreaState{text: strings.Join(clusters, ""), cursor: cursor}
		last := a.undo[len(a.undo)-1]
		a.undo = a.undo[:len(a.undo)-1]
		a.redo = append(a.redo, cur)
		restore(last)
		snapshotTaken = false
	}
	doRedo := func() {
		if len(a.redo) == 0 {
			return
		}
		cur := textAreaState{text: strings.Join(clusters, ""), cursor: cursor}
		last := a.redo[len(a.redo)-1]
		a.redo = a.redo[:len(a.redo)-1]
		a.undo = append(a.undo, cur)
		restore(last)
		snapshotTaken = false
	}
	selection := func() (int, int, bool) {
		return selectionRange(anchor, cursor, len(clusters))
	}
	deleteRange := func(start, end int) {
		clusters = append(clusters[:start], clusters[end:]...)
		cursor = start
		anchor = -1
		rowsDirty = true
	}
	insert := func(s string) {
		clusters = append(clusters, "")
		copy(clusters[cursor+1:], clusters[cursor:])
		clusters[cursor] = s
		cursor++
		rowsDirty = true
	}
	prepareInsert := func() {
		ensureUndo()
		if start, end, ok := selection(); ok {
			deleteRange(start, end)
		}
		anchor = -1
	}
	moveCursor := func(next int, extend bool) {
		next = min(max(next, 0), len(clusters))
		if extend {
			if anchor < 0 {
				anchor = cursor
			}
		} else {
			anchor = -1
		}
		cursor = next
	}
	moveVertical := func(delta int, extend bool) {
		if delta == 0 {
			return
		}
		rs := getRows()
		row, col := rowForCursor(rs, cursor)
		pref := clustersWidth(rs[row].clusters[:col])
		target := min(max(row+delta, 0), len(rs)-1)
		tcol := clusterAtCell(rs[target].clusters, pref)
		moveCursor(rs[target].start+tcol, extend)
	}
	home := func(extend bool) {
		rs := getRows()
		row, _ := rowForCursor(rs, cursor)
		moveCursor(rs[row].start, extend)
	}
	end := func(extend bool) {
		rs := getRows()
		row, _ := rowForCursor(rs, cursor)
		moveCursor(rs[row].start+len(rs[row].clusters), extend)
	}
	copySelection := func() {
		if start, end, ok := selection(); ok {
			f.Copy(strings.Join(clusters[start:end], ""))
		}
	}
	cutSelection := func() {
		start, end, ok := selection()
		if !ok {
			return
		}
		ensureUndo()
		f.Copy(strings.Join(clusters[start:end], ""))
		deleteRange(start, end)
	}
	wordLeft := func() int {
		i := cursor
		for i > 0 && isWordSpace(clusters[i-1]) {
			i--
		}
		for i > 0 && !isWordSpace(clusters[i-1]) {
			i--
		}
		return i
	}
	wordRight := func() int {
		i := cursor
		for i < len(clusters) && isWordSpace(clusters[i]) {
			i++
		}
		for i < len(clusters) && !isWordSpace(clusters[i]) {
			i++
		}
		return i
	}

	tabWidth := a.TabWidth
	if tabWidth <= 0 {
		tabWidth = 4
	}
	for _, k := range keys {
		if !textAreaHandles(k) {
			continue
		}
		handled = true
		f.ConsumeKey(k)
		switch k {
		case KeyEnter:
			prepareInsert()
			insert("\n")
		case KeyBackspace:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if cursor > 0 {
				ensureUndo()
				deleteRange(cursor-1, cursor)
			}
		case KeyDelete, KeyCtrlD:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if cursor < len(clusters) {
				ensureUndo()
				deleteRange(cursor, cursor+1)
			}
		case KeyCtrlBackspace:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if start := wordLeft(); start < cursor {
				ensureUndo()
				deleteRange(start, cursor)
			}
		case KeyCtrlDelete:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if next := wordRight(); next > cursor {
				ensureUndo()
				deleteRange(cursor, next)
			}
		case KeyLeft, KeyCtrlB:
			moveCursor(cursor-1, false)
		case KeyShiftLeft:
			moveCursor(cursor-1, true)
		case KeyCtrlLeft:
			moveCursor(wordLeft(), false)
		case KeyRight, KeyCtrlF:
			moveCursor(cursor+1, false)
		case KeyShiftRight:
			moveCursor(cursor+1, true)
		case KeyCtrlRight:
			moveCursor(wordRight(), false)
		case KeyUp, KeyCtrlUp:
			moveVertical(-1, false)
		case KeyShiftUp:
			moveVertical(-1, true)
		case KeyDown, KeyCtrlDown:
			moveVertical(1, false)
		case KeyShiftDown:
			moveVertical(1, true)
		case KeyPageUp:
			moveVertical(-max(area.Height, 1), false)
		case KeyPageDown:
			moveVertical(max(area.Height, 1), false)
		case KeyHome, KeyCtrlA:
			home(false)
		case KeyShiftHome:
			home(true)
		case KeyEnd, KeyCtrlE:
			end(false)
		case KeyCtrlEnd:
			moveCursor(len(clusters), false)
		case KeyCtrlHome:
			moveCursor(0, false)
		case KeyShiftEnd:
			end(true)
		case KeyCtrlU:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if start := lineStartIndex(clusters, cursor); start < cursor {
				ensureUndo()
				clusters = append(clusters[:start], clusters[cursor:]...)
				cursor = start
				anchor = -1
				rowsDirty = true
			}
		case KeyCtrlK:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if stop := lineEndIndex(clusters, cursor); cursor < stop {
				ensureUndo()
				clusters = append(clusters[:cursor], clusters[stop:]...)
				anchor = -1
				rowsDirty = true
			}
		case KeyCtrlW:
			if start, end, ok := selection(); ok {
				ensureUndo()
				deleteRange(start, end)
			} else if start := wordLeft(); start < cursor {
				ensureUndo()
				deleteRange(start, cursor)
			}
		case KeyCtrlInsert, KeyCtrlShiftC:
			copySelection()
		case KeyCtrlX, KeyShiftDelete:
			cutSelection()
		case KeyCtrlZ:
			doUndo()
		case KeyCtrlY:
			doRedo()
		default:
			if !k.IsRune() {
				continue
			}
			r := k.Rune()
			switch r {
			case '\r', '\n':
				prepareInsert()
				insert("\n")
			case '\t':
				prepareInsert()
				for range tabWidth {
					insert(" ")
				}
			default:
				if r == ' ' || !unicode.IsControl(r) {
					prepareInsert()
					insert(string(r))
				}
			}
		}
		if cursor < 0 || cursor > len(clusters) {
			cursor = min(max(cursor, 0), len(clusters))
		}
		if anchor > len(clusters) {
			anchor = len(clusters)
		}
	}
	for _, pasted := range pastes {
		handled = true
		pasted = normalizeNewlines(pasted)
		for _, r := range pasted {
			switch r {
			case '\n':
				prepareInsert()
				insert("\n")
			case '\t':
				prepareInsert()
				for range tabWidth {
					insert(" ")
				}
			default:
				if r == ' ' || !unicode.IsControl(r) {
					prepareInsert()
					insert(string(r))
				}
			}
		}
		if cursor < 0 || cursor > len(clusters) {
			cursor = min(max(cursor, 0), len(clusters))
		}
		if anchor > len(clusters) {
			anchor = len(clusters)
		}
	}
	if !handled {
		return
	}
	a.freeScroll = false
	a.anchor = anchor
	a.text = strings.Join(clusters, "")
	a.cursor = min(max(cursor, 0), len(splitGraphemes(a.text)))
	a.changed = a.text != oldText
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func isWordSpace(cluster string) bool {
	return cluster == " " || cluster == "\t" || cluster == "\n"
}

func selectionRange(anchor, cursor, total int) (int, int, bool) {
	if anchor < 0 || anchor > total || cursor < 0 || cursor > total || anchor == cursor {
		return 0, 0, false
	}
	if anchor < cursor {
		return anchor, cursor, true
	}
	return cursor, anchor, true
}

// linesOf splits clusters into lines, returning each line's clusters and the
// cluster index where each line starts.
func linesOf(clusters []string) ([][]string, []int) {
	lines := [][]string{{}}
	starts := []int{0}
	for i, c := range clusters {
		if c == "\n" {
			lines = append(lines, []string{})
			starts = append(starts, i+1)
			continue
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], c)
	}
	return lines, starts
}

// textRow is one visual row: either a logical line or a wrapped segment.
type textRow struct {
	clusters []string
	start    int // global cluster index of the first cell
	width    int
	last     bool // last visual row of its logical line
}

// textAreaRows lays out clusters into visual rows. With wrap disabled (or a
// non-positive width) each logical line is one row.
func textAreaRows(clusters []string, width int, wrap bool) []textRow {
	lines, starts := linesOf(clusters)
	if !wrap || width <= 0 {
		rows := make([]textRow, len(lines))
		for i, line := range lines {
			rows[i] = textRow{
				clusters: line,
				start:    starts[i],
				width:    clustersWidth(line),
				last:     true,
			}
		}
		return rows
	}
	var rows []textRow
	for li, line := range lines {
		lineStart := starts[li]
		if len(line) == 0 {
			rows = append(rows, textRow{start: lineStart, last: true})
			continue
		}
		var cur []string
		segStart := 0
		curW := 0
		for i, c := range line {
			cw := TextWidth(c)
			if len(cur) > 0 && curW+cw > width {
				rows = append(rows, textRow{
					clusters: cur,
					start:    lineStart + segStart,
					width:    curW,
					last:     false,
				})
				cur = nil
				curW = 0
				segStart = i
			}
			if len(cur) == 0 {
				segStart = i
			}
			cur = append(cur, c)
			curW += cw
		}
		rows = append(rows, textRow{
			clusters: cur,
			start:    lineStart + segStart,
			width:    curW,
			last:     true,
		})
	}
	return rows
}

// rowForCursor returns the visual row and cluster column for cursor.
func rowForCursor(rows []textRow, cursor int) (int, int) {
	for i, row := range rows {
		end := row.start + len(row.clusters)
		if cursor < row.start {
			if i > 0 {
				prev := rows[i-1]
				return i - 1, len(prev.clusters)
			}
			return 0, 0
		}
		if cursor < end {
			return i, cursor - row.start
		}
		if cursor == end && row.last {
			return i, len(row.clusters)
		}
	}
	last := len(rows) - 1
	return last, len(rows[last].clusters)
}

func clusterAtCell(line []string, x int) int {
	if x <= 0 {
		return 0
	}
	cell := 0
	for i, cluster := range line {
		w := TextWidth(cluster)
		if x < cell+w {
			return i
		}
		cell += w
	}
	return len(line)
}

func lineStartIndex(clusters []string, cursor int) int {
	i := min(max(cursor, 0), len(clusters))
	for i > 0 && clusters[i-1] != "\n" {
		i--
	}
	return i
}

func lineEndIndex(clusters []string, cursor int) int {
	i := min(max(cursor, 0), len(clusters))
	for i < len(clusters) && clusters[i] != "\n" {
		i++
	}
	return i
}
