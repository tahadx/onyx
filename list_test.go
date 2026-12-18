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
	wantDisabled := withBG(f.Theme().Muted, f.Theme().Background)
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
	wantItem := withBG(mergeStyle(f.Theme().Text, Style{Bold: true}), f.Theme().Background)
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

func TestListRichRowsPrefixSuffixDetailAndSelection(t *testing.T) {
	f := NewTestFrame(24, 4)
	var l List
	l.HighlightSymbol = "▌"
	l.Items = []ListItem{
		{
			ID: "a", Text: "Fix login bug", Prefix: "●", PrefixStyle: Style{FG: Hex("#3fb950")},
			Suffix: "2h", Detail: "acme/widget",
		},
		{
			ID: "b", Spans: []Span{
				{Text: "Add ", Style: Style{Bold: true}},
				{Text: "dark mode", Style: Style{FG: Hex("#58a6ff")}},
			},
			Prefix: "◆", Suffix: "1d", Detail: "acme/widget",
		},
	}
	f.Draw(func(fr *Frame) { l.Draw(fr, NewRect(0, 0, 24, 4)) })
	// Row 0 is selected, two lines tall with gutter, prefix, suffix and detail.
	line0 := f.Line(0)
	line1 := f.Line(1)
	if got := f.Buffer().Get(0, 0).Sym; got != "▌" {
		t.Errorf("selection marker = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Style.BG; got != f.Theme().Selection.BG {
		t.Errorf("selection BG = %v", got)
	}
	for _, want := range []string{"●", "Fix login bug", "2h"} {
		if !containsString(line0, want) {
			t.Errorf("row 0 = %q, missing %q", line0, want)
		}
	}
	if !containsString(line1, "acme/widget") {
		t.Errorf("row 1 = %q", line1)
	}
	if got := f.Buffer().Get(2, 2).Sym; got != "◆" {
		t.Errorf("unselected prefix = %q at row 2", got)
	}
	if cell := f.Buffer().Get(4, 2); !cell.Style.Bold {
		t.Errorf("first span should be bold: %+v", cell.Style)
	}
	if got := f.Buffer().Get(8, 2).Style.FG; got != Hex("#58a6ff") {
		t.Errorf("span FG = %v", got)
	}
	if got := f.Buffer().Get(8, 2).Style.Bold; got {
		t.Errorf("span bold should not bleed")
	}
	// Moving down selects the rich item and scrolls both lines into view.
	f.Press(KeyDown)
	f.Draw(func(fr *Frame) { l.Draw(fr, NewRect(0, 0, 24, 4)) })
	if l.Selected() != 1 {
		t.Fatalf("selected = %d, want 1", l.Selected())
	}
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) {
		l.Draw(fr, NewRect(0, 0, 24, 4))
		activated = activated || l.Activated()
	})
	if !activated {
		t.Error("rich item did not activate")
	}
}

func containsString(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
