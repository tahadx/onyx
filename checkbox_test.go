package onyx

import "testing"

func TestCheckboxToggle(t *testing.T) {
	f := NewTestFrame(12, 1)
	var c Checkbox
	c.Label = "on"
	area := NewRect(0, 0, 12, 1)
	f.Draw(func(fr *Frame) { c.Draw(fr, area) })
	if got := f.Text(); got != "☐ on" {
		t.Errorf("initial = %q", got)
	}
	f.Press(' ')
	changed := false
	f.Draw(func(fr *Frame) { c.Draw(fr, area); changed = changed || c.Changed() })
	if !c.Checked() || !changed {
		t.Fatal("space did not check")
	}
	changed = false
	f.Draw(func(fr *Frame) { c.Draw(fr, area); changed = changed || c.Changed() })
	if changed {
		t.Fatal("Changed leaked to next frame")
	}
	f.Click(1, 0)
	f.Draw(func(fr *Frame) { c.Draw(fr, area); changed = changed || c.Changed() })
	if c.Checked() || !changed {
		t.Fatal("click did not uncheck")
	}
}

func TestCheckboxDisabled(t *testing.T) {
	f := NewTestFrame(8, 1)
	c := Checkbox{Label: "no", Disabled: true}
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { c.Draw(fr, NewRect(0, 0, 8, 1)) })
	if c.Checked() || c.Focused() {
		t.Fatal("disabled checkbox changed")
	}
	want := withBG(f.Theme().Muted, f.Theme().Background)
	want.Dim = true
	if got := f.Buffer().Get(0, 0).Style; got != want {
		t.Errorf("disabled style = %+v, want %+v", got, want)
	}
}
