package onyx

import (
	"math"
	"strconv"
)

// Series is one line on a Chart. Values are sampled from left to right.
type Series struct {
	Values []float64
	Style  Style
}

// Chart draws one or more lines into braille cells. Min and Max set the value
// range; when both are zero the range is taken from the data. The chart fills
// the area it is given. YAxis reserves a muted gutter for the top and bottom
// values. XLabels draws a muted row under the plot, skipping labels that do
// not fit.
type Chart struct {
	Series  []Series
	Min     float64
	Max     float64
	Style   Style
	XLabels []string
	YAxis   bool
}

func (c Chart) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true, W: min(8, maxW), H: min(3, maxH)}
}

// Draw plots each series across area.
func (c Chart) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 || len(c.Series) == 0 {
		return
	}
	lo, hi := c.Min, c.Max
	if lo == 0 && hi == 0 {
		lo, hi, _ = seriesRange(c.Series)
	}
	plot := area
	gutter := 0
	if c.YAxis {
		gutter = max(TextWidth(formatAxis(lo)), TextWidth(formatAxis(hi)))
		if gutter >= area.Width {
			gutter = 0
		}
	}
	labelRow := len(c.XLabels) > 0 && area.Height-1 > 0 && area.Width-gutter > 0
	plot.X += gutter
	plot.Width -= gutter
	if labelRow {
		plot.Height--
	}
	if plot.Width <= 0 || plot.Height <= 0 {
		return
	}
	br := newBraille(plot.Width, plot.Height)
	pw, ph := plot.Width*2, plot.Height*4
	fallback := mergeStyle(f.Theme().Accent, c.Style)
	for _, s := range c.Series {
		st := fallback
		if !s.Style.isZero() {
			st = mergeStyle(fallback, s.Style)
		}
		plotSeries(br, s.Values, lo, hi, pw, ph, st)
	}
	br.flush(f.Buffer(), plot, fallback)
	muted := f.Theme().Muted
	buf := f.Buffer()
	if gutter > 0 {
		buf.PutString(area.X, plot.Y, formatAxis(hi), muted)
		if plot.Height > 1 {
			buf.PutString(area.X, plot.Y+plot.Height-1, formatAxis(lo), muted)
		}
	}
	if labelRow {
		placeXLabels(buf, plot, plot.Y+plot.Height, c.XLabels, muted)
	}
}

func formatAxis(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	return strconv.FormatFloat(v, 'g', 4, 64)
}

func placeXLabels(buf *Buffer, plot Rect, y int, labels []string, st Style) {
	n := len(labels)
	if n == 0 || plot.Width <= 0 {
		return
	}
	buf.PushClip(Rect{X: plot.X, Y: y, Width: plot.Width, Height: 1})
	defer buf.PopClip()
	used := plot.X
	for i, lab := range labels {
		x := plot.X
		if n > 1 && plot.Width > 1 {
			x = plot.X + i*(plot.Width-1)/(n-1)
		}
		w := TextWidth(lab)
		if w == 0 || x < used || x >= plot.X+plot.Width {
			continue
		}
		buf.PutString(x, y, lab, st)
		used = x + w
	}
}

func seriesRange(series []Series) (lo, hi float64, ok bool) {
	for _, s := range series {
		for _, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			if !ok {
				lo, hi = v, v
				ok = true
				continue
			}
			lo = min(lo, v)
			hi = max(hi, v)
		}
	}
	return lo, hi, ok
}

func plotSeries(br *braille, values []float64, lo, hi float64, pw, ph int, st Style) {
	n := len(values)
	prev := false
	var prevX, prevY int
	span := hi - lo
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			prev = false
			continue
		}
		x := 0
		if n > 1 && pw > 1 {
			x = i * (pw - 1) / (n - 1)
		}
		y := 0
		if ph > 1 {
			y = ph - 1
			if span > 0 {
				ratio := min(max((v-lo)/span, 0), 1)
				y = ph - 1 - int(ratio*float64(ph-1)+0.5)
			} else if v > 0 {
				y = 0
			}
		}
		if prev {
			br.line(prevX, prevY, x, y, st)
		} else {
			br.pix(x, y, st)
		}
		prevX, prevY, prev = x, y, true
	}
}
