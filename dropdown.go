package onyx

// Dropdown is a focusable single-choice control. It draws one row until
// Enter, Space, or a click opens it. The option list paints over the frame
// on that same draw and does not change the layout size. Up/Down changes the
// choice while open. Escape, or a click outside the list, closes it.
type Dropdown struct {
	Disabled bool
	Options  []string
	Style    Style

	selected int
	open     bool
	focused  bool
	changed  bool
}

// Focused reports whether the dropdown owns focus this frame.
func (d *Dropdown) Focused() bool { return d.focused }

// Changed reports whether the choice moved this frame. It resets on the next
// Draw.
func (d *Dropdown) Changed() bool { return d.changed }

// Selected returns the chosen option index.
func (d *Dropdown) Selected() int {
	d.clamp()
	return d.selected
}

// SetSelected moves the choice to i, clamped into range.
func (d *Dropdown) SetSelected(i int) {
	d.selected = i
	d.clamp()
}

// Open reports whether the option list is expanded.
func (d *Dropdown) Open() bool { return d.open }

func (d *Dropdown) measure(maxW, maxH int) metrics {
	label := d.label()
	w := max(2, TextWidth(label))
	return metrics{W: min(w, maxW), H: min(1, maxH), fixH: true}
}

// Draw claims focus, updates the open state, and paints the control. The open
// list is an overlay, so a one-row area still shows every option.
func (d *Dropdown) Draw(f *Frame, area Rect) {
	d.changed = false
	d.clamp()
	before := d.selected
	header := Rect{X: area.X, Y: area.Y, Width: area.Width, Height: min(1, area.Height)}
	if d.Disabled || area.Height <= 0 {
		d.focused = false
		d.open = false
	} else {
		d.focused = f.Focus(d, header)
		if !d.focused {
			d.open = false
		} else {
			d.handleKeys(f, area)
		}
		d.clamp()
	}
	d.changed = d.selected != before
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	buf := f.Buffer()
	rest := mergeStyle(f.Theme().Text, d.Style)
	m := f.Mouse()
	hovered := m.Known && header.Contains(m.X, m.Y)
	st := resolveWidget(f, rest, d.focused, hovered, d.Disabled, false)
	buf.PutString(area.X, area.Y, d.label(), st)
	if !d.open || len(d.Options) == 0 {
		return
	}
	list := d.listRect(f.Rect(), header)
	f.Overlay(d, list, func(fr *Frame, _ Rect) {
		if m := fr.Mouse(); m.Clicked && m.Button == ButtonLeft {
			idx := m.Y - list.Y
			if idx >= 0 && idx < len(d.Options) {
				d.selected = idx
				d.open = false
				d.changed = d.selected != before
				fr.ConsumeMouse()
				return
			}
		}
		d.paintList(fr, list)
	})
}

func (d *Dropdown) handleKeys(f *Frame, area Rect) {
	header := Rect{X: area.X, Y: area.Y, Width: area.Width, Height: min(1, area.Height)}
	list := d.listRect(f.Rect(), header)
	for _, k := range f.Keys() {
		switch k {
		case KeyEnter, ' ':
			d.open = !d.open
			f.ConsumeKey(k)
		case KeyEscape:
			if d.open {
				d.open = false
				f.ConsumeKey(k)
			}
		case KeyUp, 'k':
			if d.open {
				d.selected--
				f.ConsumeKey(k)
			}
		case KeyDown, 'j':
			if d.open {
				d.selected++
				f.ConsumeKey(k)
			}
		}
	}
	m := f.Mouse()
	if !m.Clicked || m.Button != ButtonLeft {
		return
	}
	if header.Contains(m.X, m.Y) {
		d.open = !d.open
		f.ConsumeMouse()
		return
	}
	if d.open && !list.Contains(m.X, m.Y) {
		d.open = false
	}
}

func (d *Dropdown) listRect(screen, header Rect) Rect {
	w := header.Width
	for _, opt := range d.Options {
		w = max(w, TextWidth(opt)+2)
	}
	h := len(d.Options)
	if h == 0 || w <= 0 {
		return Rect{}
	}
	y := header.Y + header.Height
	if y+h > screen.Height && header.Y-h >= 0 {
		y = header.Y - h
	}
	y = max(y, screen.Y)
	x := max(header.X, screen.X)
	if x+w > screen.X+screen.Width {
		w = screen.X + screen.Width - x
	}
	return Rect{X: x, Y: y, Width: max(w, 0), Height: h}
}

func (d *Dropdown) paintList(f *Frame, list Rect) {
	rest := mergeStyle(f.Theme().Text, d.Style)
	buf := f.Buffer()
	for row := range len(d.Options) {
		y := list.Y + row
		selected := row == d.selected
		mark := "  "
		if selected {
			mark = "▸ "
		}
		st := resolveWidget(f, rest, false, false, false, selected)
		if selected {
			buf.FillRect(Rect{X: list.X, Y: y, Width: list.Width, Height: 1}, Cell{Sym: " ", Style: st})
		}
		buf.PutString(list.X, y, mark+d.Options[row], st)
	}
}

func (d *Dropdown) label() string {
	mark := "▸ "
	if d.open {
		mark = "▾ "
	}
	if len(d.Options) == 0 {
		return mark + "—"
	}
	d.clamp()
	return mark + d.Options[d.selected]
}

func (d *Dropdown) clamp() {
	if len(d.Options) == 0 {
		d.selected = 0
		return
	}
	d.selected = min(max(d.selected, 0), len(d.Options)-1)
}
