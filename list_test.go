package onyx

import "testing"

func TestListNavigationAndActivation(t *testing.T) {
	f := NewTestFrame(12, 3)
	var l List
	l.Items = []ListItem{{Text: "a"}, {Text: "b"}, {Text: "c"}}
	area := NewRect(0, 0, 12, 3)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	f.Press(KeyDown)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	if l.Selected() != 1 {
		t.Fatalf("selected = %d", l.Selected())
	}
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) { l.Draw(fr, area); activated = activated || l.Activated() })
	if !activated {
		t.Fatal("Enter did not activate")
	}
	f.Press(KeyEnd)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	if l.Selected() != 2 {
		t.Errorf("End selected = %d", l.Selected())
	}
	if got := f.Line(2); got != "▸ c" {
		t.Errorf("selected row = %q", got)
	}
}

func TestListClickWheelDisabledAndIDs(t *testing.T) {
	f := NewTestFrame(10, 2)
	var l List
	l.Items = []ListItem{{ID: "a", Text: "a"}, {ID: "b", Text: "b"}, {ID: "c", Text: "c"}}
	area := NewRect(0, 0, 10, 2)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	f.Click(1, 1)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	if l.Selected() != 1 {
		t.Errorf("click selected = %d", l.Selected())
	}
	f.Click(1, 1)
	activated := false
	f.Draw(func(fr *Frame) { l.Draw(fr, area); activated = activated || l.Activated() })
	if !activated {
		t.Error("click on selected row should activate")
	}
	f.Wheel(-1)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	if l.Selected() != 2 {
		t.Errorf("wheel selected = %d", l.Selected())
	}
	l.Items = []ListItem{{ID: "x", Text: "x"}, {ID: "b", Text: "b"}}
	if l.Selected() != 1 {
		t.Errorf("ID selection = %d", l.Selected())
	}
	l.Items = append(l.Items, ListItem{ID: "z", Text: "z"})
	l.Disabled = true
	f.Press(KeyUp)
	f.Draw(func(fr *Frame) { l.Draw(fr, area) })
	if l.Selected() != 1 || l.Focused() {
		t.Errorf("disabled changed selection or focus")
	}
	wantDisabled := f.Theme().Muted
	wantDisabled.Dim = true
	if got := f.Buffer().Get(0, 0).Style; got != wantDisabled {
		t.Errorf("disabled style = %+v", got)
	}
}

func TestListSelectionFollowsID(t *testing.T) {
	f := NewTestFrame(10, 2)
	var l List
	l.Items = []ListItem{{ID: "a", Text: "a"}, {ID: "b", Text: "b"}}
	f.Draw(func(fr *Frame) { l.Draw(fr, NewRect(0, 0, 10, 2)) })
	l.SetSelected(1)
	l.Items = []ListItem{{ID: "x", Text: "x"}, {ID: "a", Text: "a"}, {ID: "b", Text: "b"}}
	if got := l.Selected(); got != 2 {
		t.Errorf("selection after insert = %d, want 2", got)
	}
	l.Items = []ListItem{{ID: "a", Text: "a"}}
	if got := l.Selected(); got != 0 {
		t.Errorf("selection after removal = %d, want 0", got)
	}
}

func TestListSelectedStyle(t *testing.T) {
	f := NewTestFrame(8, 2)
	var l List
	l.Items = []ListItem{{Text: "a"}, {Text: "b", Style: Style{Bold: true}}}
	f.Draw(func(fr *Frame) { l.Draw(fr, NewRect(0, 0, 8, 2)) })
	wantSel := mergeStyle(f.Theme().Text, f.Theme().Selection)
	wantSel.Bold = true
	if got := f.Buffer().Get(2, 0).Style; got != wantSel {
		t.Errorf("selected style = %+v, want %+v", got, wantSel)
	}
	wantItem := mergeStyle(f.Theme().Text, Style{Bold: true})
	if got := f.Buffer().Get(0, 1).Style; got != wantItem {
		t.Errorf("item style = %+v, want %+v", got, wantItem)
	}
}

func TestListChanged(t *testing.T) {
	f := NewTestFrame(10, 3)
	var l List
	l.Items = []ListItem{{Text: "a"}, {Text: "b"}, {Text: "c"}}
	var changed bool
	draw := func() {
		f.Draw(func(fr *Frame) {
			l.Draw(fr, NewRect(0, 0, 10, 3))
			if !fr.Painting() {
				changed = l.Changed()
			}
		})
	}
	draw()
	if changed {
		t.Fatal("Changed on first draw without input")
	}
	f.Press(KeyDown)
	draw()
	if !changed || l.Selected() != 1 {
		t.Fatalf("after down changed=%v selected=%d", changed, l.Selected())
	}
	draw()
	if changed {
		t.Fatal("Changed stayed true on idle draw")
	}
	l.SetSelected(2)
	draw()
	if changed {
		t.Fatal("SetSelected reported Changed")
	}
}
