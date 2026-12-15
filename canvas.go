package onyx

// CanvasPoint is one dot on a Canvas. X and Y are fractions of the area, from
// 0 to 1, with Y growing upward.
type CanvasPoint struct {
	X, Y  float64
	Style Style
}

// CanvasLine is a straight segment on a Canvas, in the same coordinates as
// CanvasPoint.
type CanvasLine struct {
	X0, Y0 float64
	X1, Y1 float64
	Style  Style
}

// Canvas plots points and lines into braille cells. It is a cell drawing
// surface: coordinates are fractions of the widget area, not pixels.
type Canvas struct {
	Points []CanvasPoint
	Lines  []CanvasLine
	Style  Style
}

func (c Canvas) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true, W: min(8, maxW), H: min(3, maxH)}
}

// Draw rasterizes Lines and Points into area.
func (c Canvas) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	if len(c.Points) == 0 && len(c.Lines) == 0 {
		return
	}
	br := newBraille(area.Width, area.Height)
	pw, ph := area.Width*2, area.Height*4
	fallback := mergeStyle(f.Theme().Accent, c.Style)
	mapX := func(x float64) int {
		if pw <= 1 {
			return 0
		}
		return int(min(max(x, 0), 1)*float64(pw-1) + 0.5)
	}
	mapY := func(y float64) int {
		if ph <= 1 {
			return 0
		}
		return int((1-min(max(y, 0), 1))*float64(ph-1) + 0.5)
	}
	for _, ln := range c.Lines {
		st := fallback
		if !ln.Style.isZero() {
			st = mergeStyle(fallback, ln.Style)
		}
		br.line(mapX(ln.X0), mapY(ln.Y0), mapX(ln.X1), mapY(ln.Y1), st)
	}
	for _, p := range c.Points {
		st := fallback
		if !p.Style.isZero() {
			st = mergeStyle(fallback, p.Style)
		}
		br.pix(mapX(p.X), mapY(p.Y), st)
	}
	br.flush(f.Buffer(), area, fallback)
}
