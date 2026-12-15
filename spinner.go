package onyx

import "time"

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner renders an animated braille spinner in the top-left cell of its
// area, driven by Frame.Time.
type Spinner struct {
	// Tick is how long each glyph is shown; zero uses 150ms.
	Tick time.Duration
	// Style colors the glyph; zero uses the frame theme's Accent slot.
	Style Style
}

func (s Spinner) measure(maxW, maxH int) metrics {
	return metrics{W: min(1, maxW), H: min(1, maxH)}
}

// Draw draws the spinner glyph.
func (s Spinner) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	tick := s.Tick
	if tick <= 0 {
		tick = 150 * time.Millisecond
	}
	f.RedrawIn(tick)
	glyph := spinnerFrames[int(f.Time()/tick)%len(spinnerFrames)]
	f.Buffer().Put(area.X, area.Y, Cell{Sym: glyph, Style: mergeStyle(f.Theme().Accent, s.Style)})
}
