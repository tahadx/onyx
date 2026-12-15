package onyx

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/tahadx/onyx/internal/terminal"
)

const (
	profileAscii = iota
	profileANSI16
	profileANSI256
	profileTrueColor
)

// profileOverride pins the color profile in tests; -1 means detect from the
// environment.
var profileOverride = -1

func currentProfile() int {
	if profileOverride >= 0 {
		return profileOverride
	}
	return detectProfile()
}

func detectProfile() int {
	term := os.Getenv("TERM")
	if os.Getenv("NO_COLOR") != "" || term == "dumb" {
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

func (s Style) ansi(w io.Writer) string {
	if !cliColorEnabled(w) {
		return ""
	}
	return s.sgr(detectColorScheme() == ColorSchemeDark, currentProfile())
}

// ColorEnabled reports whether styled text written to w should include ANSI
// color. A nil writer means os.Stdout. An *os.File is colored when it is a
// terminal. Any other writer is plain. NO_COLOR, TERM=dumb, and CLICOLOR=0
// disable color. FORCE_COLOR or CLICOLOR_FORCE set to a value other than 0
// enables color for pipes and non-file writers; 0 disables it. A non-empty
// NO_COLOR wins.
func ColorEnabled(w io.Writer) bool { return cliColorEnabled(w) }

// cliColorEnabled applies the CLI color policy to w. Tests pin the profile
// override, which forces color on so widget tests stay independent of the
// runner's terminal.
func cliColorEnabled(w io.Writer) bool {
	if profileOverride >= 0 {
		return profileOverride != profileAscii
	}
	if w == nil {
		w = os.Stdout
	}
	return colorEnabled(w)
}

// colorEnabled applies the CLI color policy to w.
//
// NO_COLOR (non-empty) and TERM=dumb disable color. FORCE_COLOR or
// CLICOLOR_FORCE then decide: a value other than 0 enables color even when w
// is a pipe or not a file, and 0 disables it. Otherwise CLICOLOR=0 disables
// color, and color is enabled only when w is an *os.File that is a terminal.
func colorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	if on, ok := colorForced(); ok {
		return on
	}
	if os.Getenv("CLICOLOR") == "0" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return false
	}
	return terminal.IsTerminal(f)
}

func colorForced() (on, ok bool) {
	for _, key := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		v, exists := os.LookupEnv(key)
		if !exists || v == "" {
			continue
		}
		return v != "0", true
	}
	return false, false
}

func (s Style) sgr(dark bool, profile int) string {
	if profile == profileAscii {
		return ""
	}
	s = s.resolve(dark)
	var params []string
	if s.FG != ColorReset {
		params = append(params, s.FG.colorParams(38, profile)...)
	}
	if s.BG != ColorReset {
		params = append(params, s.BG.colorParams(48, profile)...)
	}
	if s.Bold {
		params = append(params, "1")
	}
	if s.Dim {
		params = append(params, "2")
	}
	if s.Italic {
		params = append(params, "3")
	}
	if s.Underline {
		params = append(params, "4")
	}
	if s.Reverse {
		params = append(params, "7")
	}
	if s.Blink {
		params = append(params, "5")
	}
	if s.Strike {
		params = append(params, "9")
	}
	if len(params) == 0 {
		return ""
	}
	return "\x1b[" + strings.Join(params, ";") + "m"
}

func (c Color) colorParams(kind, profile int) []string {
	switch {
	case c.isRGB():
		r, g, b, _ := c.channels()
		switch profile {
		case profileANSI256:
			return []string{strconv.Itoa(kind), "5", strconv.Itoa(ansi256(r, g, b))}
		case profileANSI16:
			return []string{strconv.Itoa(kind), "5", strconv.Itoa(ansi16(r, g, b))}
		default:
			return []string{
				strconv.Itoa(kind), "2",
				strconv.Itoa(int(r)), strconv.Itoa(int(g)), strconv.Itoa(int(b)),
			}
		}
	case c.isIndexed():
		n := int(c & 0xFF)
		if profile == profileANSI16 {
			n &= 0x0f
		}
		return []string{strconv.Itoa(kind), "5", strconv.Itoa(n)}
	default:
		return nil
	}
}

func ansi16(r, g, b uint8) int {
	hi := func(v uint8) bool { return v >= 128 }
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

func ansi256(r, g, b uint8) int {
	dr := absInt(int(r) - int(g))
	db := absInt(int(r) - int(b))
	dg := absInt(int(g) - int(b))
	if dr < 14 && db < 14 && dg < 14 {
		if r < 8 {
			return 16
		}
		return 232 + max(0, min(int(r)-232, 23))
	}
	cube := func(v uint8) int { return int(v) * 5 / 255 }
	return 16 + 36*cube(r) + 6*cube(g) + cube(b)
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
