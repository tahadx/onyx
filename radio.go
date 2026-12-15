package onyx

// Radio is a focusable single-choice list. Options are the labels. Up/Down,
// j/k, Home/End, and a click move the choice.
type Radio struct {
	Disabled bool
	Options  []string
	Style    Style

	selected int
	focused  bool
	changed  bool
}

// Focused reports whether the radio group owns focus this frame.
func (r *Radio) Focused() bool { return r.focused }

// Changed reports whether the choice moved this frame. It resets on the next
// Draw.
func (r *Radio) Changed() bool { return r.changed }

// Selected returns the chosen option index.
func (r *Radio) Selected() int {
	r.clamp()
	return r.selected
}

// SetSelected moves the choice to i, clamped into range.
func (r *Radio) SetSelected(i int) {
	r.selected = i
	r.clamp()
}

func (r *Radio) measure(maxW, maxH int) metrics {
	w := 2
	for _, opt := range r.Options {
		w = max(w, TextWidth(opt)+2)
	}
	return metrics{W: min(w, maxW), H: min(max(len(r.Options), 1), maxH), fixH: true}
}

// Draw claims focus, moves the selection, and draws one option per row.
func (r *Radio) Draw(f *Frame, area Rect) {
	r.changed = false
	r.clamp()
	before := r.selected
	if r.Disabled {
		r.focused = false
	} else {
		r.focused = f.Focus(r, area)
		if r.focused {
			for _, k := range f.Keys() {
				switch k {
				case KeyUp, 'k':
					r.selected--
					f.ConsumeKey(k)
				case KeyDown, 'j':
					r.selected++
					f.ConsumeKey(k)
				case KeyHome:
					r.selected = 0
					f.ConsumeKey(k)
				case KeyEnd:
					r.selected = len(r.Options) - 1
					f.ConsumeKey(k)
				}
			}
			m := f.Mouse()
			if m.Clicked && m.Button == ButtonLeft {
				if idx, ok := r.hit(area, m.X, m.Y); ok {
					r.selected = idx
					f.ConsumeMouse()
				}
			}
			r.clamp()
		}
	}
	r.changed = r.selected != before
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	buf := f.Buffer()
	rest := mergeStyle(f.Theme().Accent, r.Style)
	m := f.Mouse()
	for row := range min(len(r.Options), area.Height) {
		mark := "○ "
		selected := row == r.selected
		if selected {
			mark = "● "
		}
		hovered := m.Known && area.Contains(m.X, area.Y+row)
		st := resolveWidget(f, rest, r.focused && selected, hovered && selected, r.Disabled, selected && r.focused)
		buf.PutString(area.X, area.Y+row, mark+r.Options[row], st)
	}
}

func (r *Radio) clamp() {
	if len(r.Options) == 0 {
		r.selected = 0
		return
	}
	r.selected = min(max(r.selected, 0), len(r.Options)-1)
}

func (r *Radio) hit(area Rect, x, y int) (int, bool) {
	if !area.Contains(x, y) {
		return 0, false
	}
	idx := y - area.Y
	if idx < 0 || idx >= len(r.Options) {
		return 0, false
	}
	return idx, true
}
