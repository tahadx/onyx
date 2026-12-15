package onyx

// Checkbox is a focusable on/off toggle. Toggle it with Enter, Space, or a
// click.
type Checkbox struct {
	Disabled bool
	Label    string
	// Style overrides the frame theme's Accent slot.
	Style Style

	checked bool
	focused bool
	changed bool
}

// Focused reports whether the checkbox owns focus this frame.
func (c *Checkbox) Focused() bool { return c.focused }

// Changed reports whether Enter, Space, or a click toggled the checkbox this
// frame. It resets on the next Draw.
func (c *Checkbox) Changed() bool { return c.changed }

// Checked reports whether the box is on.
func (c *Checkbox) Checked() bool { return c.checked }

// SetChecked sets the box without reporting Changed.
func (c *Checkbox) SetChecked(on bool) { c.checked = on }

func (c *Checkbox) measure(maxW, maxH int) metrics {
	w := 2
	if c.Label != "" {
		w += TextWidth(c.Label)
	}
	return metrics{W: min(w, maxW), H: min(1, maxH)}
}

// Draw claims focus, handles toggling, and draws the box and label.
func (c *Checkbox) Draw(f *Frame, area Rect) {
	c.changed = false
	if c.Disabled {
		c.focused = false
	} else {
		c.focused = f.Focus(c, area)
		if c.focused {
			for _, k := range f.Keys() {
				if k == KeyEnter || k == ' ' {
					c.checked = !c.checked
					c.changed = true
					f.ConsumeKey(k)
				}
			}
		}
		m := f.Mouse()
		if m.Clicked && m.Button == ButtonLeft && area.Contains(m.X, m.Y) {
			c.checked = !c.checked
			c.changed = true
			f.ConsumeMouse()
		}
	}
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	box := "☐ "
	if c.checked {
		box = "☑ "
	}
	m := f.Mouse()
	hovered := m.Known && area.Contains(m.X, m.Y)
	rest := mergeStyle(f.Theme().Accent, c.Style)
	st := resolveWidget(f, rest, c.focused, hovered, c.Disabled, false)
	buf := f.Buffer()
	buf.PutString(area.X, area.Y, box, st)
	if c.Label != "" {
		buf.PutString(area.X+2, area.Y, c.Label, st)
	}
}
