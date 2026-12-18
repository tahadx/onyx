package onyx

import (
	"testing"
	"time"
)

func TestSpinnerFramesAndStyle(t *testing.T) {
	f := NewTestFrame(2, 1)
	Spinner{}.Draw(f.Frame, NewRect(0, 0, 2, 1))
	if got := f.Buffer().Get(0, 0).Sym; got != "⠋" {
		t.Errorf("first frame = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Style; got != f.Theme().Accent {
		t.Errorf("default style = %+v", got)
	}
	f.Advance(150 * time.Millisecond)
	f.Draw(func(fr *Frame) { Spinner{}.Draw(fr, NewRect(0, 0, 2, 1)) })
	if got := f.Buffer().Get(0, 0).Sym; got != "⠙" {
		t.Errorf("second frame = %q", got)
	}
	f = NewTestFrame(1, 1)
	custom := Style{FG: Hex("#00ddff")}
	f.Draw(func(fr *Frame) {
		Spinner{Tick: 100 * time.Millisecond, Style: custom}.Draw(fr, NewRect(0, 0, 1, 1))
	})
	if got := f.Buffer().Get(0, 0).Style; got != withBG(custom, f.Theme().Background) {
		t.Errorf("custom style = %+v", got)
	}
}

func TestSpinnerSchedulesRedraw(t *testing.T) {
	f := NewTestFrame(2, 1)
	var got time.Duration
	f.redrawFn = func(d time.Duration) { got = d }
	f.Draw(func(fr *Frame) { Spinner{}.Draw(fr, fr.Rect()) })
	if got != 150*time.Millisecond {
		t.Errorf("RedrawIn = %v, want 150ms", got)
	}
	f2 := NewTestFrame(2, 1)
	got = 0
	f2.redrawFn = func(d time.Duration) { got = d }
	f2.Draw(func(fr *Frame) { Spinner{Tick: 40 * time.Millisecond}.Draw(fr, fr.Rect()) })
	if got != 40*time.Millisecond {
		t.Errorf("custom RedrawIn = %v", got)
	}
}
