package onyx

// Tabs is a horizontal, focusable tab selector. The app owns Labels and
// switches content based on Selected. Selection changes immediately on
// left/right, Home/End, or a left click; read Changed and Activated after
// Frame.Draw.
type Tabs struct {
	Disabled bool
	Labels   []string
	Style    Style

	selected  int
	focused   bool
	changed   bool
	activated bool
}

// Focused reports whether the tabs own focus this frame.
func (t *Tabs) Focused() bool { return t.focused }

// Selected returns the selected tab index, clamped into range.
func (t *Tabs) Selected() int {
	t.clamp()
	return t.selected
}

// SetSelected selects tab i, clamped into range.
func (t *Tabs) SetSelected(i int) {
	t.selected = i
	t.clamp()
}

// Changed reports whether this frame changed the selected tab.
func (t *Tabs) Changed() bool { return t.changed }

// Activated reports whether Enter, Space, or a click activated a tab this
// frame. Read Selected for the tab.
func (t *Tabs) Activated() bool { return t.activated }

func (t *Tabs) clamp() {
	if len(t.Labels) == 0 {
		t.selected = 0
		return
	}
	t.selected = min(max(t.selected, 0), len(t.Labels)-1)
}

func (t *Tabs) measure(maxW, maxH int) metrics {
	w := 0
	for _, label := range t.Labels {
		w += TextWidth(label) + 2
	}
	return metrics{W: min(w, maxW), H: min(1, maxH)}
}

// Draw claims focus, handles navigation, and renders the tab row.
func (t *Tabs) Draw(f *Frame, area Rect) {
	t.changed = false
	t.activated = false
	t.clamp()
	if t.Disabled {
		t.focused = false
	} else {
		t.focused = f.Focus(t, area)
		if t.focused {
			for _, k := range f.Keys() {
				next := t.selected
				switch k {
				case KeyLeft, 'h':
					next--
				case KeyRight, 'l':
					next++
				case KeyHome:
					next = 0
				case KeyEnd:
					next = len(t.Labels) - 1
				case KeyEnter, ' ':
					t.activated = true
					f.ConsumeKey(k)
					continue
				default:
					continue
				}
				f.ConsumeKey(k)
				next = min(max(next, 0), max(0, len(t.Labels)-1))
				if next != t.selected {
					t.selected = next
					t.changed = true
				}
			}
		}
		if m := f.Mouse(); m.Clicked && m.Button == ButtonLeft && area.Contains(m.X, m.Y) {
			if idx, ok := t.hit(area, m.X); ok {
				if idx != t.selected {
					t.selected = idx
					t.changed = true
				}
				t.activated = true
				f.ConsumeMouse()
			}
		}
	}
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	th := f.Theme()
	rest := mergeStyle(th.Muted, t.Style)
	buf := f.Buffer()
	m := f.Mouse()
	x := area.X
	for i, label := range t.Labels {
		text := " " + label + " "
		w := TextWidth(text)
		if x >= area.X+area.Width {
			break
		}
		hovered := m.Known && m.X >= x && m.X < x+w && m.Y == area.Y
		st := resolveWidget(f, rest, t.focused && i == t.selected, hovered, t.Disabled, i == t.selected && !t.Disabled)
		if i == t.selected {
			st.Bold = true
		}
		shown := TruncateText(text, area.X+area.Width-x, "")
		buf.PutString(x, area.Y, shown, st)
		x += w
	}
}

func (t *Tabs) hit(area Rect, mx int) (int, bool) {
	x := area.X
	for i, label := range t.Labels {
		w := TextWidth(label) + 2
		if mx >= x && mx < x+w && x < area.X+area.Width {
			return i, true
		}
		x += w
	}
	return 0, false
}
