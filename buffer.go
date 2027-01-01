package onyx

import (
	"github.com/tahadx/onyx/internal/diff"
	"github.com/tahadx/onyx/internal/terminal"
)

type imagePlace struct {
	x, y, w, h int
	png        []byte
}

type cellWriter interface {
	SetContent(x, y int, sym string, width int, style terminal.Style)
	PlaceImage(x, y, w, h int, png []byte)
	Show()
}

// Buffer is the off-screen grid every frame draws into. It holds a Cell per
// position and a clipping region. Most applications use widgets, but Buffer is
// the low-level escape hatch for custom drawing.
type Buffer struct {
	area       Rect
	cells      []Cell
	images     []imagePlace
	clip       Rect
	clips      []Rect
	scheme     ColorScheme
	background Color
	bgStack    []Color
}

func newBuffer(width, height int) *Buffer {
	b := &Buffer{}
	b.resize(width, height)
	return b
}

func (b *Buffer) resize(width, height int) {
	width = max(width, 0)
	height = max(height, 0)
	if b.area.Width == width && b.area.Height == height {
		return
	}
	b.area = Rect{X: 0, Y: 0, Width: width, Height: height}
	b.cells = make([]Cell, width*height)
	b.clip = b.area
	b.clips = b.clips[:0]
}

func (b *Buffer) clear() {
	for i := range b.cells {
		b.cells[i] = Cell{}
	}
	b.images = b.images[:0]
	b.bgStack = b.bgStack[:0]
}

// invalidate discards the previous-frame cache so the next present writes
// every cell. Used after the terminal was restored from another program.
func (b *Buffer) invalidate() {
	if b == nil {
		return
	}
	b.area = Rect{}
	b.cells = nil
	b.images = b.images[:0]
}

// PushBackground sets the background inherited by cells drawn with a zero
// background until the matching PopBackground. Widgets use it to paint opaque
// surfaces (cards, panels, dialogs) without every child having to repeat the
// surface color. Pushing ColorReset opts out of inheritance inside the region.
func (b *Buffer) PushBackground(bg Color) {
	b.bgStack = append(b.bgStack, bg)
}

// PopBackground restores the background active before the matching
// PushBackground.
func (b *Buffer) PopBackground() {
	if n := len(b.bgStack); n > 0 {
		b.bgStack = b.bgStack[:n-1]
	}
}

func (b *Buffer) currentBackground() Color {
	if n := len(b.bgStack); n > 0 {
		return b.bgStack[n-1]
	}
	return b.background
}

func (b *Buffer) placeImage(r Rect, png []byte) {
	r = r.Intersection(b.clip)
	if r.Width <= 0 || r.Height <= 0 || len(png) == 0 {
		return
	}
	b.images = append(b.images, imagePlace{x: r.X, y: r.Y, w: r.Width, h: r.Height, png: png})
}

// Get returns the cell at (x, y), or the zero Cell outside the clip region.
func (b *Buffer) Get(x, y int) Cell {
	i := b.index(x, y)
	if i < 0 {
		return Cell{}
	}
	return b.cells[i]
}

// Cell returns the cell at (x, y) for in-place edits, or nil outside the clip
// region.
func (b *Buffer) Cell(x, y int) *Cell {
	i := b.index(x, y)
	if i < 0 {
		return nil
	}
	return &b.cells[i]
}

// Put writes c at (x, y). Writes outside the current clip are dropped. Wide
// cells that would cross the clip edge are replaced with a space.
func (b *Buffer) Put(x, y int, c Cell) {
	if !b.clip.Contains(x, y) {
		return
	}
	if c.Sym == "" {
		c.Sym = " "
	}
	if c.width() == 0 {
		return
	}
	if c.Style.BG == ColorReset {
		if bg := b.currentBackground(); bg != ColorReset {
			c.Style.BG = bg
		}
	}
	if c.Style.hasColor() {
		c.Style = c.Style.resolve(b.scheme == ColorSchemeDark)
	}
	if c.width() > 1 && x+c.width() > b.clip.X+b.clip.Width {
		c = Cell{Sym: " ", Style: c.Style}
	}

	origin := x
	for {
		i := b.index(origin, y)
		if i < 0 || !b.cells[i].cont {
			break
		}
		origin--
	}
	if i := b.index(origin, y); i >= 0 && b.cells[i].width() > 1 {
		w := b.cells[i].width()
		b.cells[i] = Cell{Sym: " "}
		for dx := 1; dx < w; dx++ {
			if j := b.index(origin+dx, y); j >= 0 {
				b.cells[j] = Cell{Sym: " "}
			}
		}
	}

	b.cells[b.index(x, y)] = c
	for dx := 1; dx < c.width(); dx++ {
		if i := b.index(x+dx, y); i >= 0 {
			b.cells[i] = Cell{Sym: "", cont: true}
		}
	}
}

// PushClip intersects the drawable area with r. Every PushClip must be paired
// with a PopClip.
func (b *Buffer) PushClip(r Rect) {
	b.clips = append(b.clips, b.clip)
	b.clip = r.Intersection(b.clip)
}

// PopClip restores the clip active before the matching PushClip.
func (b *Buffer) PopClip() {
	if n := len(b.clips); n > 0 {
		b.clip = b.clips[n-1]
		b.clips = b.clips[:n-1]
	}
}

// PutString draws str left-to-right from (x, y) with style st. It advances by
// grapheme cluster, so combining marks and joined emoji stay together in one
// cell.
func (b *Buffer) PutString(x, y int, str string, st Style) {
	px := x
	for _, cluster := range splitGraphemes(str) {
		c := Cell{Sym: cluster, Style: st}
		w := c.width()
		if w == 0 {
			continue
		}
		b.Put(px, y, c)
		px += w
	}
}

// PutText draws text from (x, y), clipped to maxW cells and truncated with an
// ellipsis when it does not fit, and returns the number of cells written.
func (b *Buffer) PutText(x, y, maxW int, text string, st Style) int {
	if maxW <= 0 || text == "" {
		return 0
	}
	w := TextWidth(text)
	out := text
	if w > maxW {
		out = TruncateText(text, maxW, "…")
		w = TextWidth(out)
	}
	if out == "" {
		return 0
	}
	b.PutString(x, y, out, st)
	return w
}

// FillRect paints every cell in r with c.
func (b *Buffer) FillRect(r Rect, c Cell) {
	for y := r.Y; y < r.Y+r.Height; y++ {
		for x := r.X; x < r.X+r.Width; x++ {
			b.Put(x, y, c)
		}
	}
}

// Fill paints the whole buffer with c.
func (b *Buffer) Fill(c Cell) {
	b.FillRect(b.area, c)
}

func (b *Buffer) present(screen cellWriter, prev *Buffer) {
	resized := prev.area != b.area
	if resized {
		prev.resize(b.area.Width, b.area.Height)
	}
	w := b.area.Width
	if w == 0 {
		return
	}
	if resized {
		for i := range b.cells {
			prev.cells[i] = b.cells[i]
			if b.cells[i].cont {
				continue
			}
			writeCell(screen, i%w, i/w, b.cells[i])
		}
	} else {
		for _, i := range diff.Cells(b.cells, prev.cells) {
			prev.cells[i] = b.cells[i]
			if b.cells[i].cont {
				continue
			}
			writeCell(screen, i%w, i/w, b.cells[i])
		}
	}
	for _, img := range b.images {
		screen.PlaceImage(img.x, img.y, img.w, img.h, img.png)
	}
	screen.Show()
}

func writeCell(screen cellWriter, x, y int, c Cell) {
	sym := c.Sym
	if sym == "" {
		sym = " "
	}
	width := c.width()
	if width <= 0 {
		width = 1
	}
	screen.SetContent(x, y, sym, width, terminal.Style{
		FG:   c.Style.FG.terminalValue(),
		BG:   c.Style.BG.terminalValue(),
		Mods: int(styleMods(c.Style)),
	})
}

func (b *Buffer) index(x, y int) int {
	if !b.clip.Contains(x, y) {
		return -1
	}
	return y*b.area.Width + x
}

func styleMods(s Style) int {
	var mods terminal.Modifier
	if s.Bold {
		mods |= terminal.ModBold
	}
	if s.Dim {
		mods |= terminal.ModDim
	}
	if s.Italic {
		mods |= terminal.ModItalic
	}
	if s.Underline {
		mods |= terminal.ModUnderline
	}
	if s.Reverse {
		mods |= terminal.ModReverse
	}
	if s.Blink {
		mods |= terminal.ModBlink
	}
	if s.Strike {
		mods |= terminal.ModStrikethrough
	}
	return int(mods)
}
