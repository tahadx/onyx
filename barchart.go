package onyx

import "strings"

// BarChart draws one bar per value. Horizontal lays bars out as rows with
// optional Labels; otherwise bars rise in columns and the last row holds
// single-cell labels when the area is taller than one row.
type BarChart struct {
	Labels     []string
	Values     []float64
	Max        float64
	Horizontal bool
	Style      Style
}

func (b BarChart) measure(maxW, maxH int) metrics {
	n := max(len(b.Values), 1)
	if b.Horizontal {
		return metrics{growW: true, H: min(n, maxH), W: min(12, maxW)}
	}
	return metrics{growW: true, growH: true, W: min(n, maxW), H: min(3, maxH)}
}

// Draw fills area with block bars scaled to Max, or to the largest value when
// Max is zero.
func (b BarChart) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 || len(b.Values) == 0 {
		return
	}
	st := mergeStyle(f.Theme().Accent, b.Style)
	hi := b.Max
	if hi <= 0 {
		for _, v := range b.Values {
			hi = max(hi, v)
		}
	}
	if b.Horizontal {
		b.drawHorizontal(f, area, st, hi)
		return
	}
	b.drawVertical(f, area, st, hi)
}

func (b BarChart) drawHorizontal(f *Frame, area Rect, st Style, hi float64) {
	buf := f.Buffer()
	n := min(len(b.Values), area.Height)
	labelW := 0
	for i := range n {
		if i < len(b.Labels) {
			labelW = max(labelW, TextWidth(b.Labels[i]))
		}
	}
	labelW = min(labelW, max(area.Width/3, 0))
	gap := 0
	if labelW > 0 && area.Width-labelW > 1 {
		gap = 1
	}
	barW := area.Width - labelW - gap
	if barW < 1 {
		labelW, gap, barW = 0, 0, area.Width
	}
	muted := f.Theme().Muted
	for i := range n {
		y := area.Y + i
		if labelW > 0 {
			label := ""
			if i < len(b.Labels) {
				label = TruncateText(b.Labels[i], labelW, "")
			}
			buf.PutString(area.X, y, label, muted)
		}
		frac := 0.0
		if hi > 0 {
			frac = min(max(b.Values[i]/hi, 0), 1)
		}
		buf.PutString(area.X+labelW+gap, y, horizontalBar(barW, frac), st)
	}
}

func (b BarChart) drawVertical(f *Frame, area Rect, st Style, hi float64) {
	buf := f.Buffer()
	n := len(b.Values)
	rows := area.Height
	if area.Height > 1 && len(b.Labels) > 0 {
		rows--
	}
	if rows <= 0 {
		return
	}
	colW := max(area.Width/n, 1)
	eighths := rows * 8
	for i := range n {
		if i*colW >= area.Width {
			break
		}
		frac := 0.0
		if hi > 0 {
			frac = min(max(b.Values[i]/hi, 0), 1)
		}
		level := int(frac*float64(eighths) + 0.5)
		x := area.X + i*colW
		for row := range rows {
			fromBottom := rows - 1 - row
			glyph := verticalBar(fromBottom, level)
			if glyph == ' ' {
				continue
			}
			buf.Put(x, area.Y+row, Cell{Sym: string(glyph), Style: st})
		}
		if rows < area.Height && i < len(b.Labels) && b.Labels[i] != "" {
			buf.PutString(x, area.Y+rows, TruncateText(b.Labels[i], colW, ""), f.Theme().Muted)
		}
	}
}

func horizontalBar(cells int, frac float64) string {
	if cells <= 0 {
		return ""
	}
	exact := min(max(frac, 0), 1) * float64(cells)
	full := min(int(exact), cells)
	var b strings.Builder
	for range full {
		b.WriteRune('█')
	}
	if full < cells {
		part := int((exact - float64(full)) * 8)
		if part > 0 {
			b.WriteRune([]rune{'▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}[min(part, 8)-1])
		}
	}
	return b.String()
}

func verticalBar(cellFromBottom, eighths int) rune {
	start := cellFromBottom * 8
	if eighths <= start {
		return ' '
	}
	level := min(eighths-start, 8)
	return sparkBlocks[level-1]
}
