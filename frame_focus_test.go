package onyx

import "testing"

func TestFocusTabAndShiftTab(t *testing.T) {
	f := NewTestFrame(30, 1)
	var a, b, c Checkbox
	a.Label, b.Label, c.Label = "a", "b", "c"
	areas := []Rect{
		{X: 0, Width: 9, Height: 1},
		{X: 10, Width: 9, Height: 1},
		{X: 20, Width: 9, Height: 1},
	}
	draw := func() {
		f.Draw(func(fr *Frame) {
			a.Draw(fr, areas[0])
			b.Draw(fr, areas[1])
			c.Draw(fr, areas[2])
		})
	}
	draw()
	if !a.Focused() || b.Focused() || c.Focused() {
		t.Fatal("first widget should be focused initially")
	}
	f.Press(KeyTab)
	draw()
	if !b.Focused() {
		t.Fatal("Tab should focus second widget")
	}
	f.Press(KeyTab)
	draw()
	if !c.Focused() {
		t.Fatal("Tab should focus third widget")
	}
	f.Press(KeyBacktab)
	draw()
	if !b.Focused() {
		t.Fatal("Shift+Tab should focus previous widget")
	}
}

func TestFocusClick(t *testing.T) {
	f := NewTestFrame(20, 1)
	var a, b Checkbox
	a.Label, b.Label = "a", "b"
	areaA := Rect{X: 0, Width: 9, Height: 1}
	areaB := Rect{X: 10, Width: 9, Height: 1}
	draw := func() {
		f.Draw(func(fr *Frame) {
			a.Draw(fr, areaA)
			b.Draw(fr, areaB)
		})
	}
	draw()
	f.Click(12, 0)
	draw()
	if !b.Focused() || a.Focused() {
		t.Fatal("click should focus b")
	}
}

func TestSetFocusBeforeDraw(t *testing.T) {
	f := NewTestFrame(20, 1)
	var a, b Checkbox
	a.Label, b.Label = "a", "b"
	f.Draw(func(fr *Frame) {
		fr.SetFocus(&b)
		a.Draw(fr, Rect{Width: 9, Height: 1})
		b.Draw(fr, Rect{X: 10, Width: 9, Height: 1})
	})
	if a.Focused() || !b.Focused() {
		t.Fatal("SetFocus should select b")
	}
}

func TestSetFocusNilSkipsAutoFocus(t *testing.T) {
	f := NewTestFrame(10, 1)
	var a Checkbox
	a.Label = "a"
	f.Draw(func(fr *Frame) {
		fr.SetFocus(nil)
		a.Draw(fr, Rect{Width: 9, Height: 1})
	})
	if a.Focused() {
		t.Fatal("nil SetFocus should leave the frame unfocused")
	}
}

func TestFocusPanicsOnSliceValue(t *testing.T) {
	f := NewTestFrame(4, 1)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	f.Draw(func(fr *Frame) {
		w := sliceWidget{items: []string{"x"}}
		fr.Focus(w, NewRect(0, 0, 1, 1))
	})
}

type sliceWidget struct{ items []string }

func (w sliceWidget) Draw(f *Frame, area Rect) {
	if len(w.items) > 0 {
		f.Buffer().PutString(area.X, area.Y, w.items[0], Style{})
	}
}

type focusFallbackWidget struct{}

func (*focusFallbackWidget) Draw(*Frame, Rect) {}

func TestFocusFallbackKeepsFocus(t *testing.T) {
	f := NewTestFrame(10, 1)
	var fallback focusFallbackWidget
	var got bool
	f.Draw(func(fr *Frame) { got = fr.FocusFallback(&fallback) })
	if !got {
		t.Fatal("fallback should take focus when nothing else is focusable")
	}
	f.Draw(func(fr *Frame) { got = fr.FocusFallback(&fallback) })
	if !got {
		t.Fatal("fallback should keep focus across frames")
	}

	var vanished Checkbox
	vanished.Label = "gone"
	f.Draw(func(fr *Frame) {
		fr.SetFocus(&vanished)
		fr.FocusFallback(&fallback)
	})
	f.Draw(func(fr *Frame) { got = fr.FocusFallback(&fallback) })
	if !got {
		t.Fatal("focus should land on fallback when the focused widget disappears")
	}
}

func TestFocusRestoresWhenWidgetVanishes(t *testing.T) {
	f := NewTestFrame(20, 1)
	var a, b Checkbox
	a.Label, b.Label = "a", "b"
	area := Rect{X: 0, Width: 9, Height: 1}
	draw := func(showB bool) {
		f.Draw(func(fr *Frame) {
			a.Draw(fr, area)
			if showB {
				b.Draw(fr, area)
			}
		})
	}
	draw(true)
	f.Press(KeyTab)
	draw(true)
	if !b.Focused() {
		t.Fatal("b should be focused")
	}
	draw(false)
	draw(true)
	if !a.Focused() {
		t.Fatal("focus should fall back to the first widget when b vanishes")
	}
}
