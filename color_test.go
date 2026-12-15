package onyx

import "testing"

func TestColorValues(t *testing.T) {
	if got := Hex("#ff8800"); got != RGB(255, 136, 0) {
		t.Errorf("Hex = %v", got)
	}
	if got := Hex("f80"); got != RGB(255, 136, 0) {
		t.Errorf("short Hex = %v", got)
	}
	if got := RGB(255, 136, 0).String(); got != "#ff8800" {
		t.Errorf("String = %q", got)
	}
	if got := Indexed(42).String(); got != "indexed(42)" {
		t.Errorf("indexed String = %q", got)
	}
	if ColorReset.String() != "reset" {
		t.Errorf("reset String = %q", ColorReset.String())
	}
	defer func() {
		if recover() == nil {
			t.Error("Hex accepted invalid input")
		}
	}()
	Hex("nope")
}

func TestColorLightDark(t *testing.T) {
	a := LightDark(Hex("#111111"), Hex("#eeeeee"))
	if a.resolve(true) != Hex("#eeeeee") || a.resolve(false) != Hex("#111111") {
		t.Errorf("resolve failed: %v", a)
	}
	if got := a.String(); got != "adaptive{light #111111, dark #eeeeee}" {
		t.Errorf("String = %q", got)
	}
	if !a.isAdaptive() || Hex("#111111").isAdaptive() {
		t.Error("adaptive flag wrong")
	}
	st := Style{FG: a}.resolve(true)
	if !st.hasColor() || st.FG != Hex("#eeeeee") || st.FG.isAdaptive() {
		t.Errorf("resolved style = %+v", st)
	}
}
