package onyx

import "math"

var sparkBlocks = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Sparkline renders a compact one-row graph of Values. Min and Max set the
// value range; when both are zero the range is taken from the data.
type Sparkline struct {
	Values []float64
	Min    float64
	Max    float64
	Style  Style
}

func (s Sparkline) measure(maxW, maxH int) metrics {
	return metrics{W: min(len(s.Values), maxW), H: min(1, maxH)}
}

// Draw draws one block glyph per value.
func (s Sparkline) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 || len(s.Values) == 0 {
		return
	}
	lo, hi := s.Min, s.Max
	if lo == 0 && hi == 0 {
		first := true
		for _, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			if first {
				lo, hi = v, v
				first = false
				continue
			}
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	span := hi - lo
	buf := f.Buffer()
	st := mergeStyle(f.Theme().Accent, s.Style)
	for i, v := range s.Values {
		if i >= area.Width {
			break
		}
		level := 0
		switch {
		case math.IsNaN(v) || math.IsInf(v, 0):
			level = 0
		case span > 0:
			ratio := (v - lo) / span
			ratio = min(max(ratio, 0), 1)
			level = int(ratio*float64(len(sparkBlocks)-1) + 0.5)
		case v > 0:
			level = len(sparkBlocks) - 1
		}
		buf.Put(area.X+i, area.Y, Cell{Sym: string(sparkBlocks[level]), Style: st})
	}
}
