package onyx

// ListItem is one row of a List. ID keeps selection stable when rows change;
// leave it empty to select by index. Style overrides the list's ink for this
// row.
type ListItem struct {
	ID    string
	Text  string
	Style Style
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
}

// Focused reports whether the list owns focus this frame.
func (l *List) Focused() bool { return l.focused }

// Activated reports whether Enter, Space, or a click activated a row this
// frame. Read Selected for the row.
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

// Draw claims focus, navigates the list, and draws the visible rows.
func (l *List) Draw(f *Frame, area Rect) {
	l.activated = false
	l.changed = false
	l.syncSelection()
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
					l.activated = true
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
	if area.Height <= 0 || area.Width <= 0 {
		return
	}
	th := f.Theme()
	offset := listOffset(area.Height, len(l.Items), l.selected)
	sym := l.HighlightSymbol
	if sym == "" {
		sym = "▸"
	}
	for row := range area.Height {
		idx := offset + row
		if idx >= len(l.Items) {
			break
		}
		item := l.Items[idx]
		y := area.Y + row
		rest := mergeStyle(th.Text, l.Style)
		rest = mergeStyle(rest, item.Style)
		switch {
		case l.Disabled:
			st := resolveWidget(f, rest, false, false, true, false)
			buf.PutString(area.X, y, item.Text, st)
		case idx == l.selected && l.focused:
			st := resolveWidget(f, rest, false, false, false, true)
			buf.Put(area.X, y, Cell{Sym: sym, Style: st})
			buf.PutString(area.X+TextWidth(sym)+1, y, item.Text, st)
		default:
			buf.PutString(area.X, y, item.Text, rest)
		}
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
	if area.Height <= 0 || !area.Contains(x, y) {
		return 0, false
	}
	idx := listOffset(area.Height, len(l.Items), l.selected) + (y - area.Y)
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
