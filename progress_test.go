package onyx

import "testing"

func TestProgressRenderAndStyle(t *testing.T) {
	f := NewTestFrame(4, 2)
	Progress{Value: 50, Max: 100}.Draw(f.Frame, NewRect(0, 0, 4, 2))
	if got := f.Line(0); got != "██░░" {
		t.Errorf("progress = %q", got)
	}
	if got := f.Buffer().Get(0, 1).Style; got != f.Theme().Accent {
		t.Errorf("fill style = %+v", got)
	}
	if got := f.Buffer().Get(3, 0).Style; got != f.Theme().Muted {
		t.Errorf("track style = %+v", got)
	}
	f = NewTestFrame(3, 1)
	fill := Style{FG: Hex("#00ff00")}
	track := Style{FG: Hex("#444444")}
	Progress{Value: 1, Max: 2, Style: fill, TrackStyle: track}.Draw(f.Frame, NewRect(0, 0, 3, 1))
	if got := f.Line(0); got != "██░" {
		t.Errorf("custom progress = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#00ff00") {
		t.Errorf("fill fg = %v", got)
	}
	f = NewTestFrame(2, 1)
	Progress{Value: 150, Max: 100}.Draw(f.Frame, NewRect(0, 0, 2, 1))
	if got := f.Line(0); got != "██" {
		t.Errorf("clamped = %q", got)
	}
}
