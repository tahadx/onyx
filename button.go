package onyx

// Button is a focusable, clickable label. Activate it with Enter, Space, or a
// click.
type Button struct {
	Disabled bool
	Label    string
	// Style overrides the frame theme's Accent slot.
	Style Style

	focused   bool
	activated bool
}

// Focused reports whether the button owns focus this frame.
func (b *Button) Focused() bool { return b.focused }

// Activated reports whether Enter, Space, or a click activated the button this
// frame. It resets on the next Draw.
func (b *Button) Activated() bool { return b.activated }

func (b *Button) measure(maxW, maxH int) metrics {
	w := 0
	if b.Label != "" {
		w = TextWidth(b.Label) + 2
	}
	return metrics{W: min(w, maxW), H: min(1, maxH)}
}

// Draw claims focus, handles activation, and draws the centered label.
func (b *Button) Draw(f *Frame, area Rect) {
	b.activated = false
	if !b.Disabled {
		b.focused = f.Focus(b, area)
		if b.focused {
			for _, k := range f.Keys() {
				if k == KeyEnter || k == ' ' {
					b.activated = true
					f.ConsumeKey(k)
				}
			}
		}
		m := f.Mouse()
		if m.Clicked && m.Button == ButtonLeft && area.Contains(m.X, m.Y) {
			b.activated = true
			f.ConsumeMouse()
		}
	} else {
		b.focused = false
	}
	if b.Label == "" || area.Width <= 0 || area.Height <= 0 {
		return
	}
	y := area.Y
	if area.Height > 1 {
		y = area.Y + (area.Height-1)/2
	}
	m := f.Mouse()
	hovered := m.Known && area.Contains(m.X, m.Y)
	rest := mergeStyle(f.Theme().Accent, b.Style)
	st := resolveWidget(f, rest, b.focused, hovered, b.Disabled, false)
	if rest.BG != ColorReset && !b.Disabled {
		// Filled buttons keep their explicit foreground and background when
		// focused/hovered; use weight and underline as the state cue.
		st = rest
		if b.focused || hovered {
			st.Bold = true
			st.Underline = true
		}
	}
	// A button is a padded pill: its background (when the style sets one)
	// spans the two-cell padding around the label.
	text := " " + b.Label + " "
	w := min(TextWidth(text), area.Width)
	x := max(area.X+(area.Width-w)/2, area.X)
	buf := f.Buffer()
	if w > 0 {
		buf.FillRect(Rect{X: x, Y: y, Width: w, Height: 1}, Cell{Sym: " ", Style: st})
		buf.PutString(x, y, TruncateText(text, w, ""), st)
	}
}
