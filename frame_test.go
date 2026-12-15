package onyx

import (
	"testing"
	"time"
)

func TestFrameKeysAndConsume(t *testing.T) {
	f := NewTestFrame(10, 1)
	f.Press('a', 'b', KeyEnter)
	var seen []Key
	first := true
	f.Draw(func(fr *Frame) {
		if !first {
			return
		}
		first = false
		seen = append(seen, fr.Keys()...)
		if fr.ConsumeKey('b') == false {
			t.Error("ConsumeKey('b') = false")
		}
	})
	if len(seen) != 3 || seen[0] != 'a' || seen[1] != 'b' || seen[2] != KeyEnter {
		t.Fatalf("Keys = %v", seen)
	}
	f.Draw(func(fr *Frame) {
		if ks := fr.Keys(); len(ks) != 0 {
			t.Errorf("keys leaked to next frame: %v", ks)
		}
	})
}

func TestFrameMouseState(t *testing.T) {
	f := NewTestFrame(10, 4)
	clicked := func() Mouse {
		var out Mouse
		first := true
		f.Draw(func(fr *Frame) {
			if first {
				first = false
				out = fr.Mouse()
			}
		})
		return out
	}
	f.Click(3, 2)
	if m := clicked(); !m.Known || !m.Clicked || m.X != 3 || m.Y != 2 || m.Button != ButtonLeft {
		t.Errorf("mouse after click = %+v", m)
	}
	if m := clicked(); !m.Known || m.Clicked || m.X != 3 || m.Y != 2 {
		t.Errorf("mouse on idle frame = %+v", m)
	}
	f.Wheel(2)
	if got := clicked().Wheel; got != 2 {
		t.Errorf("Wheel = %d", got)
	}
}

func TestFrameQuitAndTime(t *testing.T) {
	f := NewTestFrame(4, 1)
	f.Advance(250 * time.Millisecond)
	f.Draw(func(fr *Frame) {
		if fr.Time() != 250*time.Millisecond {
			t.Errorf("Time = %v", fr.Time())
		}
		if fr.Rect() != NewRect(0, 0, 4, 1) {
			t.Errorf("Rect = %+v", fr.Rect())
		}
		fr.Quit()
	})
	if !f.quit {
		t.Error("Quit did not set quit flag")
	}
}

func TestFrameCursor(t *testing.T) {
	f := NewTestFrame(10, 1)
	f.Draw(func(fr *Frame) { fr.SetCursor(4, 0) })
	if x, y, ok := f.Cursor(); !ok || x != 4 || y != 0 {
		t.Errorf("Cursor = %d,%d,%v", x, y, ok)
	}
}

func TestMouseClickOnlyOnPressEdge(t *testing.T) {
	f := NewTestFrame(4, 1)
	var clicks []bool
	record := func() {
		first := true
		f.Draw(func(fr *Frame) {
			if first {
				first = false
				clicks = append(clicks, fr.Mouse().Clicked)
			}
		})
	}
	f.events = append(f.events, event{kind: eventMouse, x: 1, y: 0, button: ButtonLeft, down: true})
	record()

	// Motion while held or repeated down reports no new click.
	f.events = append(f.events, event{kind: eventMouse, x: 2, y: 0})
	record()
	f.events = append(f.events, event{kind: eventMouse, x: 2, y: 0, button: ButtonLeft, down: true})
	record()

	// Release arms the next press.
	f.events = append(f.events, event{kind: eventMouse, x: 2, y: 0, button: ButtonLeft, down: false})
	record()
	f.events = append(f.events, event{kind: eventMouse, x: 2, y: 0, button: ButtonLeft, down: true})
	record()

	want := []bool{true, false, false, false, true}
	for i := range want {
		if clicks[i] != want[i] {
			t.Fatalf("Clicked sequence = %v, want %v", clicks, want)
		}
	}
}

func TestMouseRightClick(t *testing.T) {
	f := NewTestFrame(10, 2)
	var b Button
	b.Label = "ok"
	area := NewRect(0, 0, 10, 2)
	f.ClickButton(4, 0, ButtonRight)
	var m Mouse
	activated := false
	first := true
	f.Draw(func(fr *Frame) {
		b.Draw(fr, area)
		if first {
			first = false
			m = fr.Mouse()
			activated = b.Activated()
		}
	})
	if !m.Clicked || m.Button != ButtonRight || !m.Known {
		t.Fatalf("right click mouse = %+v", m)
	}
	if activated {
		t.Error("right click activated the button")
	}
	f.ClickButton(4, 0, ButtonLeft)
	f.Draw(func(fr *Frame) {
		b.Draw(fr, area)
		activated = activated || b.Activated()
	})
	if !activated {
		t.Error("left click did not activate the button")
	}
}

func TestMouseDownDragReleaseState(t *testing.T) {
	f := NewTestFrame(10, 2)
	var down, released, clicked bool
	f.MouseDown(2, 0)
	f.Draw(func(fr *Frame) {
		m := fr.Mouse()
		down = down || m.Down
		clicked = clicked || m.Clicked
		if m.Button != ButtonLeft {
			t.Errorf("down Button = %v", m.Button)
		}
	})
	if !down || !clicked {
		t.Fatalf("down=%v clicked=%v", down, clicked)
	}
	f.MouseMove(5, 1)
	f.Draw(func(fr *Frame) {
		m := fr.Mouse()
		if !m.Down || m.X != 5 || m.Y != 1 || m.Button != ButtonLeft || m.Clicked {
			t.Errorf("move mouse = %+v", m)
		}
	})
	f.MouseUp(5, 1)
	f.Draw(func(fr *Frame) {
		m := fr.Mouse()
		released = released || m.Released
		if m.Down || (m.Button != ButtonLeft && m.Button != ButtonNone) {
			t.Errorf("up mouse = %+v", m)
		}
	})
	if !released {
		t.Error("Released not set")
	}
}

func TestFrameMouseModifiersMotionAndConsumption(t *testing.T) {
	f := NewTestFrame(10, 3)
	var m Mouse
	f.MouseMove(2, 1)
	f.Draw(func(fr *Frame) {
		if !fr.Painting() {
			m = fr.Mouse()
		}
	})
	if !m.Moved || m.X != 2 || m.Y != 1 {
		t.Fatalf("motion = %+v", m)
	}
	f.ClickMods(3, 2, ButtonLeft, ModShift)
	f.Draw(func(fr *Frame) {
		if !fr.Painting() {
			m = fr.Mouse()
		}
	})
	if !m.Clicked || m.Mods != ModShift {
		t.Fatalf("shift click = %+v", m)
	}
	f.WheelX(2)
	f.Draw(func(fr *Frame) {
		if !fr.Painting() {
			m = fr.Mouse()
		}
	})
	if m.WheelX != 2 {
		t.Fatalf("wheel x = %+v", m)
	}

	// A widget that consumes the pointer hides it from later handlers.
	f.Click(4, 1)
	var seenInDraw, seenAfterShow Mouse
	f.Draw(func(fr *Frame) {
		fr.Show(testRoot(func(fr *Frame, area Rect) {
			if !fr.Painting() {
				seenInDraw = fr.Mouse()
			}
			fr.ConsumeMouse()
		}))
		if !fr.Painting() {
			seenAfterShow = fr.Mouse()
		}
	})
	if !seenInDraw.Clicked {
		t.Fatalf("widget did not see click: %+v", seenInDraw)
	}
	if seenAfterShow.Clicked {
		t.Fatalf("application saw consumed click: %+v", seenAfterShow)
	}
}
