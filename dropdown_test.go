package onyx

import (
	"strings"
	"testing"
)

func TestDropdownOpenChooseAndClose(t *testing.T) {
	f := NewTestFrame(12, 4)
	var d Dropdown
	d.Options = []string{"minute", "hour", "day"}
	area := NewRect(0, 0, 12, 1)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	if d.Open() || !d.Focused() {
		t.Fatalf("open = %v focus = %v", d.Open(), d.Focused())
	}
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	if !d.Open() {
		t.Fatal("Enter did not open")
	}
	if got := d.measure(20, 10).H; got != 1 {
		t.Fatalf("open height = %d", got)
	}
	if !strings.Contains(f.Line(1), "minute") {
		t.Fatalf("overlay missing:\n%s", f.Text())
	}
	f.Press(KeyDown)
	changed := false
	f.Draw(func(fr *Frame) {
		d.Draw(fr, area)
		changed = changed || d.Changed()
	})
	if !changed || d.Selected() != 1 {
		t.Fatalf("changed = %v selected = %d", changed, d.Selected())
	}
	f.Press(KeyEscape)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	if d.Open() || d.Selected() != 1 {
		t.Fatalf("after escape open = %v selected = %d", d.Open(), d.Selected())
	}
	d.Disabled = true
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	if d.Open() || d.Focused() {
		t.Fatalf("disabled open = %v focus = %v", d.Open(), d.Focused())
	}
}

func TestDropdownClickAndFlip(t *testing.T) {
	f := NewTestFrame(12, 6)
	var d Dropdown
	d.Options = []string{"minute", "hour", "day"}
	area := NewRect(0, 0, 8, 1)
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	f.Click(1, 2)
	f.Draw(func(fr *Frame) { d.Draw(fr, area) })
	if d.Open() || d.Selected() != 1 {
		t.Fatalf("click open = %v selected = %d\n%s", d.Open(), d.Selected(), f.Text())
	}

	f = NewTestFrame(12, 4)
	d = Dropdown{Options: []string{"minute", "hour", "day"}}
	low := NewRect(0, 3, 12, 1)
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { d.Draw(fr, low) })
	if !d.Open() || !strings.Contains(f.Line(0), "minute") {
		t.Fatalf("flip:\n%s", f.Text())
	}
}

func TestDropdownOverlayClickDoesNotReachWidgetUnderneath(t *testing.T) {
	f := NewTestFrame(12, 6)
	var d Dropdown
	d.Options = []string{"minute", "hour", "day"}
	var base Button
	base.Label = "base"
	baseActivated := false
	changed := false
	draw := func() {
		f.Draw(func(fr *Frame) {
			fr.Show(testRoot(func(fr *Frame, area Rect) {
				d.Draw(fr, Rect{X: 0, Y: 0, Width: 12, Height: 1})
				base.Draw(fr, Rect{X: 0, Y: 1, Width: 12, Height: 4})
			}))
			if !fr.Painting() {
				baseActivated = baseActivated || base.Activated()
				changed = changed || d.Changed()
			}
		})
	}
	f.Press(KeyEnter)
	draw()
	if !d.Open() {
		t.Fatal("dropdown did not open")
	}
	f.Click(1, 2)
	draw()
	if baseActivated {
		t.Fatal("dropdown option click reached the button underneath")
	}
	if !changed || d.Selected() != 1 || d.Open() {
		t.Fatalf("changed=%v selected=%d open=%v", changed, d.Selected(), d.Open())
	}
}
