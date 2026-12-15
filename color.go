package onyx

import (
	"fmt"
	"strconv"
	"strings"
)

// Color is a terminal color: truecolor created with RGB or Hex, a palette
// color created with Indexed, an adaptive light/dark pair created with
// LightDark, or ColorReset (the zero value) for the terminal default.
//
// Colors are plain comparable values, so they can be used directly in Style
// fields:
//
//	Style{FG: LightDark(Hex("#0066cc"), Hex("#58a6ff"))}
type Color uint64

// ColorReset keeps the terminal's default foreground or background.
const ColorReset Color = 0

const (
	colorFlagRGB      Color = 1 << 24
	colorFlagIndex    Color = 1 << 25
	colorStaticMask   Color = 1<<26 - 1
	colorFlagAdaptive Color = 1 << 63
)

// RGB returns a truecolor from red, green, and blue components.
func RGB(r, g, b uint8) Color {
	return colorFlagRGB | Color(r)<<16 | Color(g)<<8 | Color(b)
}

// Indexed returns a color from the 256-color palette.
func Indexed(n uint8) Color {
	return colorFlagIndex | Color(n)
}

// LightDark returns an adaptive color that resolves to light in a light
// terminal scheme and dark in a dark terminal scheme.
func LightDark(light, dark Color) Color {
	l := uint64(light.resolve(false)) & uint64(colorStaticMask)
	d := uint64(dark.resolve(true)) & uint64(colorStaticMask)
	return colorFlagAdaptive | Color(l) | Color(d)<<26
}

// Hex parses "#rrggbb", "rrggbb", "#rgb", or "rgb" and panics on invalid
// input. Use it inline in styles: Style{FG: Hex("#00e5a0")}.
func Hex(s string) Color {
	c, ok := parseHex(s)
	if !ok {
		panic("onyx: invalid hex color " + strconv.Quote(s))
	}
	return c
}

// terminalValue returns the backend's encoded static color (at most 26 bits).
func (c Color) terminalValue() int {
	//nolint:gosec // Color static encodings fit in 26 bits.
	return int(c.resolve(true))
}

// resolve collapses an adaptive color to its concrete variant.
func (c Color) resolve(dark bool) Color {
	if !c.isAdaptive() {
		return c
	}
	if dark {
		return (c >> 26) & colorStaticMask
	}
	return c & colorStaticMask
}

func (c Color) isAdaptive() bool { return c&colorFlagAdaptive != 0 }
func (c Color) isRGB() bool      { return c&colorFlagRGB != 0 }
func (c Color) isIndexed() bool  { return c&colorFlagIndex != 0 }

func (c Color) channels() (r, g, b uint8, ok bool) {
	if !c.isRGB() {
		return 0, 0, 0, false
	}
	return uint8((c >> 16) & 0xFF), uint8((c >> 8) & 0xFF), uint8(c & 0xFF), true
}

// String describes the color: "#rrggbb" for RGB colors, "indexed(n)" for
// palette colors, "adaptive{light ..., dark ...}" for adaptive colors, and
// "reset" for the terminal default.
func (c Color) String() string {
	if c.isAdaptive() {
		return fmt.Sprintf("adaptive{light %v, dark %v}",
			c.resolve(false), c.resolve(true))
	}
	if c.isRGB() {
		return fmt.Sprintf("#%02x%02x%02x",
			uint8((c>>16)&0xFF), uint8((c>>8)&0xFF), uint8(c&0xFF))
	}
	if c.isIndexed() {
		return fmt.Sprintf("indexed(%d)", c&0xFF)
	}
	if c == ColorReset {
		return "reset"
	}
	return fmt.Sprintf("Color(%d)", uint64(c))
}

func parseHex(s string) (Color, bool) {
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 {
		r, ok1 := hexByte(h[0], h[0])
		g, ok2 := hexByte(h[1], h[1])
		b, ok3 := hexByte(h[2], h[2])
		if ok1 && ok2 && ok3 {
			return RGB(r, g, b), true
		}
	}
	if len(h) == 6 {
		r, ok1 := hexByte(h[0], h[1])
		g, ok2 := hexByte(h[2], h[3])
		b, ok3 := hexByte(h[4], h[5])
		if ok1 && ok2 && ok3 {
			return RGB(r, g, b), true
		}
	}
	return ColorReset, false
}

func hexByte(hi, lo byte) (uint8, bool) {
	hv, okH := hexNibble(hi)
	lv, okL := hexNibble(lo)
	if !okH || !okL {
		return 0, false
	}
	return hv<<4 | lv, true
}

func hexNibble(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}
