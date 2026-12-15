package onyx

// Scroll is a vertically scrolling viewport for a naturally sized child, such
// as a Column of Text rows. The app owns the child. Scroll owns the row
// offset: it clamps it to the content, moves it with the mouse wheel while the
// pointer is over it, and scrolls a focused descendant into view when focus
// moves into it. Widgets that manage their own scrolling (List, TextArea) fill
// the viewport directly instead of needing a Scroll.
type Scroll struct {
	Child Widget
	// Disabled ignores the mouse wheel. SetOffset still moves the view.
	Disabled bool

	offset    int
	contentH  int
	visibleH  int
	lastFocus Widget
}

// Offset returns the number of rows scrolled past the top of the child.
func (s *Scroll) Offset() int { return s.offset }

// SetOffset scrolls to n rows past the top. Draw clamps it to the content.
func (s *Scroll) SetOffset(n int) { s.offset = n }

// ContentHeight returns the measured height of the child in the last Draw.
func (s *Scroll) ContentHeight() int { return s.contentH }

// VisibleHeight returns the viewport height in the last Draw.
func (s *Scroll) VisibleHeight() int { return s.visibleH }

// MaxOffset returns the largest valid offset in the last Draw.
func (s *Scroll) MaxOffset() int { return max(s.contentH-s.visibleH, 0) }

func (s *Scroll) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

// Draw measures Child, clamps Offset, reveals a newly focused descendant,
// handles the mouse wheel, and draws the visible window clipped to area.
func (s *Scroll) Draw(f *Frame, area Rect) {
	if s.Child == nil || area.Width <= 0 || area.Height <= 0 {
		return
	}
	const maxContentHeight = 1 << 24
	m := measureWidget(s.Child, area.Width, maxContentHeight)
	if m.growH {
		// The child manages its own height or scrolling (for example a List).
		s.offset = 0
		s.contentH = area.Height
		s.visibleH = area.Height
		s.Child.Draw(f, area)
		return
	}
	contentH := max(m.H, 0)
	s.contentH = contentH
	s.visibleH = area.Height
	maxOffset := max(contentH-area.Height, 0)
	s.offset = min(max(s.offset, 0), maxOffset)
	s.revealFocus(f, area, contentH)
	drawH := max(contentH, area.Height)
	rect := Rect{X: area.X, Y: area.Y - s.offset, Width: area.Width, Height: drawH}
	buf := f.Buffer()
	buf.PushClip(area)
	s.Child.Draw(f, rect)
	buf.PopClip()
	if !s.Disabled {
		if mm := f.Mouse(); mm.Known && area.Contains(mm.X, mm.Y) {
			if w := f.takeWheel(); w != 0 {
				s.offset = min(max(s.offset-w, 0), maxOffset)
			}
		}
	}
}

func (s *Scroll) revealFocus(f *Frame, area Rect, contentH int) {
	if f.focusID == s.lastFocus {
		return
	}
	oldOffset := s.offset
	content := Rect{X: area.X, Y: area.Y - oldOffset, Width: area.Width, Height: contentH}
	for _, r := range f.regions {
		if r.w != f.focusID {
			continue
		}
		if r.layer < f.modalFloor {
			continue
		}
		if r.area.Y < content.Y || r.area.Y >= content.Y+content.Height ||
			r.area.X < content.X || r.area.X >= content.X+content.Width {
			s.lastFocus = nil
			return
		}
		row := r.area.Y - content.Y
		height := max(r.area.Height, 1)
		switch {
		case row < s.offset:
			s.offset = row
		case row+height > s.offset+area.Height:
			s.offset = row + height - area.Height
			if height >= area.Height {
				s.offset = row
			}
		}
		s.offset = min(max(s.offset, 0), max(contentH-area.Height, 0))
		s.lastFocus = f.focusID
		return
	}
	if f.focusID == nil {
		s.lastFocus = nil
	}
}
