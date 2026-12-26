package onyx

// Shared chrome for text fields. A field fills with the theme's subtle surface
// color, carries a quiet left edge, and uses an accent spine while focused.
const (
	fieldPadLeft  = 2
	fieldPadRight = 1
)

func fieldPadding(width int) (left, right int) {
	if width >= 10 {
		return fieldPadLeft, fieldPadRight
	}
	return 0, 0
}

func fieldBackground(f *Frame, rest Style) Color {
	bg := f.Theme().SurfaceAlt
	if bg == ColorReset {
		bg = rest.BG
	}
	return bg
}

func fieldTextStyle(f *Frame, rest Style, disabled bool) Style {
	st := rest
	if disabled {
		st = f.Theme().Muted
		st.Dim = true
	}
	if bg := fieldBackground(f, rest); bg != ColorReset {
		st.BG = bg
	}
	return st
}

func drawFieldBar(buf *Buffer, f *Frame, area Rect, bg Color, focused bool) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	padL, _ := fieldPadding(area.Width)
	if padL == 0 {
		return
	}
	glyph := "▏"
	style := Style{FG: f.Theme().BorderMuted.FG, BG: bg}
	if focused {
		glyph = "▌"
		style = Style{FG: f.Theme().Accent.FG, BG: bg, Bold: true}
	}
	for y := area.Y; y < area.Y+area.Height; y++ {
		buf.Put(area.X, y, Cell{Sym: glyph, Style: style})
	}
}

func fillField(buf *Buffer, area Rect, bg Color) {
	if bg == ColorReset || area.Width <= 0 || area.Height <= 0 {
		return
	}
	buf.FillRect(area, Cell{Sym: " ", Style: Style{BG: bg}})
}
