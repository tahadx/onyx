package onyx

// Border selects which edges of a Block draw a box. Combine edges by OR-ing.
type Border int

const (
	// BorderNone draws no edges.
	BorderNone Border = 0
	// BorderTop draws the top edge.
	BorderTop Border = 1 << iota
	// BorderBottom draws the bottom edge.
	BorderBottom
	// BorderLeft draws the left edge.
	BorderLeft
	// BorderRight draws the right edge.
	BorderRight

	// BorderAll draws every edge.
	BorderAll = BorderTop | BorderBottom | BorderLeft | BorderRight
)

// BorderStyle selects the box-drawing glyphs used for a Block or Dialog
// border.
type BorderStyle int

const (
	// BorderSingle draws light single-line box glyphs (the default).
	BorderSingle BorderStyle = iota
	// BorderRounded draws single-line glyphs with rounded corners.
	BorderRounded
	// BorderDouble draws double-line box glyphs.
	BorderDouble
	// BorderHeavy draws heavy single-line box glyphs.
	BorderHeavy
	// BorderASCII draws portable ASCII glyphs (+, -, |).
	BorderASCII
)

type borderGlyphs struct {
	topLeft, topRight       string
	bottomLeft, bottomRight string
	horizontal, vertical    string
}

func glyphsFor(style BorderStyle) borderGlyphs {
	switch style {
	case BorderRounded:
		return borderGlyphs{"╭", "╮", "╰", "╯", "─", "│"}
	case BorderDouble:
		return borderGlyphs{"╔", "╗", "╚", "╝", "═", "║"}
	case BorderHeavy:
		return borderGlyphs{"┏", "┓", "┗", "┛", "━", "┃"}
	case BorderASCII:
		return borderGlyphs{"+", "+", "+", "+", "-", "|"}
	default:
		return borderGlyphs{"┌", "┐", "└", "┘", "─", "│"}
	}
}

// Block wraps one child with an optional box border, title, padding, and
// surface. It is the decoration primitive: any widget can be framed or placed
// on an opaque panel without knowing about borders or backgrounds.
//
// Setting Style.BG fills the block rectangle with that surface color and
// children inherit it automatically. Style otherwise overrides the frame
// theme's Border slot. PaddingX and PaddingY, when positive, override Padding
// per axis. TitleStyle overrides the border style for the title text.
type Block struct {
	Title   string
	Border  Border
	Padding int
	Child   Widget
	// BorderStyle chooses box glyphs; zero draws single-line glyphs.
	BorderStyle BorderStyle
	// TitleAlign positions the title along the top border; zero is left.
	TitleAlign Alignment
	// Style overrides the frame theme's Border slot; Style.BG also paints and
	// propagates an opaque surface background.
	Style Style
	// PaddingX and PaddingY override Padding horizontally or vertically when
	// greater than zero.
	PaddingX int
	PaddingY int
	// TitleStyle overrides the style of the title text only.
	TitleStyle Style
}

func (b Block) insets() (left, right, top, bottom int) {
	padX, padY := b.Padding, b.Padding
	if b.PaddingX > 0 {
		padX = b.PaddingX
	}
	if b.PaddingY > 0 {
		padY = b.PaddingY
	}
	left, right, top, bottom = padX, padX, padY, padY
	if b.Border&BorderLeft != 0 {
		left++
	}
	if b.Border&BorderRight != 0 {
		right++
	}
	if b.Border&BorderTop != 0 {
		top++
	}
	if b.Border&BorderBottom != 0 {
		bottom++
	}
	return left, right, top, bottom
}

func (b Block) inner(area Rect) Rect {
	left, right, top, bottom := b.insets()
	return Rect{
		X:      area.X + left,
		Y:      area.Y + top,
		Width:  max(area.Width-left-right, 0),
		Height: max(area.Height-top-bottom, 0),
	}
}

func (b Block) measure(maxW, maxH int) metrics {
	left, right, top, bottom := b.insets()
	innerW := max(maxW-left-right, 0)
	innerH := max(maxH-top-bottom, 0)
	cm := measureWidget(b.Child, innerW, innerH)
	return metrics{
		W:     min(cm.W+left+right, maxW),
		H:     min(cm.H+top+bottom, maxH),
		growW: cm.growW,
		growH: cm.growH,
	}
}

// Draw draws the surface, border, and title into area, then passes the padded
// interior to Child.
func (b Block) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	buf := f.Buffer()
	st := mergeStyle(f.Theme().Border, b.Style)
	if b.Style.BG != ColorReset {
		buf.FillRect(area, Cell{Sym: " ", Style: Style{BG: b.Style.BG}})
		buf.PushBackground(b.Style.BG)
		defer buf.PopBackground()
	}
	if b.Border != BorderNone && area.Width >= 2 && area.Height >= 2 {
		drawBorder(buf, area, b.Border, b.Title, b.TitleAlign, glyphsFor(b.BorderStyle), st, b.TitleStyle)
	}
	if b.Child != nil {
		drawClipped(f, b.Child, b.inner(area))
	}
}

func drawBorder(buf *Buffer, area Rect, border Border, title string, titleAlign Alignment, glyphs borderGlyphs, st, titleStyle Style) {
	top := border&BorderTop != 0
	bottom := border&BorderBottom != 0
	left := border&BorderLeft != 0
	right := border&BorderRight != 0
	lastX := area.X + area.Width - 1
	lastY := area.Y + area.Height - 1

	if top {
		start, end := area.X, lastX
		if left {
			start++
		}
		if right {
			end--
		}
		for x := start; x <= end; x++ {
			buf.Put(x, area.Y, Cell{Sym: glyphs.horizontal, Style: st})
		}
		if left {
			buf.Put(area.X, area.Y, Cell{Sym: glyphs.topLeft, Style: st})
		}
		if right {
			buf.Put(lastX, area.Y, Cell{Sym: glyphs.topRight, Style: st})
		}
		if title != "" && start <= end {
			innerW := end - start + 1
			text := TruncateText(title, innerW, "")
			tw := TextWidth(text)
			tx := start
			switch titleAlign {
			case AlignCenter:
				tx = start + (innerW-tw)/2
			case AlignRight:
				tx = start + innerW - tw
			}
			buf.PutString(tx, area.Y, text, mergeStyle(st, titleStyle))
		}
	}
	if bottom {
		start, end := area.X, lastX
		if left {
			start++
		}
		if right {
			end--
		}
		for x := start; x <= end; x++ {
			buf.Put(x, lastY, Cell{Sym: glyphs.horizontal, Style: st})
		}
		if left {
			buf.Put(area.X, lastY, Cell{Sym: glyphs.bottomLeft, Style: st})
		}
		if right {
			buf.Put(lastX, lastY, Cell{Sym: glyphs.bottomRight, Style: st})
		}
	}
	if left {
		start, end := area.Y, lastY
		if top {
			start++
		}
		if bottom {
			end--
		}
		for y := start; y <= end; y++ {
			buf.Put(area.X, y, Cell{Sym: glyphs.vertical, Style: st})
		}
	}
	if right {
		start, end := area.Y, lastY
		if top {
			start++
		}
		if bottom {
			end--
		}
		for y := start; y <= end; y++ {
			buf.Put(lastX, y, Cell{Sym: glyphs.vertical, Style: st})
		}
	}
}
