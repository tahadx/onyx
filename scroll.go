package onyx

// Scroll is a vertically scrolling viewport for a naturally sized child, such
// as a Column of Text rows. The app owns the child. Scroll owns the row
// offset: it clamps it to the content, moves it with the mouse wheel while the
// pointer is over it, and scrolls a focused descendant into view when focus
// moves into it. Widgets that manage their own scrolling (List, TextArea) fill
// the viewport directly instead of needing a Scroll.
type Scroll struct {
	Child Widget
	// Disabled ignores user scrolling (mouse wheel and keys). SetOffset still
	// moves the view.
	Disabled bool
	// Focusable makes the viewport itself a focus target and enables keyboard
	// scrolling while it has focus. Leave false when descendants own focus.
	Focusable bool
	// Scrollbar reserves the rightmost column for a vertical scrollbar when the
	// viewport is at least 12 columns wide and 2 rows tall.
	Scrollbar bool

	offset    int
	contentH  int
	visibleH  int
	lastFocus Widget
	focused   bool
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

// Focused reports whether the viewport owned focus this frame.
func (s *Scroll) Focused() bool { return s.focused }

func (s *Scroll) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

// Draw measures Child, clamps Offset, reveals a newly focused descendant,
// handles wheel and keyboard scrolling, and draws the visible window clipped
// to area. When Scrollbar is set, the last column draws a scroll position bar
// and the content wraps one column narrower.
func (s *Scroll) Draw(f *Frame, area Rect) {
	s.focused = false
	if s.Child == nil || area.Width <= 0 || area.Height <= 0 {
		return
	}
	inner := area
	showBar := s.Scrollbar && area.Width >= 12 && area.Height >= 2
	if showBar {
		inner.Width = area.Width - 1
	}
	if s.Focusable && !s.Disabled {
		s.focused = f.Focus(s, area)
	}
	const maxContentHeight = 1 << 24
	m := measureWidget(s.Child, inner.Width, maxContentHeight)
	if m.growH {
		// The child manages its own height or scrolling (for example a List).
		s.offset = 0
		s.contentH = inner.Height
		s.visibleH = inner.Height
		s.Child.Draw(f, inner)
		return
	}
	contentH := max(m.H, 0)
	s.contentH = contentH
	s.visibleH = inner.Height
	maxOffset := max(contentH-inner.Height, 0)
	if s.focused {
		s.handleKeys(f, inner.Height, maxOffset)
	}
	s.offset = min(max(s.offset, 0), maxOffset)
	s.revealFocus(f, inner, contentH)
	drawH := max(contentH, inner.Height)
	rect := Rect{X: inner.X, Y: inner.Y - s.offset, Width: inner.Width, Height: drawH}
	buf := f.Buffer()
	buf.PushClip(inner)
	s.Child.Draw(f, rect)
	buf.PopClip()
	if !s.Disabled {
		if mm := f.Mouse(); mm.Known && inner.Contains(mm.X, mm.Y) {
			if w := f.takeWheel(); w != 0 {
				s.offset = min(max(s.offset-w, 0), maxOffset)
			}
		}
	}
	if showBar && (maxOffset > 0 || s.focused) {
		s.drawScrollbar(f, area, maxOffset)
	}
}

// handleKeys scrolls the viewport with vim and paging keys while focused.
func (s *Scroll) handleKeys(f *Frame, height, maxOffset int) {
	page := max(height-2, 1)
	half := max(page/2, 1)
	for _, k := range f.Keys() {
		switch k {
		case KeyDown, 'j':
			s.offset++
		case KeyUp, 'k':
			s.offset--
		case KeyPageDown:
			s.offset += page
		case KeyPageUp:
			s.offset -= page
		case Ctrl('d'):
			s.offset += half
		case Ctrl('u'):
			s.offset -= half
		case KeyHome:
			s.offset = 0
		case KeyEnd:
			s.offset = maxOffset
		default:
			continue
		}
		s.offset = min(max(s.offset, 0), maxOffset)
		f.ConsumeKey(k)
	}
}

// scrollBlockGlyphs index the bottom-aligned block glyphs by eighths filled.
var scrollBlockGlyphs = [9]string{"", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

func (s *Scroll) drawScrollbar(f *Frame, area Rect, maxOffset int) {
	buf := f.Buffer()
	th := f.Theme()
	x := area.X + area.Width - 1
	trackStyle := th.borderMutedStyle()
	if s.focused {
		trackStyle = th.Border
	}
	for y := area.Y; y < area.Y+area.Height; y++ {
		buf.Put(x, y, Cell{Sym: "│", Style: trackStyle})
	}
	thumbStyle := th.Muted
	if s.focused {
		thumbStyle = th.Accent
		thumbStyle.Bold = true
	}
	if maxOffset <= 0 {
		for i := 0; i < area.Height; i++ {
			buf.Put(x, area.Y+i, Cell{Sym: "▐", Style: thumbStyle})
		}
		return
	}

	// Work in eighths of a cell so the thumb moves as soon as one line
	// scrolls, even when the content is much taller than the viewport.
	const steps = 8
	h := area.Height
	subH := h * steps
	thumbSub := max(subH*h/(h+maxOffset), steps)
	if thumbSub > subH {
		thumbSub = subH
	}
	maxTop := subH - thumbSub
	topSub := 0
	if maxTop > 0 {
		off := min(max(s.offset, 0), maxOffset)
		if off > 0 {
			topSub = (maxTop*off + maxOffset - 1) / maxOffset
		}
	}
	startRow := topSub / steps
	endRow := min((topSub+thumbSub-1)/steps, h-1)
	for r := startRow; r <= endRow; r++ {
		rowStart := r * steps
		rowEnd := rowStart + steps
		a := max(topSub, rowStart)
		b := min(topSub+thumbSub, rowEnd)
		if b <= a {
			continue
		}
		y := area.Y + r
		switch {
		case a == rowStart && b == rowEnd:
			buf.Put(x, y, Cell{Sym: "█", Style: thumbStyle})
		case b == rowEnd:
			// Thumb starts partway down this cell and continues below it.
			buf.Put(x, y, Cell{Sym: scrollBlockGlyphs[rowEnd-a], Style: thumbStyle})
		case a == rowStart:
			// Thumb ends partway down this cell: fill from the top by
			// swapping the cell background and the lower block's ink.
			bg := buf.Get(x, y).Style.BG
			if bg == ColorReset {
				bg = th.Background
			}
			buf.Put(x, y, Cell{
				Sym:   scrollBlockGlyphs[rowEnd-b],
				Style: Style{FG: bg, BG: thumbStyle.FG, Bold: thumbStyle.Bold},
			})
		default:
			buf.Put(x, y, Cell{Sym: "█", Style: thumbStyle})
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
