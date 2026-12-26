package onyx

import "testing"

func TestTextAreaEditingAndChanged(t *testing.T) {
	f := NewTestFrame(20, 3)
	var ta TextArea
	area := NewRect(0, 0, 20, 3)
	first := true
	changed := func() bool {
		first = true
		var got bool
		f.Draw(func(fr *Frame) {
			ta.Draw(fr, area)
			if first {
				first = false
				got = ta.Changed()
			}
		})
		return got
	}
	changed()
	f.Type("hello")
	if !changed() {
		t.Fatal("typing did not report Changed")
	}
	if ta.Text() != "hello" {
		t.Fatalf("text = %q", ta.Text())
	}
	if changed() {
		t.Fatal("Changed leaked to next frame")
	}
	f.Press(KeyEnter)
	changed()
	f.Type("world")
	changed()
	if ta.Text() != "hello\nworld" {
		t.Fatalf("multiline text = %q", ta.Text())
	}
	f.Press(KeyUp, KeyHome)
	changed()
	f.Press('>')
	changed()
	if ta.Text() != ">hello\nworld" {
		t.Fatalf("up/home insert = %q", ta.Text())
	}
	f.Press(KeyEnd, KeyDown)
	changed()
	f.Press('!')
	changed()
	if ta.Text() != ">hello\nworld!" {
		t.Fatalf("down/end insert = %q", ta.Text())
	}
	f.Press(KeyBackspace)
	changed()
	if ta.Text() != ">hello\nworld" {
		t.Fatalf("backspace = %q", ta.Text())
	}
	if got := f.Line(0); got != "▌ >hello" {
		t.Errorf("line 0 = %q", got)
	}
	if got := f.Line(1); got != "▌ world" {
		t.Errorf("line 1 = %q", got)
	}
	if got := f.Line(2); got != "▌" {
		t.Errorf("line 2 = %q", got)
	}
}

func TestTextAreaGraphemesAndPaste(t *testing.T) {
	f := NewTestFrame(20, 2)
	var ta TextArea
	area := NewRect(0, 0, 20, 2)
	draw := func() {
		f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	}
	draw()
	f.Type("a👨‍👩‍👧e\u0301")
	draw()
	if ta.Text() != "a👨‍👩‍👧e\u0301" {
		t.Fatalf("typed graphemes = %q", ta.Text())
	}
	f.Press(KeyBackspace)
	draw()
	if ta.Text() != "a👨‍👩‍👧" {
		t.Fatalf("backspace combining = %q", ta.Text())
	}
	f.Press(KeyBackspace)
	draw()
	if ta.Text() != "a" {
		t.Fatalf("backspace emoji = %q", ta.Text())
	}
	f.Paste("one\ntwo\tthree")
	draw()
	want := "aone\ntwo    three"
	if ta.Text() != want {
		t.Fatalf("paste = %q, want %q", ta.Text(), want)
	}
	ta.SetText("x\r\ny\rz")
	if ta.Text() != "x\ny\nz" {
		t.Fatalf("normalized = %q", ta.Text())
	}
}

func TestTextAreaScrollAndClick(t *testing.T) {
	f := NewTestFrame(6, 2)
	var ta TextArea
	area := NewRect(0, 0, 6, 2)
	ta.SetText("line1\nline2\nline3\nline4")
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "line1" {
		t.Errorf("row 0 = %q", got)
	}
	f.Press(KeyEnd, KeyDown, KeyDown, KeyDown)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "line3" {
		t.Errorf("scrolled row 0 = %q", got)
	}
	if got := f.Line(1); got != "line4" {
		t.Errorf("scrolled row 1 = %q", got)
	}
	f.Click(2, 0)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	f.Type("X")
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if ta.Text() != "line1\nline2\nliXne3\nline4" {
		t.Errorf("click placement text = %q", ta.Text())
	}
	// Horizontal scrolling keeps a long line's caret visible.
	ta.SetText("abcdefghij")
	f.Press(KeyEnd)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "efghij" {
		t.Errorf("horizontal scroll = %q", got)
	}
	if x, y, ok := f.Cursor(); !ok || x != 5 || y != 0 {
		t.Errorf("cursor = %d,%d,%v", x, y, ok)
	}
}

func TestTextAreaPlaceholderDisabledAndFill(t *testing.T) {
	f := NewTestFrame(12, 3)
	ta := TextArea{Placeholder: "write here", Disabled: true}
	f.Draw(func(fr *Frame) {
		Text{Text: "top"}.Draw(fr, NewRect(0, 0, 12, 1))
		ta.Draw(fr, NewRect(0, 1, 12, 2))
	})
	if got := f.Line(1); got != "▏ write her" {
		t.Errorf("placeholder = %q", got)
	}
	if ta.Focused() {
		t.Error("disabled text area focused")
	}
	want := withBG(f.Theme().Muted, f.Theme().SurfaceAlt)
	want.Dim = true
	if got := f.Buffer().Get(2, 1).Style; got != want {
		t.Errorf("disabled style = %+v, want %+v", got, want)
	}
	// A wrapping Column gives a TextArea the leftover height.
	f = NewTestFrame(10, 5)
	var ta2 TextArea
	f.Draw(func(fr *Frame) {
		fr.Draw(Column{Gap: 0, Children: []Widget{
			Text{Text: "head"},
			&ta2,
		}})
	})
	if ta2.focused == false {
		// Column order: Text display first, TextArea next; focus should land
		// on the only interactive widget.
		t.Error("text area did not receive focus in Column")
	}
	if got := ta2.measure(10, 5); !got.growW || !got.growH {
		t.Errorf("measure = %+v", got)
	}
}

func TestTextAreaWheelScrollKeepsCursor(t *testing.T) {
	f := NewTestFrame(8, 2)
	var ta TextArea
	area := NewRect(0, 0, 8, 2)
	ta.SetText("one\ntwo\nthree\nfour")
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	f.events = append(f.events, event{kind: eventMouse, x: 1, y: 0, wheel: -1})
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "two" {
		t.Fatalf("wheel scrolled row = %q", got)
	}
	// Typing brings the view back to the caret.
	f.Press('X')
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "Xone" {
		t.Fatalf("after typing row = %q", got)
	}
}

func TestTextAreaLeavesAppKeys(t *testing.T) {
	f := NewTestFrame(12, 2)
	var ta TextArea
	area := NewRect(0, 0, 12, 2)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	f.Press(KeyCtrlS, KeyF1)
	var seen []Key
	f.Draw(func(fr *Frame) {
		ta.Draw(fr, area)
		seen = append(seen, fr.Keys()...)
	})
	if len(seen) != 2 || seen[0] != KeyCtrlS || seen[1] != KeyF1 {
		t.Fatalf("app keys = %v", seen)
	}
}

func TestTextAreaUndoRedo(t *testing.T) {
	f := NewTestFrame(20, 2)
	var ta TextArea
	area := NewRect(0, 0, 20, 2)
	draw := func() { f.Draw(func(fr *Frame) { ta.Draw(fr, area) }) }
	draw()
	f.Type("abc")
	changed := false
	f.Draw(func(fr *Frame) { ta.Draw(fr, area); changed = changed || ta.Changed() })
	draw()
	if ta.Text() != "abc" || !changed {
		t.Fatalf("text=%q changed=%v", ta.Text(), changed)
	}
	f.Type("de")
	draw()
	if ta.Text() != "abcde" {
		t.Fatalf("text=%q", ta.Text())
	}
	f.Press(KeyCtrlZ)
	draw()
	if ta.Text() != "abc" {
		t.Fatalf("undo = %q", ta.Text())
	}
	f.Press(KeyCtrlZ)
	draw()
	if ta.Text() != "" {
		t.Fatalf("undo all = %q", ta.Text())
	}
	f.Press(KeyCtrlY)
	draw()
	if ta.Text() != "abc" {
		t.Fatalf("redo = %q", ta.Text())
	}
	f.Press(KeyCtrlY)
	draw()
	if ta.Text() != "abcde" {
		t.Fatalf("redo all = %q", ta.Text())
	}
}

func TestTextAreaSelectionCopyCutAndReplace(t *testing.T) {
	f := NewTestFrame(20, 2)
	var ta TextArea
	area := NewRect(0, 0, 20, 2)
	ta.SetText("hello world")
	draw := func() { f.Draw(func(fr *Frame) { ta.Draw(fr, area) }) }
	draw()
	// Move to start, select "hello" with shift-right.
	f.Press(KeyHome)
	draw()
	f.Press(KeyShiftRight, KeyShiftRight, KeyShiftRight, KeyShiftRight, KeyShiftRight)
	draw()
	if got := ta.SelectedText(); got != "hello" {
		t.Fatalf("selected = %q", got)
	}
	f.Press(KeyCtrlInsert)
	draw()
	if f.Copied() != "hello" {
		t.Errorf("copied = %q", f.Copied())
	}
	f.Press('X')
	draw()
	if ta.Text() != "X world" || ta.SelectedText() != "" {
		t.Fatalf("replace selection = %q sel=%q", ta.Text(), ta.SelectedText())
	}
	// Shift+End selects " world", Ctrl+Shift+C copies, Ctrl+X cuts.
	f.Press(KeyShiftEnd)
	draw()
	if got := ta.SelectedText(); got != " world" {
		t.Fatalf("shift-end selected = %q", got)
	}
	f.Press(KeyCtrlShiftC)
	draw()
	if f.Copied() != " world" {
		t.Errorf("ctrl-shift-c copied = %q", f.Copied())
	}
	f.Press(KeyCtrlX)
	draw()
	if ta.Text() != "X" {
		t.Fatalf("cut = %q", ta.Text())
	}
}

func TestTextAreaWordKeysAndUndoAfterCut(t *testing.T) {
	f := NewTestFrame(30, 2)
	var ta TextArea
	area := NewRect(0, 0, 30, 2)
	ta.SetText("one two three")
	draw := func() { f.Draw(func(fr *Frame) { ta.Draw(fr, area) }) }
	draw()
	f.Press(KeyEnd)
	draw()
	f.Press(KeyCtrlLeft)
	draw()
	f.Press(KeyCtrlBackspace)
	draw()
	if ta.Text() != "one three" {
		t.Fatalf("ctrl-backspace = %q", ta.Text())
	}
	f.Press(KeyCtrlZ)
	draw()
	if ta.Text() != "one two three" {
		t.Fatalf("undo ctrl-backspace = %q", ta.Text())
	}
	f.Press(KeyCtrlEnd, KeyCtrlLeft, KeyCtrlDelete)
	draw()
	if ta.Text() != "one two " {
		t.Fatalf("ctrl-delete = %q", ta.Text())
	}
}

func TestTextAreaSoftWrap(t *testing.T) {
	f := NewTestFrame(5, 3)
	var ta TextArea
	ta.Wrap = true
	area := NewRect(0, 0, 5, 3)
	ta.SetText("abcdefgh")
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if got := f.Line(0); got != "abcde" {
		t.Errorf("wrapped row 0 = %q", got)
	}
	if got := f.Line(1); got != "fgh" {
		t.Errorf("wrapped row 1 = %q", got)
	}
	// Cursor starts at 0,0; Down + End moves to the end of the second visual row.
	f.Press(KeyDown, KeyEnd)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if x, y, ok := f.Cursor(); !ok || x != 3 || y != 1 {
		t.Errorf("cursor end wrap = %d,%d,%v", x, y, ok)
	}
	// Up at cell 3 lands after "abc" on row 0 (cluster index 3).
	f.Press(KeyUp)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	f.Press('X')
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if ta.Text() != "abcXdefgh" {
		t.Errorf("wrap up insert = %q", ta.Text())
	}
	if got := f.Line(0); got != "abcXd" {
		t.Errorf("wrap reflow row 0 = %q", got)
	}
	if got := f.Line(1); got != "efgh" {
		t.Errorf("wrap reflow row 1 = %q", got)
	}
	f.Press(KeyCtrlHome)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if x, y, ok := f.Cursor(); !ok || x != 0 || y != 0 {
		t.Errorf("ctrl-home cursor = %d,%d,%v", x, y, ok)
	}
	ta.Clear()
	ta.SetText("abcdefgh")
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	f.Press(KeyDown, KeyEnd)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if x, y, ok := f.Cursor(); !ok || x != 3 || y != 1 {
		t.Errorf("wrap down/end cursor = %d,%d,%v", x, y, ok)
	}
	f.Press(KeyHome)
	f.Draw(func(fr *Frame) { ta.Draw(fr, area) })
	if x, y, ok := f.Cursor(); !ok || x != 0 || y != 1 {
		t.Errorf("wrap home cursor = %d,%d,%v", x, y, ok)
	}
}

func TestTextAreaDragSelection(t *testing.T) {
	f := NewTestFrame(20, 3)
	var ta TextArea
	area := NewRect(0, 0, 20, 3)
	ta.SetText("hello world")
	draw := func() { f.Draw(func(fr *Frame) { ta.Draw(fr, area) }) }
	draw()
	f.MouseDown(9, 0)
	draw()
	f.MouseMove(4, 0)
	draw()
	f.MouseUp(4, 0)
	draw()
	if got := ta.SelectedText(); got != "llo w" {
		t.Fatalf("drag selected = %q", got)
	}
}

func TestTextAreaPasteIsAtomic(t *testing.T) {
	f := NewTestFrame(20, 3)
	var a TextArea
	changed := false
	f.Paste("hello\nworld")
	f.Draw(func(fr *Frame) {
		a.Draw(fr, fr.Rect())
		if !fr.Painting() {
			changed = a.Changed()
		}
	})
	if a.Text() != "hello\nworld" || !changed {
		t.Fatalf("text=%q changed=%v", a.Text(), changed)
	}
	f.Press(KeyCtrlZ)
	f.Draw(func(fr *Frame) { a.Draw(fr, fr.Rect()) })
	if a.Text() != "" {
		t.Fatalf("one undo restored %q, want empty", a.Text())
	}
}
