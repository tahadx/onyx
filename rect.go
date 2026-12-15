package onyx

// Point is a cell coordinate: the column X and the row Y.
type Point struct {
	X, Y int
}

// Rect is an axis-aligned cell rectangle: origin (X, Y) plus Width and
// Height. Coordinates are zero-based, and a rect is empty when either
// dimension is zero or negative.
type Rect struct {
	X, Y, Width, Height int
}

// NewRect returns Rect{X: x, Y: y, Width: w, Height: h}.
func NewRect(x, y, w, h int) Rect {
	return Rect{X: x, Y: y, Width: w, Height: h}
}

// Contains reports whether (x, y) lies inside the rect.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

// Intersection returns the overlap between r and o; an empty rect when they
// do not overlap.
func (r Rect) Intersection(o Rect) Rect {
	x := max(r.X, o.X)
	y := max(r.Y, o.Y)
	w := min(r.X+r.Width, o.X+o.Width) - x
	h := min(r.Y+r.Height, o.Y+o.Height) - y
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return Rect{X: x, Y: y, Width: w, Height: h}
}

// Center returns the cell closest to the middle of r. For odd dimensions it
// is the exact middle cell; for even dimensions the tie rounds left and up,
// so Width/2 and Height/2 off the origin. Empty and degenerate rects return
// their top-left corner.
func (r Rect) Center() Point {
	return Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2}
}

// Centered returns a w by h rect centered inside r, for modal dialogs and
// overlays. Oversized dimensions produce a rect at the origin.
func (r Rect) Centered(w, h int) Rect {
	return Rect{
		X:      r.X + (r.Width-w)/2,
		Y:      r.Y + (r.Height-h)/2,
		Width:  w,
		Height: h,
	}
}

// Inset returns r shrunk by n cells on every side. A negative n grows the
// rect. Dimensions clamp to zero, so the rect never inverts.
func (r Rect) Inset(n int) Rect {
	return r.InsetXY(n, n)
}

// InsetXY returns r shrunk by x cells horizontally and y cells vertically.
// Negative values grow the rect. Dimensions clamp to zero.
func (r Rect) InsetXY(x, y int) Rect {
	r.X += x
	r.Width = max(r.Width-2*x, 0)
	r.Y += y
	r.Height = max(r.Height-2*y, 0)
	return r
}

// InsetLeft returns r with n cells removed from the left edge.
func (r Rect) InsetLeft(n int) Rect {
	r.X += n
	r.Width = max(r.Width-n, 0)
	return r
}

// InsetRight returns r with n cells removed from the right edge.
func (r Rect) InsetRight(n int) Rect {
	r.Width = max(r.Width-n, 0)
	return r
}

// InsetTop returns r with n cells removed from the top edge.
func (r Rect) InsetTop(n int) Rect {
	r.Y += n
	r.Height = max(r.Height-n, 0)
	return r
}

// InsetBottom returns r with n cells removed from the bottom edge.
func (r Rect) InsetBottom(n int) Rect {
	r.Height = max(r.Height-n, 0)
	return r
}

// Top returns the h-cell strip along the top edge of r, spanning the full
// width. h clamps to the area's height. Its counterpart for trimming is
// InsetTop, which removes the strip instead of returning it.
func (r Rect) Top(h int) Rect {
	h = min(max(h, 0), r.Height)
	return Rect{X: r.X, Y: r.Y, Width: r.Width, Height: h}
}

// Bottom returns the h-cell strip along the bottom edge of r, spanning the
// full width. h clamps to the area's height.
func (r Rect) Bottom(h int) Rect {
	h = min(max(h, 0), r.Height)
	return Rect{X: r.X, Y: r.Y + r.Height - h, Width: r.Width, Height: h}
}

// Left returns the w-cell strip along the left edge of r, spanning the full
// height. w clamps to the area's width.
func (r Rect) Left(w int) Rect {
	w = min(max(w, 0), r.Width)
	return Rect{X: r.X, Y: r.Y, Width: w, Height: r.Height}
}

// Right returns the w-cell strip along the right edge of r, spanning the full
// height. w clamps to the area's width.
func (r Rect) Right(w int) Rect {
	w = min(max(w, 0), r.Width)
	return Rect{X: r.X + r.Width - w, Y: r.Y, Width: w, Height: r.Height}
}

// TopLeft returns the w by h rect in the top-left corner of r. The dimensions
// clamp to the area.
func (r Rect) TopLeft(w, h int) Rect {
	return r.Top(h).Left(w)
}

// TopRight returns the w by h rect in the top-right corner of r. The
// dimensions clamp to the area.
func (r Rect) TopRight(w, h int) Rect {
	return r.Top(h).Right(w)
}

// BottomLeft returns the w by h rect in the bottom-left corner of r. The
// dimensions clamp to the area.
func (r Rect) BottomLeft(w, h int) Rect {
	return r.Bottom(h).Left(w)
}

// BottomRight returns the w by h rect in the bottom-right corner of r. The
// dimensions clamp to the area.
func (r Rect) BottomRight(w, h int) Rect {
	return r.Bottom(h).Right(w)
}

// Translate returns r moved dx cells right and dy cells down. Negative values
// move left and up; dimensions are unchanged.
func (r Rect) Translate(dx, dy int) Rect {
	r.X += dx
	r.Y += dy
	return r
}

// Clamp returns r shifted to lie fully inside bounds. When r is wider or
// taller than bounds it is first trimmed to bounds' dimensions, then its
// origin is moved to the nearest edge so nothing sticks out.
func (r Rect) Clamp(bounds Rect) Rect {
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return Rect{}
	}
	r.Width = min(r.Width, bounds.Width)
	r.Height = min(r.Height, bounds.Height)
	if r.X < bounds.X {
		r.X = bounds.X
	} else if r.X+r.Width > bounds.X+bounds.Width {
		r.X = bounds.X + bounds.Width - r.Width
	}
	if r.Y < bounds.Y {
		r.Y = bounds.Y
	} else if r.Y+r.Height > bounds.Y+bounds.Height {
		r.Y = bounds.Y + bounds.Height - r.Height
	}
	return r
}

// SplitHeight divides r into count rows of equal height, stacked top to
// bottom. The remainder is spread over the first rows; a count of zero or
// fewer returns an empty slice.
func (r Rect) SplitHeight(count int) []Rect {
	if count <= 0 || r.Height <= 0 {
		return nil
	}
	rows := make([]Rect, 0, count)
	each, extra := r.Height/count, r.Height%count
	y := r.Y
	for i := range count {
		h := each
		if i < extra {
			h++
		}
		rows = append(rows, Rect{X: r.X, Y: y, Width: r.Width, Height: h})
		y += h
	}
	return rows
}

// SplitWidth divides r into count columns of equal width, laid out left to
// right. The remainder is spread over the first columns; a count of zero or
// fewer returns an empty slice.
func (r Rect) SplitWidth(count int) []Rect {
	if count <= 0 || r.Width <= 0 {
		return nil
	}
	cols := make([]Rect, 0, count)
	each, extra := r.Width/count, r.Width%count
	x := r.X
	for i := range count {
		w := each
		if i < extra {
			w++
		}
		cols = append(cols, Rect{X: x, Y: r.Y, Width: w, Height: r.Height})
		x += w
	}
	return cols
}
