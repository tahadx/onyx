package onyx

import (
	"testing"
	"time"
)

func TestTestFrameInputAndOutput(t *testing.T) {
	f := NewTestFrame(20, 3)
	f.Press(KeyDown)
	f.Type("hi")
	f.Click(2, 1)
	f.Wheel(1)
	var keys []Key
	var mouse Mouse
	first := true
	f.Draw(func(fr *Frame) {
		if first {
			first = false
			keys = append(keys, fr.Keys()...)
			mouse = fr.Mouse()
		}
		fr.Buffer().PutString(0, 0, "hello", Style{Bold: true})
	})
	if len(keys) != 3 || keys[0] != KeyDown || keys[1] != 'h' || keys[2] != 'i' {
		t.Errorf("keys = %v", keys)
	}
	if !mouse.Clicked || mouse.X != 2 || mouse.Y != 1 || mouse.Wheel != 1 {
		t.Errorf("mouse = %+v", mouse)
	}
	if got := f.Line(0); got != "hello" {
		t.Errorf("Line(0) = %q", got)
	}
	if got := f.Text(); got != "hello" {
		t.Errorf("Text = %q", got)
	}
	f.AssertText(t, "ell")
	f.AssertFrame(t, "hello")
}

func TestTestFrameResizeAndAdvance(t *testing.T) {
	f := NewTestFrame(4, 1)
	f.Resize(6, 2)
	f.Advance(100 * time.Millisecond)
	f.Draw(func(fr *Frame) {
		if fr.Rect() != NewRect(0, 0, 6, 2) {
			t.Errorf("Rect = %+v", fr.Rect())
		}
		if fr.Time() != 100*time.Millisecond {
			t.Errorf("Time = %v", fr.Time())
		}
	})
}

func TestTestFrameThemeAndScheme(t *testing.T) {
	f := NewTestFrame(4, 1)
	f.SetTheme(Theme{Text: Style{FG: Hex("#ff0000")}})
	f.Draw(func(fr *Frame) {
		Text{Text: "x"}.Draw(fr, Rect{Width: 4, Height: 1})
	})
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#ff0000") {
		t.Errorf("theme text = %v", got)
	}
	f.SetColorScheme(ColorSchemeLight)
	f.SetTheme(DefaultTheme())
	f.Draw(func(fr *Frame) {
		Text{Text: "x"}.Draw(fr, Rect{Width: 4, Height: 1})
	})
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#1a1a2e") {
		t.Errorf("light adaptive = %v", got)
	}
}

func TestFrameBackgroundFill(t *testing.T) {
	f := NewTestFrame(3, 1)
	f.SetTheme(Theme{Background: Hex("#112233")})
	f.Draw(func(fr *Frame) {})
	if got := f.Buffer().Get(2, 0).Style.BG; got != Hex("#112233") {
		t.Errorf("background BG = %v", got)
	}
}

func TestTestFrameFollowUpPassPaintsUpdates(t *testing.T) {
	f := NewTestFrame(10, 1)
	label := "old"
	app := func(fr *Frame) {
		fr.Show(Text{Text: label})
		for _, k := range fr.Keys() {
			if k == 'x' {
				label = "new"
			}
		}
	}
	f.Draw(app)
	f.AssertText(t, "old")
	f.Press('x')
	f.Draw(app)
	f.AssertText(t, "new")
}
