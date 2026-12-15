package onyx

// Progress renders a horizontal progress bar: Value out of Max cells of fill
// over a muted track, filling the whole area.
type Progress struct {
	Value int
	Max   int
	// Style colors the fill; zero uses the frame theme's Accent slot.
	Style Style
	// TrackStyle colors the unfilled track; zero uses the theme's Muted slot.
	TrackStyle Style
}

func (p Progress) measure(maxW, maxH int) metrics {
	return metrics{W: min(10, maxW), H: min(1, maxH)}
}

// Draw draws the progress bar into area.
func (p Progress) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	top := p.Max
	if top <= 0 {
		top = 100
	}
	filled := min((area.Width*min(p.Value, top)+top-1)/top, area.Width)
	th := f.Theme()
	fill := mergeStyle(th.Accent, p.Style)
	track := mergeStyle(th.Muted, p.TrackStyle)
	buf := f.Buffer()
	for x := range area.Width {
		cell := Cell{Sym: "█", Style: fill}
		if x >= filled {
			cell = Cell{Sym: "░", Style: track}
		}
		for y := range area.Height {
			buf.Put(area.X+x, area.Y+y, cell)
		}
	}
}
