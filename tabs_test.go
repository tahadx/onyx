package onyx

import "testing"

func TestTabsNavigationClickAndActivation(t *testing.T) {
	f := NewTestFrame(30, 1)
	var tabs Tabs
	tabs.Labels = []string{"Inbox", "Sent", "Drafts"}
	area := NewRect(0, 0, 30, 1)
	changed := false
	activated := false
	f.Draw(func(fr *Frame) {
		tabs.Draw(fr, area)
		changed = changed || tabs.Changed()
		activated = activated || tabs.Activated()
	})
	if !tabs.Focused() || tabs.Selected() != 0 {
		t.Fatalf("initial focused=%v selected=%d", tabs.Focused(), tabs.Selected())
	}
	f.Press(KeyRight)
	changed = false
	f.Draw(func(fr *Frame) {
		tabs.Draw(fr, area)
		changed = changed || tabs.Changed()
	})
	if tabs.Selected() != 1 || !changed {
		t.Fatalf("right selected=%d changed=%v", tabs.Selected(), changed)
	}
	f.Press(KeyEnd)
	activated = false
	f.Draw(func(fr *Frame) {
		tabs.Draw(fr, area)
		activated = activated || tabs.Activated()
	})
	if tabs.Selected() != 2 {
		t.Fatalf("end selected=%d", tabs.Selected())
	}
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) {
		tabs.Draw(fr, area)
		activated = activated || tabs.Activated()
	})
	if !activated {
		t.Fatal("enter did not activate")
	}
	if got := f.Line(0); got == "" {
		t.Fatal("no tabs rendered")
	}
	// Click the first tab: " Inbox " occupies x 0..6.
	f.Click(2, 0)
	changed = false
	f.Draw(func(fr *Frame) {
		tabs.Draw(fr, area)
		changed = changed || tabs.Changed()
	})
	if tabs.Selected() != 0 || !changed {
		t.Fatalf("click selected=%d changed=%v", tabs.Selected(), changed)
	}
}

func TestTabsDisabledAndClamp(t *testing.T) {
	f := NewTestFrame(20, 1)
	tabs := Tabs{Labels: []string{"a", "b"}, Disabled: true}
	tabs.SetSelected(99)
	if tabs.Selected() != 1 {
		t.Fatalf("clamp selected=%d", tabs.Selected())
	}
	f.Press(KeyLeft)
	f.Draw(func(fr *Frame) { tabs.Draw(fr, NewRect(0, 0, 20, 1)) })
	if tabs.Focused() || tabs.Selected() != 1 {
		t.Fatalf("disabled tabs focused=%v selected=%d", tabs.Focused(), tabs.Selected())
	}
	want := withBG(f.Theme().Muted, f.Theme().Background)
	want.Dim = true
	if got := f.Buffer().Get(0, 0).Style; got != want {
		t.Errorf("disabled style = %+v, want %+v", got, want)
	}
}
