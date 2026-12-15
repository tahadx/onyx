package onyx

// Table is a focusable grid. The app owns Headers, Rows, and Footer and
// assigns them each frame. Table owns focus and which row is selected.
// Column widths come from the widest cell unless Widths is set. Up/Down,
// j/k, Home/End, PageUp/PageDown, the wheel, and a click move Selected.
// Enter, Space, or a second click on the selected row reports Activated.
type Table struct {
	Disabled bool
	Headers  []string
	Rows     [][]string
	Widths   []int
	// Align sets per-column cell alignment; missing entries default left.
	Align []Alignment
	// Footer is an optional pinned summary row drawn at the bottom.
	Footer      []string
	FooterStyle Style
	Style       Style
	HeaderStyle Style

	selected  int
	focused   bool
	activated bool
	changed   bool
}

// Focused reports whether the table owns focus this frame.
func (t *Table) Focused() bool { return t.focused }

// Activated reports whether Enter, Space, or a click activated the selected
// row this frame. It resets on the next Draw.
func (t *Table) Activated() bool { return t.activated }

// Changed reports whether user input moved the selected row this frame. It
// resets on the next Draw.
func (t *Table) Changed() bool { return t.changed }

// Selected returns the selected row index.
func (t *Table) Selected() int {
	t.clamp()
	return t.selected
}

// SetSelected moves the selection to i, clamped into range.
func (t *Table) SetSelected(i int) {
	t.selected = i
	t.clamp()
}

func (t *Table) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

// Draw claims focus, navigates the rows, and draws the visible window.
func (t *Table) Draw(f *Frame, area Rect) {
	t.activated = false
	t.changed = false
	t.clamp()
	before := t.selected
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	if t.Disabled {
		t.focused = false
	} else {
		t.focused = f.Focus(t, area)
		if t.focused {
			t.handleKeys(f, area)
			t.clamp()
		}
	}
	t.changed = t.selected != before
	buf := f.Buffer()
	th := f.Theme()
	widths := t.fitWidths(area.Width)
	headerStyle := mergeStyle(th.Muted, t.Style)
	headerStyle = mergeStyle(headerStyle, t.HeaderStyle)
	headerStyle.Bold = true
	y := area.Y
	if len(t.Headers) > 0 && y < area.Y+area.Height {
		t.renderRow(area, widths, t.Headers, y, headerStyle, buf)
		y++
	}
	bottom := area.Y + area.Height
	footerStyle := mergeStyle(mergeStyle(th.Muted, t.Style), t.FooterStyle)
	if len(t.Footer) > 0 && bottom > y {
		bottom--
		t.renderRow(area, widths, t.Footer, bottom, footerStyle, buf)
	}
	rows := max(bottom-y, 0)
	offset := listOffset(rows, len(t.Rows), t.selected)
	rest := mergeStyle(th.Text, t.Style)
	for row := range rows {
		idx := offset + row
		if idx >= len(t.Rows) {
			break
		}
		st := rest
		if t.Disabled {
			st = resolveWidget(f, rest, false, false, true, false)
		} else if idx == t.selected {
			st = resolveWidget(f, rest, t.focused, false, false, true)
			buf.FillRect(Rect{X: area.X, Y: y + row, Width: area.Width, Height: 1}, Cell{Sym: " ", Style: st})
		}
		t.renderRow(area, widths, t.Rows[idx], y+row, st, buf)
	}
}

func (t *Table) handleKeys(f *Frame, area Rect) {
	_, bodyH := t.body(area)
	page := max(bodyH-1, 1)
	for _, k := range f.Keys() {
		switch k {
		case KeyUp, 'k':
			t.selected--
			f.ConsumeKey(k)
		case KeyDown, 'j':
			t.selected++
			f.ConsumeKey(k)
		case KeyPageUp:
			t.selected -= page
			f.ConsumeKey(k)
		case KeyPageDown:
			t.selected += page
			f.ConsumeKey(k)
		case KeyHome:
			t.selected = 0
			f.ConsumeKey(k)
		case KeyEnd:
			t.selected = len(t.Rows) - 1
			f.ConsumeKey(k)
		case KeyEnter, ' ':
			if len(t.Rows) > 0 {
				t.activated = true
			}
			f.ConsumeKey(k)
		}
	}
	m := f.Mouse()
	if m.Clicked && m.Button == ButtonLeft {
		if idx, ok := t.hit(area, m.X, m.Y); ok {
			if idx == t.selected {
				t.activated = true
			}
			t.selected = idx
			f.ConsumeMouse()
		}
	}
	if m.Known && area.Contains(m.X, m.Y) {
		t.selected -= f.takeWheel()
	}
}

func (t *Table) body(area Rect) (top, height int) {
	top = area.Y
	bottom := area.Y + area.Height
	if len(t.Headers) > 0 && top < bottom {
		top++
	}
	if len(t.Footer) > 0 && bottom > top {
		bottom--
	}
	return top, max(bottom-top, 0)
}

func (t *Table) hit(area Rect, x, y int) (int, bool) {
	if !area.Contains(x, y) {
		return 0, false
	}
	top, height := t.body(area)
	if y < top || y >= top+height {
		return 0, false
	}
	idx := listOffset(height, len(t.Rows), t.selected) + (y - top)
	if idx < 0 || idx >= len(t.Rows) {
		return 0, false
	}
	return idx, true
}

func (t *Table) clamp() {
	if len(t.Rows) == 0 {
		t.selected = 0
		return
	}
	t.selected = min(max(t.selected, 0), len(t.Rows)-1)
}

func (t *Table) renderRow(area Rect, widths []int, cells []string, y int, st Style, buf *Buffer) {
	x := area.X
	for i, w := range widths {
		if x >= area.X+area.Width {
			break
		}
		var cell string
		if i < len(cells) {
			cell = cells[i]
		}
		if TextWidth(cell) > w {
			cell = TruncateText(cell, w, "…")
		}
		cellW := TextWidth(cell)
		align := AlignLeft
		if i < len(t.Align) {
			align = t.Align[i]
		}
		offset := 0
		switch align {
		case AlignCenter:
			offset = (w - cellW) / 2
		case AlignRight:
			offset = w - cellW
		}
		offset = max(offset, 0)
		if x+offset+cellW <= area.X+area.Width {
			buf.PutString(x+offset, y, cell, st)
		}
		x += w
		if i < len(widths)-1 && x < area.X+area.Width {
			buf.Put(x, y, Cell{Sym: " ", Style: st})
			x++
		}
	}
}

func (t *Table) fitWidths(limit int) []int {
	n := len(t.Headers)
	for _, row := range t.Rows {
		n = max(n, len(row))
	}
	var widths []int
	if len(t.Widths) == n {
		widths = append([]int(nil), t.Widths...)
	} else {
		widths = make([]int, n)
		for i := range n {
			if i < len(t.Headers) {
				widths[i] = TextWidth(t.Headers[i])
			}
			for _, row := range t.Rows {
				if i < len(row) {
					widths[i] = max(widths[i], TextWidth(row[i]))
				}
			}
		}
	}
	if len(widths) == 0 {
		return widths
	}
	avail := max(limit-(len(widths)-1), 1)
	total := 0
	for _, w := range widths {
		total += w
	}
	if total <= avail {
		return widths
	}
	remaining := avail
	for i, w := range widths {
		v := w * avail / total
		widths[i] = v
		remaining -= v
	}
	for i := range widths {
		if remaining <= 0 {
			break
		}
		widths[i]++
		remaining--
	}
	return widths
}
