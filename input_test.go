package onyx

import "testing"

func TestInputEditAndSubmit(t *testing.T) {
	f := NewTestFrame(20, 1)
	var in Input
	area := NewRect(0, 0, 20, 1)
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	f.Type("hi")
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if in.Text() != "hi" {
		t.Fatalf("text = %q", in.Text())
	}
	f.Press(KeyEnter)
	submitted := false
	f.Draw(func(fr *Frame) { in.Draw(fr, area); submitted = submitted || in.Submitted() })
	if !submitted {
		t.Fatal("Enter did not submit")
	}
	f.Press(KeyBackspace)
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if in.Text() != "h" {
		t.Errorf("after backspace = %q", in.Text())
	}
	f.Press(KeyHome, 'x', KeyEnd, '!')
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if in.Text() != "xh!" {
		t.Errorf("editing = %q", in.Text())
	}
	x, y, ok := f.Cursor()
	if !ok || x != 5 || y != 0 {
		t.Errorf("cursor = %d,%d,%v", x, y, ok)
	}
}

func TestInputPlaceholderDisabledAndScroll(t *testing.T) {
	f := NewTestFrame(4, 1)
	in := Input{Placeholder: "type"}
	f.Draw(func(fr *Frame) { in.Draw(fr, NewRect(0, 0, 4, 1)) })
	if got := f.Text(); got != "type" {
		t.Errorf("placeholder = %q", got)
	}
	in.SetText("abcdef")
	f.Press(KeyEnd)
	f.Draw(func(fr *Frame) { in.Draw(fr, NewRect(0, 0, 4, 1)) })
	if got := f.Text(); got != "cdef" {
		t.Errorf("scrolled = %q", got)
	}
	in.Clear()
	if in.Text() != "" {
		t.Error("Clear failed")
	}

	f = NewTestFrame(4, 1)
	dis := Input{Disabled: true}
	f.Type("a")
	f.Draw(func(fr *Frame) { dis.Draw(fr, NewRect(0, 0, 4, 1)) })
	if dis.Text() != "" || dis.Focused() {
		t.Error("disabled input edited or focused")
	}
}

func TestInputExplicitStyleAndEscapePassesThrough(t *testing.T) {
	f := NewTestFrame(6, 1)
	in := Input{Style: Style{FG: Hex("#00ff00")}}
	area := NewRect(0, 0, 6, 1)
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	f.Press('a')
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#00ff00") {
		t.Errorf("style = %v", got)
	}
	f.Press(KeyEscape)
	seen := false
	f.Draw(func(fr *Frame) {
		in.Draw(fr, area)
		for _, k := range fr.Keys() {
			if k == KeyEscape {
				seen = true
			}
		}
	})
	if !seen {
		t.Error("Escape should stay available to the app")
	}
}

func TestInputGraphemesAndPaste(t *testing.T) {
	f := NewTestFrame(20, 1)
	var in Input
	area := NewRect(0, 0, 20, 1)
	draw := func() { f.Draw(func(fr *Frame) { in.Draw(fr, area) }) }
	draw()
	f.Type("a👨‍👩‍👧e\u0301")
	draw()
	if in.Text() != "a👨‍👩‍👧e\u0301" {
		t.Fatalf("text = %q", in.Text())
	}
	if x, _, ok := f.Cursor(); !ok || x != 6 {
		t.Errorf("cursor after graphemes = %d,%v", x, ok)
	}
	f.Press(KeyBackspace)
	draw()
	if in.Text() != "a👨‍👩‍👧" {
		t.Fatalf("after combining backspace = %q", in.Text())
	}
	if x, _, ok := f.Cursor(); !ok || x != 5 {
		t.Errorf("cursor after emoji = %d,%v", x, ok)
	}
	f.Press(KeyBackspace)
	draw()
	if in.Text() != "a" {
		t.Fatalf("after emoji backspace = %q", in.Text())
	}
	submitted := false
	f.Paste("hi\nthere\t!")
	f.Draw(func(fr *Frame) {
		in.Draw(fr, area)
		submitted = submitted || in.Submitted()
	})
	if in.Text() != "ahi there !" {
		t.Errorf("paste text = %q", in.Text())
	}
	if submitted {
		t.Error("pasted newline submitted the input")
	}
}

func TestInputMask(t *testing.T) {
	f := NewTestFrame(12, 1)
	in := Input{Mask: '*', Placeholder: "password"}
	area := NewRect(0, 0, 12, 1)
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if got := f.Text(); got != "▌ password" {
		t.Fatalf("placeholder = %q", got)
	}
	f.Type("secret")
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	if in.Text() != "secret" {
		t.Errorf("stored text = %q", in.Text())
	}
	if got := f.Line(0); got != "▌ ******" {
		t.Errorf("masked display = %q", got)
	}
	if x, _, ok := f.Cursor(); !ok || x != 8 {
		t.Errorf("masked cursor = %d,%v", x, ok)
	}
}

func TestInputLeavesAppKeys(t *testing.T) {
	f := NewTestFrame(12, 1)
	var in Input
	area := NewRect(0, 0, 12, 1)
	f.Draw(func(fr *Frame) { in.Draw(fr, area) })
	f.Press(KeyCtrlS, KeyF1)
	var seen []Key
	f.Draw(func(fr *Frame) {
		in.Draw(fr, area)
		seen = append(seen, fr.Keys()...)
	})
	if len(seen) != 2 || seen[0] != KeyCtrlS || seen[1] != KeyF1 {
		t.Fatalf("app keys = %v", seen)
	}
	if in.Text() != "" {
		t.Fatalf("text = %q", in.Text())
	}
}

func TestInputWordUndoRedo(t *testing.T) {
	f := NewTestFrame(30, 1)
	var in Input
	area := NewRect(0, 0, 30, 1)
	draw := func() { f.Draw(func(fr *Frame) { in.Draw(fr, area) }) }
	draw()
	f.Type("one two")
	draw()
	f.Press(KeyCtrlBackspace)
	draw()
	if in.Text() != "one " {
		t.Fatalf("ctrl-backspace = %q", in.Text())
	}
	f.Press(KeyCtrlZ)
	draw()
	if in.Text() != "one two" {
		t.Fatalf("undo = %q", in.Text())
	}
	f.Press(KeyCtrlY)
	draw()
	if in.Text() != "one " {
		t.Fatalf("redo = %q", in.Text())
	}
	f.Press(KeyCtrlZ)
	draw()
	f.Press(KeyCtrlLeft)
	draw()
	f.Press(KeyCtrlDelete)
	draw()
	if in.Text() != "one " {
		t.Fatalf("ctrl-delete = %q", in.Text())
	}
}

func TestInputChangedAndPaste(t *testing.T) {
	f := NewTestFrame(20, 1)
	var in Input
	changed := false
	f.Type("ab")
	f.Draw(func(fr *Frame) {
		in.Draw(fr, fr.Rect())
		if !fr.Painting() {
			changed = in.Changed()
		}
	})
	if in.Text() != "ab" || !changed {
		t.Fatalf("text=%q changed=%v", in.Text(), changed)
	}
	changed = true
	f.Draw(func(fr *Frame) {
		in.Draw(fr, fr.Rect())
		if !fr.Painting() {
			changed = in.Changed()
		}
	})
	if changed {
		t.Fatal("Changed stayed true without an edit")
	}
	in.SetText("x")
	f.Draw(func(fr *Frame) {
		in.Draw(fr, fr.Rect())
		if !fr.Painting() {
			changed = in.Changed()
		}
	})
	if changed {
		t.Fatal("SetText reported Changed")
	}

	f.Paste("c\nd\te")
	f.Draw(func(fr *Frame) {
		in.Draw(fr, fr.Rect())
		if !fr.Painting() {
			changed = in.Changed()
		}
	})
	if in.Text() != "xc d e" || !changed {
		t.Fatalf("after paste text=%q changed=%v", in.Text(), changed)
	}
	if got := in.Text(); got != "xc d e" {
		t.Fatalf("paste text = %q", got)
	}
	f.Press(KeyCtrlZ)
	f.Draw(func(fr *Frame) { in.Draw(fr, fr.Rect()) })
	if in.Text() != "x" {
		t.Fatalf("paste undo = %q, want x", in.Text())
	}
}

func TestPasteDoesNotBecomeKeys(t *testing.T) {
	f := NewTestFrame(20, 2)
	var in Input
	var list List
	list.Items = []ListItem{{Text: "one"}}
	var keys []Key
	var pastes []string
	f.Paste("q")
	f.Draw(func(fr *Frame) {
		fr.Draw(testRoot(func(fr *Frame, area Rect) {
			list.Draw(fr, Rect{X: 0, Y: 0, Width: 20, Height: 1})
		}))
		if !fr.Painting() {
			keys = fr.Keys()
			pastes = fr.Pastes()
		}
	})
	if len(keys) != 0 {
		t.Fatalf("pasted text became keys: %v", keys)
	}
	if len(pastes) != 1 || pastes[0] != "q" {
		t.Fatalf("pastes = %q", pastes)
	}

	// A focused Input consumes the paste before the application sees it.
	f = NewTestFrame(20, 1)
	f.Paste("q")
	f.Draw(func(fr *Frame) {
		in.Draw(fr, fr.Rect())
		if !fr.Painting() {
			keys = fr.Keys()
			pastes = fr.Pastes()
		}
	})
	if len(keys) != 0 || len(pastes) != 0 {
		t.Fatalf("focused input left keys=%v pastes=%q", keys, pastes)
	}
}
