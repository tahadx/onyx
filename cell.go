package onyx

// Cell is one character cell of the buffer: the symbol to draw and its style.
// Sym may be a single rune, a wide rune such as a CJK character, or an empty
// string for a blank cell.
type Cell struct {
	Sym   string
	Style Style
	cont  bool
}

func (c Cell) width() int {
	if c.cont {
		return 0
	}
	if c.Sym == "" {
		return 1
	}
	return TextWidth(c.Sym)
}
