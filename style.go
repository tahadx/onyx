package onyx

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Style describes how text looks: foreground and background colors plus a few
// text attributes. Styles are plain values; set fields directly:
//
//	onyx.Style{FG: onyx.Hex("#00e5a0"), Bold: true}
//	onyx.Style{FG: onyx.LightDark(onyx.Hex("#0066cc"), onyx.Hex("#58a6ff"))}
//
// Widgets merge an explicit Style over their theme default, so only the
// fields you want to change need to be set. The zero Style inherits the
// widget default from the frame theme.
type Style struct {
	FG        Color
	BG        Color
	Bold      bool
	Dim       bool
	Italic    bool
	Underline bool
	Reverse   bool
	Blink     bool
	Strike    bool
}

func (s Style) isZero() bool {
	return s.FG == ColorReset && s.BG == ColorReset &&
		!s.Bold && !s.Dim && !s.Italic && !s.Underline && !s.Reverse && !s.Blink && !s.Strike
}

func (s Style) resolve(dark bool) Style {
	s.FG = s.FG.resolve(dark)
	s.BG = s.BG.resolve(dark)
	return s
}

func (s Style) hasColor() bool {
	return s.FG != ColorReset || s.BG != ColorReset
}

// mergeStyle layers over on top of base. Color fields in over replace base
// colors when set; attributes are OR-ed. A zero over leaves base untouched.
func mergeStyle(base, over Style) Style {
	if over.isZero() {
		return base
	}
	if over.FG != ColorReset {
		base.FG = over.FG
	}
	if over.BG != ColorReset {
		base.BG = over.BG
	}
	base.Bold = base.Bold || over.Bold
	base.Dim = base.Dim || over.Dim
	base.Italic = base.Italic || over.Italic
	base.Underline = base.Underline || over.Underline
	base.Reverse = base.Reverse || over.Reverse
	base.Blink = base.Blink || over.Blink
	base.Strike = base.Strike || over.Strike
	return base
}

// String describes the style, for example "fg=#ff0000 bold".
func (s Style) String() string {
	var parts []string
	if s.FG != ColorReset {
		parts = append(parts, "fg="+s.FG.String())
	}
	if s.BG != ColorReset {
		parts = append(parts, "bg="+s.BG.String())
	}
	var mods []string
	if s.Bold {
		mods = append(mods, "bold")
	}
	if s.Dim {
		mods = append(mods, "dim")
	}
	if s.Italic {
		mods = append(mods, "italic")
	}
	if s.Underline {
		mods = append(mods, "underline")
	}
	if s.Reverse {
		mods = append(mods, "reverse")
	}
	if s.Blink {
		mods = append(mods, "blink")
	}
	if s.Strike {
		mods = append(mods, "strikethrough")
	}
	if len(mods) > 0 {
		parts = append(parts, strings.Join(mods, ", "))
	}
	return strings.Join(parts, " ")
}

// Render returns text wrapped in ANSI escape codes for s, then reset.
// A zero Style returns text unchanged.
//
// Color follows os.Stdout. Use RenderTo when the string is written somewhere
// else. Output is plain when ColorEnabled reports false.
func (s Style) Render(text string) string {
	return s.RenderTo(os.Stdout, text)
}

// RenderTo is Render for the writer w. Nil means os.Stdout. Color follows w:
// a buffer or any non-file stays plain unless FORCE_COLOR or CLICOLOR_FORCE
// requests color. NO_COLOR wins.
func (s Style) RenderTo(w io.Writer, text string) string {
	prefix := s.ansi(w)
	if prefix == "" {
		return text
	}
	return prefix + text + "\x1b[0m"
}

// Sprintf formats its arguments like fmt.Sprintf and renders the result in s
// for os.Stdout.
func (s Style) Sprintf(format string, a ...any) string {
	return s.Render(fmt.Sprintf(format, a...))
}

// SprintfTo is Sprintf for the writer w.
func (s Style) SprintfTo(w io.Writer, format string, a ...any) string {
	return s.RenderTo(w, fmt.Sprintf(format, a...))
}

// Link wraps text in an OSC 8 hyperlink to url, using the color policy of
// os.Stdout. An empty url, or a url that contains ESC, BEL, or a newline,
// returns text unchanged.
func Link(url, text string) string {
	return LinkTo(os.Stdout, url, text)
}

// LinkTo is Link for the writer w. Nil means os.Stdout.
func LinkTo(w io.Writer, url, text string) string {
	if url == "" || strings.ContainsAny(url, "\x1b\x07\n\r") || !cliColorEnabled(w) {
		return text
	}
	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}
