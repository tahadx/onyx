package onyx

// ListItem is one row of a List. ID keeps selection stable when rows change;
// leave it empty to select by index. Style overrides the list's ink for this
// row.
//
// The optional rich fields make a two-line row: Prefix is a leading glyph or
// status icon, Spans renders inline styled title content instead of Text,
// Suffix is right-aligned metadata on the title line, and Detail (or
// DetailSpans) is a muted second line. Items without rich fields render as
// compact single-line rows exactly like before.
type ListItem struct {
	ID    string
	Text  string
	Style Style

	// Spans, when non-empty, renders styled inline runs instead of Text.
	Spans []Span
	// Prefix is a leading glyph or badge drawn before the title.
	Prefix      string
	PrefixStyle Style
	// Suffix is right-aligned metadata on the first line.
	Suffix      string
	SuffixStyle Style
	// Detail is an optional muted second line; DetailSpans overrides it.
	Detail      string
	DetailStyle Style
	DetailSpans []Span
}

// List is a selectable, scrollable list of rows. The app owns the rows and
// assigns Items each frame; List owns only focus, selection, and scroll state.
type List struct {
	Disabled bool
	// Items are the visible rows, supplied by the app each frame.
	Items []ListItem
	Style Style
	// HighlightSymbol prefixes the selected row; zero uses "▸".
	HighlightSymbol string

	selected   int
	selectedID string
	focused    bool
	activated  bool
	changed    bool
	top        int // first visible content line
}

// Focused reports whether the list owns focus this frame.
func (l *List) Focused() bool { return l.focused }

// Activated reports whether Enter, Space or a click activated the selected
// row this frame. Read Selected for the row.
func (l *List) Activated() bool { return l.activated }

// Changed reports whether user input moved the selection this frame. It
// resets on the next Draw.
func (l *List) Changed() bool { return l.changed }

// Selected returns the selected row index.
func (l *List) Selected() int {
	l.syncSelection()
	return l.selected
}

// SetSelected moves the selection to i, clamped into range.
func (l *List) SetSelected(i int) {
	l.selected = i
	l.clamp()
	l.rememberID()
}

func (l *List) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

func (l *List) rich(item ListItem) bool {
	return item.Prefix != "" || item.Suffix != "" || item.Detail != "" ||
		len(item.Spans) > 0 || len(item.DetailSpans) > 0 ||
		!item.PrefixStyle.isZero() || !item.SuffixStyle.isZero() || !item.DetailStyle.isZero()
}

func listItemHeight(item ListItem) int {
	if item.Detail != "" || len(item.DetailSpans) > 0 {
		return 2
	}
	return 1
}

func listLayout(items []ListItem) (starts, heights []int, total int) {
	starts = make([]int, len(items))
	heights = make([]int, len(items))
	for i, item := range items {
		starts[i] = total
		heights[i] = listItemHeight(item)
		total += heights[i]
	}
	return starts, heights, total
}

// Draw claims focus, navigates the list, and draws the visible rows.
func (l *List) Draw(f *Frame, area Rect) {
	l.activated = false
	l.changed = false
	l.syncSelection()
	starts, heights, total := listLayout(l.Items)
	if l.Disabled {
		l.focused = false
	} else {
		l.focused = f.Focus(l, area)
		if l.focused {
			before := l.selected
			for _, k := range f.Keys() {
				switch k {
				case KeyUp, 'k':
					l.selected--
					f.ConsumeKey(k)
				case KeyDown, 'j':
					l.selected++
					f.ConsumeKey(k)
				case KeyPageUp:
					l.selected -= max(area.Height-1, 1)
					f.ConsumeKey(k)
				case KeyPageDown:
					l.selected += max(area.Height-1, 1)
					f.ConsumeKey(k)
				case KeyHome:
					l.selected = 0
					f.ConsumeKey(k)
				case KeyEnd:
					l.selected = len(l.Items) - 1
					f.ConsumeKey(k)
				case KeyEnter, ' ':
					if len(l.Items) > 0 {
						l.activated = true
					}
					f.ConsumeKey(k)
				}
			}
			m := f.Mouse()
			if m.Clicked && m.Button == ButtonLeft {
				if idx, ok := l.hit(area, m.X, m.Y); ok {
					if idx == l.selected {
						l.activated = true
					}
					l.selected = idx
					f.ConsumeMouse()
				}
			}
			if m.Known && area.Contains(m.X, m.Y) {
				l.selected -= f.takeWheel()
			}
			l.clamp()
			l.changed = l.selected != before
			if l.selected != before || l.selectedID == "" {
				l.rememberID()
			}
		}
	}
	buf := f.Buffer()
	if area.Height <= 0 || area.Width <= 0 || len(l.Items) == 0 {
		return
	}
	th := f.Theme()
	if l.selected >= 0 && l.selected < len(l.Items) {
		selStart := starts[l.selected]
		selH := heights[l.selected]
		if selH >= area.Height {
			l.top = selStart
		} else {
			if selStart < l.top {
				l.top = selStart
			}
			if selStart+selH > l.top+area.Height {
				l.top = selStart + selH - area.Height
			}
		}
	}
	l.top = min(max(l.top, 0), max(total-area.Height, 0))

	sym := l.HighlightSymbol
	if sym == "" {
		sym = "▸"
	}
	prefixW := 0
	for _, item := range l.Items {
		if l.rich(item) && item.Prefix != "" {
			prefixW = max(prefixW, TextWidth(item.Prefix)+1)
		}
	}
	hoverIdx := -1
	if m := f.Mouse(); m.Known && !l.Disabled && area.Contains(m.X, m.Y) {
		line := l.top + (m.Y - area.Y)
		if line >= 0 && line < total {
			hoverIdx = listItemAt(starts, heights, line)
		}
	}
	for yOff := 0; yOff < area.Height; {
		line := l.top + yOff
		if line >= total {
			break
		}
		idx := listItemAt(starts, heights, line)
		lineInItem := line - starts[idx]
		y := area.Y + yOff
		l.drawItemLine(f, buf, th, area, y, idx, lineInItem, sym, prefixW, idx == hoverIdx)
		yOff++
	}
}

func listItemAt(starts, heights []int, line int) int {
	lo, hi := 0, len(starts)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		if line < starts[mid] {
			hi = mid - 1
		} else if line >= starts[mid]+heights[mid] {
			lo = mid + 1
		} else {
			return mid
		}
	}
	return len(starts) - 1
}

func withBG(st Style, bg Color) Style {
	if bg != ColorReset && st.BG == ColorReset {
		st.BG = bg
	}
	return st
}

func drawSpanLine(buf *Buffer, x, y, maxW int, base Style, spans []Span) {
	if maxW <= 0 {
		return
	}
	lines := (Text{Spans: spans}).richLines(maxW, base)
	if len(lines) == 0 {
		return
	}
	line := lines[0]
	if line.width <= maxW {
		px := x
		for _, c := range line.clusters {
			w := TextWidth(c.text)
			if w == 0 {
				continue
			}
			buf.Put(px, y, Cell{Sym: c.text, Style: c.style})
			px += w
		}
		return
	}
	limit := max(maxW-1, 0)
	px := x
	for _, c := range line.clusters {
		w := TextWidth(c.text)
		if w == 0 {
			continue
		}
		if px-x+w > limit {
			break
		}
		buf.Put(px, y, Cell{Sym: c.text, Style: c.style})
		px += w
	}
	if maxW > 0 {
		buf.PutString(x+limit, y, "…", base)
	}
}

func (l *List) drawItemLine(f *Frame, buf *Buffer, th Theme, area Rect, y, idx, lineInItem int, sym string, prefixW int, hovered bool) {
	item := l.Items[idx]
	selected := idx == l.selected && l.focused && !l.Disabled
	selBG := ColorReset
	if selected {
		selBG = th.Selection.BG
	} else if hovered && !l.Disabled {
		selBG = th.SurfaceAlt
	}
	if selBG != ColorReset {
		buf.FillRect(Rect{X: area.X, Y: y, Width: area.Width, Height: 1}, Cell{Sym: " ", Style: Style{BG: selBG}})
	}
	rest := mergeStyle(th.Text, l.Style)
	rest = mergeStyle(rest, item.Style)
	if !l.rich(item) {
		if lineInItem != 0 {
			return
		}
		switch {
		case l.Disabled:
			st := resolveWidget(f, rest, false, false, true, false)
			st = withBG(st, selBG)
			buf.PutString(area.X, y, item.Text, st)
		case selected:
			st := resolveWidget(f, rest, false, false, false, true)
			buf.Put(area.X, y, Cell{Sym: sym, Style: st})
			buf.PutString(area.X+TextWidth(sym)+1, y, item.Text, st)
		default:
			buf.PutString(area.X, y, item.Text, withBG(rest, selBG))
		}
		return
	}

	// Rich two-line-capable row.
	titleStyle := rest
	if l.Disabled {
		titleStyle = resolveWidget(f, rest, false, false, true, false)
	} else if selected {
		titleStyle = resolveWidget(f, rest, false, false, false, true)
	}
	prefixStyle := mergeStyle(rest, item.PrefixStyle)
	if l.Disabled {
		prefixStyle = resolveWidget(f, prefixStyle, false, false, true, false)
	}
	suffixStyle := mergeStyle(mergeStyle(th.Muted, l.Style), item.SuffixStyle)
	detailStyle := mergeStyle(mergeStyle(th.Muted, l.Style), item.DetailStyle)
	if l.Disabled {
		suffixStyle = resolveWidget(f, suffixStyle, false, false, true, false)
		detailStyle = resolveWidget(f, detailStyle, false, false, true, false)
	}

	if lineInItem == 0 {
		if selected {
			mark := mergeStyle(rest, th.Accent)
			mark.Bold = true
			mark = withBG(mark, selBG)
			buf.PutString(area.X, y, TruncateText(sym, 2, ""), mark)
		}
		contentX := area.X + 2
		if item.Prefix != "" {
			buf.PutString(contentX, y, TruncateText(item.Prefix, prefixW-1, ""), withBG(prefixStyle, selBG))
		}
		textX := contentX + prefixW
		maxX := area.X + area.Width
		suffixX := maxX
		if item.Suffix != "" {
			sw := min(TextWidth(item.Suffix), max(maxX-textX-2, 0))
			if sw > 0 {
				suffixX = maxX - sw
				text := TruncateText(item.Suffix, sw, "…")
				buf.PutString(suffixX, y, text, withBG(suffixStyle, selBG))
			}
		}
		titleMax := suffixX - 1 - textX
		if item.Suffix == "" {
			titleMax = maxX - textX
		}
		if titleMax > 0 {
			titleBase := withBG(titleStyle, selBG)
			if len(item.Spans) > 0 {
				drawSpanLine(buf, textX, y, titleMax, titleBase, item.Spans)
			} else if item.Text != "" {
				buf.PutString(textX, y, TruncateText(item.Text, titleMax, "…"), titleBase)
			}
		}
		return
	}
	// Detail line.
	textX := area.X + 2 + prefixW
	maxW := area.X + area.Width - textX
	if maxW <= 0 {
		return
	}
	detailBase := withBG(detailStyle, selBG)
	if len(item.DetailSpans) > 0 {
		drawSpanLine(buf, textX, y, maxW, detailBase, item.DetailSpans)
	} else if item.Detail != "" {
		buf.PutString(textX, y, TruncateText(item.Detail, maxW, "…"), detailBase)
	}
}

func (l *List) clamp() {
	if len(l.Items) == 0 {
		l.selected = 0
		return
	}
	l.selected = min(max(l.selected, 0), len(l.Items)-1)
}

func (l *List) rememberID() {
	if l.selected >= 0 && l.selected < len(l.Items) {
		l.selectedID = l.Items[l.selected].ID
	} else {
		l.selectedID = ""
	}
}

func (l *List) syncSelection() {
	if l.selectedID != "" {
		for i := range l.Items {
			if l.Items[i].ID == l.selectedID {
				l.selected = i
				return
			}
		}
		l.selectedID = ""
	}
	l.clamp()
	l.rememberID()
}

func (l *List) hit(area Rect, x, y int) (int, bool) {
	if area.Height <= 0 || !area.Contains(x, y) || len(l.Items) == 0 {
		return 0, false
	}
	starts, heights, total := listLayout(l.Items)
	line := l.top + (y - area.Y)
	if line < 0 || line >= total {
		return 0, false
	}
	idx := listItemAt(starts, heights, line)
	if idx < 0 || idx >= len(l.Items) {
		return 0, false
	}
	return idx, true
}

func listOffset(height, n, sel int) int {
	if height <= 0 {
		return 0
	}
	offset := 0
	if sel >= height {
		offset = sel - height + 1
	}
	return min(max(offset, 0), max(n-height, 0))
}
