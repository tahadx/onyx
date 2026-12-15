package onyx

import "testing"

func TestMenuActivateSkipDisabledAndHorizontal(t *testing.T) {
	f := NewTestFrame(20, 3)
	var m Menu
	m.Items = []MenuItem{{Label: "open"}, {Label: "gone", Disabled: true}, {Label: "quit"}}
	area := NewRect(0, 0, 20, 3)
	f.Draw(func(fr *Frame) { m.Draw(fr, area) })
	f.Press(KeyDown)
	f.Draw(func(fr *Frame) { m.Draw(fr, area) })
	if m.Selected() != 2 {
		t.Fatalf("selected = %d", m.Selected())
	}
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) {
		m.Draw(fr, area)
		activated = activated || m.Activated()
	})
	if !activated {
		t.Fatal("Enter did not activate")
	}
	m.Horizontal = true
	m.SetSelected(0)
	f.Press(KeyRight)
	f.Draw(func(fr *Frame) { m.Draw(fr, NewRect(0, 0, 20, 1)) })
	if m.Selected() != 2 {
		t.Fatalf("horizontal selected = %d", m.Selected())
	}
	m.Disabled = true
	f.Press(KeyLeft)
	f.Draw(func(fr *Frame) { m.Draw(fr, NewRect(0, 0, 20, 1)) })
	if m.Selected() != 2 || m.Focused() {
		t.Fatalf("disabled selected = %d focus = %v", m.Selected(), m.Focused())
	}
}

func TestMenuChanged(t *testing.T) {
	f := NewTestFrame(10, 3)
	var m Menu
	m.Items = []MenuItem{{Label: "a"}, {Label: "b"}}
	var changed bool
	draw := func() {
		f.Draw(func(fr *Frame) {
			m.Draw(fr, NewRect(0, 0, 10, 3))
			if !fr.Painting() {
				changed = m.Changed()
			}
		})
	}
	draw()
	f.Press(KeyDown)
	draw()
	if !changed || m.Selected() != 1 {
		t.Fatalf("after down changed=%v selected=%d", changed, m.Selected())
	}
	draw()
	if changed {
		t.Fatal("Changed stayed true on idle draw")
	}
}
