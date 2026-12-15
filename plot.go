package onyx

// braille rasterizes points into the 2×4 dots of each terminal cell.
type braille struct {
	cols, rows int
	bits       []byte
	style      []Style
	used       []bool
}

func newBraille(cols, rows int) *braille {
	n := max(cols, 0) * max(rows, 0)
	return &braille{
		cols:  max(cols, 0),
		rows:  max(rows, 0),
		bits:  make([]byte, n),
		style: make([]Style, n),
		used:  make([]bool, n),
	}
}

func brailleDot(col, row int) uint {
	dots := [4][2]uint{{0, 3}, {1, 4}, {2, 5}, {6, 7}}
	return dots[row][col]
}

func (b *braille) pix(x, y int, st Style) {
	if b.cols == 0 || b.rows == 0 || x < 0 || y < 0 || x >= b.cols*2 || y >= b.rows*4 {
		return
	}
	cx, cy := x/2, y/4
	i := cy*b.cols + cx
	b.bits[i] |= 1 << brailleDot(x&1, y&3)
	b.style[i] = st
	b.used[i] = true
}

func (b *braille) line(x0, y0, x1, y1 int, st Style) {
	dx := absInt(x1 - x0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	dy := -absInt(y1 - y0)
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		b.pix(x0, y0, st)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (b *braille) flush(buf *Buffer, area Rect, fallback Style) {
	for y := range b.rows {
		if y >= area.Height {
			break
		}
		for x := range b.cols {
			if x >= area.Width {
				break
			}
			i := y*b.cols + x
			if !b.used[i] {
				continue
			}
			st := b.style[i]
			if st.isZero() {
				st = fallback
			}
			buf.Put(area.X+x, area.Y+y, Cell{Sym: string(rune(0x2800) + rune(b.bits[i])), Style: st})
		}
	}
}
