package onyx

// MenuItem is one command in a Menu. Disabled items are drawn muted and are
// skipped by the keyboard.
type MenuItem struct {
	Label    string
	Disabled bool
}

// Menu is a focusable list of commands. Horizontal lays items on one row;
// otherwise each item is a row. Enter, Space, or a click reports Activated.
type Menu struct {
	Disabled   bool
	Items      []MenuItem
	Horizontal bool
	Style      Style

	selected  int
	focused   bool
	activated bool
	changed   bool
}

// Focused reports whether the menu owns focus this frame.
func (m *Menu) Focused() bool { return m.focused }

// Activated reports whether Enter, Space, or a click chose the selected item
// this frame. Read Selected for the item. It resets on the next Draw.
func (m *Menu) Activated() bool { return m.activated }

// Changed reports whether user input moved the selection this frame. It
// resets on the next Draw.
func (m *Menu) Changed() bool { return m.changed }

// Selected returns the selected item index.
func (m *Menu) Selected() int {
	m.clamp()
	return m.selected
}

// SetSelected moves the selection to i, skipping disabled items when it can.
func (m *Menu) SetSelected(i int) {
	m.selected = i
	m.clamp()
	if m.disabledItem(m.selected) {
		m.move(1)
	}
}

func (m *Menu) measure(maxW, maxH int) metrics {
	if m.Horizontal {
		w := 0
		for i, item := range m.Items {
			if i > 0 {
				w += 2
			}
			w += TextWidth(item.Label)
		}
		return metrics{W: min(max(w, 1), maxW), H: min(1, maxH), fixH: true}
	}
	w := 1
	for _, item := range m.Items {
		w = max(w, TextWidth(item.Label))
	}
	return metrics{W: min(w, maxW), H: min(max(len(m.Items), 1), maxH), fixH: true}
}

// Draw claims focus, navigates, and paints the items.
func (m *Menu) Draw(f *Frame, area Rect) {
	m.activated = false
	m.changed = false
	m.clamp()
	if m.disabledItem(m.selected) {
		m.move(1)
	}
	before := m.selected
	if m.Disabled {
		m.focused = false
	} else {
		m.focused = f.Focus(m, area)
		if m.focused {
			m.handleKeys(f, area)
		}
	}
	m.clamp()
	m.changed = m.selected != before
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	if m.Horizontal {
		m.drawRow(f, area)
		return
	}
	m.drawColumn(f, area)
}

func (m *Menu) handleKeys(f *Frame, area Rect) {
	for _, k := range f.Keys() {
		switch {
		case m.Horizontal && (k == KeyLeft || k == 'h'):
			m.move(-1)
			f.ConsumeKey(k)
		case m.Horizontal && (k == KeyRight || k == 'l'):
			m.move(1)
			f.ConsumeKey(k)
		case !m.Horizontal && (k == KeyUp || k == 'k'):
			m.move(-1)
			f.ConsumeKey(k)
		case !m.Horizontal && (k == KeyDown || k == 'j'):
			m.move(1)
			f.ConsumeKey(k)
		case k == KeyHome:
			m.selected = 0
			if m.disabledItem(m.selected) {
				m.move(1)
			}
			f.ConsumeKey(k)
		case k == KeyEnd:
			m.selected = len(m.Items) - 1
			if m.disabledItem(m.selected) {
				m.move(-1)
			}
			f.ConsumeKey(k)
		case k == KeyEnter || k == ' ':
			if !m.disabledItem(m.selected) {
				m.activated = true
			}
			f.ConsumeKey(k)
		}
	}
	mouse := f.Mouse()
	if mouse.Clicked && mouse.Button == ButtonLeft {
		if idx, ok := m.hit(area, mouse.X, mouse.Y); ok && !m.Items[idx].Disabled {
			if idx == m.selected {
				m.activated = true
			}
			m.selected = idx
			f.ConsumeMouse()
		}
	}
}

func (m *Menu) drawColumn(f *Frame, area Rect) {
	buf := f.Buffer()
	rest := mergeStyle(f.Theme().Text, m.Style)
	mouse := f.Mouse()
	for row := range min(len(m.Items), area.Height) {
		item := m.Items[row]
		hovered := mouse.Known && area.Contains(mouse.X, area.Y+row)
		st := m.itemStyle(f, rest, row == m.selected, hovered, item.Disabled)
		buf.PutString(area.X, area.Y+row, item.Label, st)
	}
}

func (m *Menu) drawRow(f *Frame, area Rect) {
	buf := f.Buffer()
	rest := mergeStyle(f.Theme().Text, m.Style)
	mouse := f.Mouse()
	x := area.X
	for i, item := range m.Items {
		if x >= area.X+area.Width {
			break
		}
		if i > 0 {
			x += 2
		}
		w := TextWidth(item.Label)
		hovered := mouse.Known && mouse.Y == area.Y && mouse.X >= x && mouse.X < x+w
		st := m.itemStyle(f, rest, i == m.selected, hovered, item.Disabled)
		buf.PutString(x, area.Y, item.Label, st)
		x += w
	}
}

func (m *Menu) itemStyle(f *Frame, rest Style, selected, hovered, disabled bool) Style {
	if disabled || m.Disabled {
		return resolveWidget(f, rest, false, false, true, false)
	}
	return resolveWidget(f, rest, m.focused && selected, hovered, false, selected && m.focused)
}

func (m *Menu) hit(area Rect, x, y int) (int, bool) {
	if !area.Contains(x, y) || len(m.Items) == 0 {
		return 0, false
	}
	if !m.Horizontal {
		idx := y - area.Y
		if idx < 0 || idx >= len(m.Items) {
			return 0, false
		}
		return idx, true
	}
	if y != area.Y {
		return 0, false
	}
	cx := area.X
	for i, item := range m.Items {
		if i > 0 {
			cx += 2
		}
		w := TextWidth(item.Label)
		if x >= cx && x < cx+w {
			return i, true
		}
		cx += w
	}
	return 0, false
}

func (m *Menu) move(dir int) {
	n := len(m.Items)
	if n == 0 {
		return
	}
	i := m.selected
	for range n {
		i = (i + dir + n) % n
		if !m.Items[i].Disabled {
			m.selected = i
			return
		}
	}
}

func (m *Menu) clamp() {
	if len(m.Items) == 0 {
		m.selected = 0
		return
	}
	m.selected = min(max(m.selected, 0), len(m.Items)-1)
}

func (m *Menu) disabledItem(i int) bool {
	return i >= 0 && i < len(m.Items) && m.Items[i].Disabled
}
