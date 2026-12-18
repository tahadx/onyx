package onyx

import "testing"

func TestButtonKeyboardAndClick(t *testing.T) {
	f := NewTestFrame(12, 1)
	var b Button
	b.Label = "ok"
	area := NewRect(0, 0, 12, 1)
	f.Draw(func(fr *Frame) { b.Draw(fr, area) })
	if !b.Focused() || b.Activated() {
		t.Fatalf("initial focused=%v activated=%v", b.Focused(), b.Activated())
	}
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) { b.Draw(fr, area); activated = activated || b.Activated() })
	if !activated {
		t.Fatal("Enter did not activate")
	}
	activated = false
	f.Draw(func(fr *Frame) { b.Draw(fr, area); activated = activated || b.Activated() })
	if activated {
		t.Fatal("Activated leaked to next frame")
	}
	f.Click(5, 0)
	f.Draw(func(fr *Frame) { b.Draw(fr, area); activated = activated || b.Activated() })
	if !activated {
		t.Fatal("click did not activate")
	}
}

func TestButtonDisabledAndStyle(t *testing.T) {
	f := NewTestFrame(8, 1)
	var b Button
	b.Label = "ok"
	b.Disabled = true
	f.Draw(func(fr *Frame) { b.Draw(fr, NewRect(0, 0, 8, 1)) })
	if b.Focused() || b.Activated() {
		t.Fatal("disabled button focused or activated")
	}
	wantDisabled := withBG(f.Theme().Muted, f.Theme().Background)
	wantDisabled.Dim = true
	if got := f.Buffer().Get(3, 0).Style; got != wantDisabled {
		t.Errorf("disabled style = %+v, want %+v", got, wantDisabled)
	}

	f = NewTestFrame(8, 1)
	b = Button{Label: "ok", Style: Style{FG: Hex("#00ff00")}}
	f.Draw(func(fr *Frame) { b.Draw(fr, NewRect(0, 0, 8, 1)) })
	wantFocus := withBG(f.Theme().Accent, f.Theme().Background)
	wantFocus.Bold = true
	if got := f.Buffer().Get(3, 0).Style; got != wantFocus {
		t.Errorf("focused style = %+v, want %+v", got, wantFocus)
	}
}
