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
	x := max(area.X+(area.Width-TextWidth(b.Label))/2, area.X)
	m := f.Mouse()
	hovered := m.Known && area.Contains(m.X, m.Y)
	rest := mergeStyle(f.Theme().Accent, b.Style)
	st := resolveWidget(f, rest, b.focused, hovered, b.Disabled, false)
	f.Buffer().PutString(x, y, b.Label, st)
}
