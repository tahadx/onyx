package terminal

import (
	"os"
	"strconv"
	"strings"
)

// Modifier bits in Style.Mods. The values mirror the public package's
// Modifier bits so styles convert by value.
const (
	ModBold Modifier = 1 << iota
	ModDim
	ModItalic
	ModUnderline
	ModReverse
	ModStrikethrough
	ModBlink
)

// Modifier is a bitmask of text attributes applied by a Style.
type Modifier uint16

// Color flags in the library's public color encoding, which Style carries as
// plain ints. ColorReset (0) keeps the terminal default; the RGB flag means
// bits 0-23 hold red, green, blue; the index flag means bits 0-7 hold a
// 256-color palette index.
const (
	colorFlagRGB   = 1 << 24
	colorFlagIndex = 1 << 25
)

// Style is a cell style in the library's public encoding: colors as ints in
// the public Color layout plus a Mods bitmask. The backend renders it to SGR
// escape sequences.
type Style struct {
	FG   int
	BG   int
	Mods int
	URL  string
}

const (
	profilePlain = iota // TERM=dumb: no SGR escapes
	profileAscii        // NO_COLOR: attributes only, no color
	profileANSI16
	profileANSI256
	profileTrueColor
)

func detectProfile() int {
	term := os.Getenv("TERM")
	if term == "dumb" {
		return profilePlain
	}
	if os.Getenv("NO_COLOR") != "" {
		return profileAscii
	}
	switch os.Getenv("COLORTERM") {
	case "truecolor", "24bit":
		return profileTrueColor
	}
	for _, hint := range []string{"direct", "kitty", "alacritty", "wezterm", "ghostty"} {
		if strings.Contains(term, hint) {
			return profileTrueColor
		}
	}
	if strings.Contains(term, "256color") {
		return profileANSI256
	}
	return profileANSI16
}

// appendSGR appends the escape sequence that selects st. The plain profile
// emits no attributes; the NO_COLOR attributes-only profile drops color but
// keeps bold, underline, reverse, and the other text attributes so focus and
// selection cues remain visible.
func appendSGR(dst []byte, st Style, profile int) []byte {
	dst = append(dst, "\x1b[0"...)
	if profile != profilePlain {
		if profile != profileAscii {
			dst = appendColorSGR(dst, st.FG, 38, profile)
			dst = appendColorSGR(dst, st.BG, 48, profile)
		}
		if st.Mods&int(ModBold) != 0 {
			dst = append(dst, ";1"...)
		}
		if st.Mods&int(ModDim) != 0 {
			dst = append(dst, ";2"...)
		}
		if st.Mods&int(ModItalic) != 0 {
			dst = append(dst, ";3"...)
		}
		if st.Mods&int(ModUnderline) != 0 {
			dst = append(dst, ";4"...)
		}
		if st.Mods&int(ModBlink) != 0 {
			dst = append(dst, ";5"...)
		}
		if st.Mods&int(ModReverse) != 0 {
			dst = append(dst, ";7"...)
		}
		if st.Mods&int(ModStrikethrough) != 0 {
			dst = append(dst, ";9"...)
		}
	}
	return append(dst, 'm')
}

func appendColorSGR(dst []byte, c, kind, profile int) []byte {
	if c == 0 {
		return dst
	}
	switch {
	case c&colorFlagRGB != 0:
		r := (c >> 16) & 0xff
		g := (c >> 8) & 0xff
		b := c & 0xff
		if profile == profileTrueColor {
			dst = append(dst, ';')
			dst = strconv.AppendInt(dst, int64(kind), 10)
			dst = append(dst, ";2;"...)
			dst = strconv.AppendInt(dst, int64(r), 10)
			dst = append(dst, ';')
			dst = strconv.AppendInt(dst, int64(g), 10)
			dst = append(dst, ';')
			dst = strconv.AppendInt(dst, int64(b), 10)
			return dst
		}
		idx := ansi256(r, g, b)
		if profile == profileANSI16 {
			idx = ansi16(r, g, b)
		}
		dst = append(dst, ';')
		dst = strconv.AppendInt(dst, int64(kind), 10)
		dst = append(dst, ";5;"...)
		return strconv.AppendInt(dst, int64(idx), 10)
	case c&colorFlagIndex != 0:
		n := c & 0xff
		if profile == profileANSI16 {
			n &= 0x0f
		}
		dst = append(dst, ';')
		dst = strconv.AppendInt(dst, int64(kind), 10)
		dst = append(dst, ";5;"...)
		return strconv.AppendInt(dst, int64(n), 10)
	default:
		return dst
	}
}

func ansi16(r, g, b int) int {
	hi := func(v int) bool { return v >= 128 }
	bright := 0
	if max(r, g, b) >= 192 {
		bright = 1
	}
	idx := bright << 3
	if hi(g) {
		idx += 2
	}
	if hi(r) {
		idx++
	}
	if hi(b) {
		idx += 4
	}
	return idx
}

func ansi256(r, g, b int) int {
	abs := func(n int) int {
		if n < 0 {
			return -n
		}
		return n
	}
	dr := abs(r - g)
	db := abs(r - b)
	dg := abs(g - b)
	if dr < 14 && db < 14 && dg < 14 {
		if r < 8 {
			return 16
		}
		return 232 + max(0, min(r-232, 23))
	}
	cube := func(v int) int { return v * 5 / 255 }
	return 16 + 36*cube(r) + 6*cube(g) + cube(b)
}
