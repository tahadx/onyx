package onyx

import "testing"

func TestRadioSelectionClickAndDisabled(t *testing.T) {
	f := NewTestFrame(12, 3)
	var r Radio
	r.Options = []string{"one", "two", "three"}
	area := NewRect(0, 0, 12, 3)
	f.Draw(func(fr *Frame) { r.Draw(fr, area) })
	if !r.Focused() || r.Selected() != 0 {
		t.Fatalf("focus = %v selected = %d", r.Focused(), r.Selected())
	}
	f.Press(KeyDown)
	changed := false
	f.Draw(func(fr *Frame) {
		r.Draw(fr, area)
		changed = changed || r.Changed()
	})
	if !changed || r.Selected() != 1 {
		t.Fatalf("changed = %v selected = %d", changed, r.Selected())
	}
	if got := f.Line(1); got != "● two" {
		t.Errorf("row = %q", got)
	}
	f.Click(0, 2)
	f.Draw(func(fr *Frame) { r.Draw(fr, area) })
	if r.Selected() != 2 {
		t.Fatalf("click selected = %d", r.Selected())
	}
	r.Disabled = true
	f.Press(KeyUp)
	f.Draw(func(fr *Frame) { r.Draw(fr, area) })
	if r.Selected() != 2 || r.Focused() {
		t.Fatalf("disabled selected = %d focus = %v", r.Selected(), r.Focused())
	}
}
