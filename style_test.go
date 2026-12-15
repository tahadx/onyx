package onyx

import "testing"

func TestStyleFieldsAndRender(t *testing.T) {
	if !(Style{}).isZero() {
		t.Error("zero style is not zero")
	}
	st := Style{FG: Hex("#ff0000"), BG: Hex("#000000"), Bold: true, Underline: true}
	if st.isZero() {
		t.Error("styled value is zero")
	}
	if got := st.String(); got != "fg=#ff0000 bg=#000000 bold, underline" {
		t.Errorf("String = %q", got)
	}
	if got := st.Render("x"); got != "\x1b[38;2;255;0;0;48;2;0;0;0;1;4mx\x1b[0m" {
		t.Errorf("Render = %q", got)
	}
	if got := (Style{}).Render("plain"); got != "plain" {
		t.Errorf("zero Render = %q", got)
	}
	if got := (Style{Bold: true}).Sprintf("a%d", 1); got != "\x1b[1ma1\x1b[0m" {
		t.Errorf("Sprintf = %q", got)
	}
}

func TestMergeStyle(t *testing.T) {
	base := Style{FG: Hex("#ff0000"), Bold: true}
	over := Style{Dim: true}
	got := mergeStyle(base, over)
	if got.FG != Hex("#ff0000") || !got.Bold || !got.Dim {
		t.Errorf("merge attributes = %+v", got)
	}
	got = mergeStyle(base, Style{FG: Hex("#00ff00")})
	if got.FG != Hex("#00ff00") || !got.Bold {
		t.Errorf("merge color = %+v", got)
	}
	if got := mergeStyle(base, Style{}); got != base {
		t.Errorf("zero override changed style: %+v", got)
	}
}

func TestStyleResolveAdaptive(t *testing.T) {
	a := LightDark(Hex("#111111"), Hex("#eeeeee"))
	st := Style{FG: a, BG: a}
	dark := st.resolve(true)
	if dark.FG != Hex("#eeeeee") || dark.BG != Hex("#eeeeee") {
		t.Errorf("dark resolve = %+v", dark)
	}
	light := st.resolve(false)
	if light.FG != Hex("#111111") || light.BG != Hex("#111111") {
		t.Errorf("light resolve = %+v", light)
	}
	if got := (Style{FG: a}).String(); got != "fg=adaptive{light #111111, dark #eeeeee}" {
		t.Errorf("style adaptive String = %q", got)
	}
}

func TestStyleProfiles(t *testing.T) {
	st := Style{FG: RGB(1, 2, 3), Bold: true}
	if got := st.sgr(true, profileAscii); got != "" {
		t.Errorf("ascii = %q", got)
	}
	if got := st.sgr(true, profileANSI16); got != "\x1b[38;5;0;1m" {
		t.Errorf("ansi16 = %q", got)
	}
	if got := st.sgr(true, profileANSI256); got != "\x1b[38;5;16;1m" {
		t.Errorf("ansi256 = %q", got)
	}
	if got := st.sgr(true, profileTrueColor); got != "\x1b[38;2;1;2;3;1m" {
		t.Errorf("truecolor = %q", got)
	}
	if got := (Style{FG: Indexed(9)}).sgr(true, profileANSI256); got != "\x1b[38;5;9m" {
		t.Errorf("indexed = %q", got)
	}
}

func TestStyleReverseAndBlink(t *testing.T) {
	st := Style{Bold: true, Reverse: true, Blink: true}
	if st.isZero() {
		t.Fatal("style with modifiers is zero")
	}
	if got := st.String(); got != "bold, reverse, blink" {
		t.Errorf("String = %q", got)
	}
	if got := st.sgr(true, profileTrueColor); got != "\x1b[1;7;5m" {
		t.Errorf("sgr = %q", got)
	}
	merged := mergeStyle(Style{Reverse: true}, Style{})
	if !merged.Reverse {
		t.Error("merge lost reverse")
	}
}
