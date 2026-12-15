package onyx

import "testing"

func TestTableRenderAndSelect(t *testing.T) {
	f := NewTestFrame(20, 3)
	tab := Table{
		Headers: []string{"name", "count"},
		Rows:    [][]string{{"apples", "3"}, {"pears", "12"}},
	}
	tab.SetSelected(1)
	tab.Draw(f.Frame, NewRect(0, 0, 20, 3))
	want := "name   count\napples 3\npears  12"
	if got := f.Text(); got != want {
		t.Errorf("table = %q, want %q", got, want)
	}
	if got := f.Buffer().Get(0, 0).Style; got != mergeStyle(f.Theme().Muted, Style{Bold: true}) {
		t.Errorf("header style = %+v", got)
	}
	wantSelected := mergeStyle(f.Theme().Text, f.Theme().Selection)
	wantSelected.Bold = true
	if got := f.Buffer().Get(0, 2).Style; got != wantSelected {
		t.Errorf("selected style = %+v, want %+v", got, wantSelected)
	}
}

func TestTableWidthsTruncateAndClip(t *testing.T) {
	f := NewTestFrame(10, 2)
	tab := Table{
		Headers: []string{"a"},
		Rows:    [][]string{{"abcdefghij"}, {"second"}},
		Widths:  []int{4},
	}
	tab.Draw(f.Frame, NewRect(0, 0, 10, 2))
	if got := f.Line(1); got != "abc…" {
		t.Errorf("truncated = %q", got)
	}
	f = NewTestFrame(4, 1)
	clipped := Table{Headers: []string{"long"}, Rows: [][]string{{"x"}}}
	clipped.Draw(f.Frame, NewRect(0, 0, 4, 1))
	if got := f.Line(0); got != "long" {
		t.Errorf("header = %q", got)
	}
}

func TestTableNavigationDisabledAndClick(t *testing.T) {
	f := NewTestFrame(20, 4)
	var tab Table
	tab.Headers = []string{"name"}
	tab.Rows = [][]string{{"a"}, {"b"}, {"c"}}
	area := NewRect(0, 0, 20, 4)
	f.Draw(func(fr *Frame) { tab.Draw(fr, area) })
	if !tab.Focused() || tab.Selected() != 0 {
		t.Fatalf("focus = %v selected = %d", tab.Focused(), tab.Selected())
	}
	f.Press(KeyDown)
	f.Draw(func(fr *Frame) { tab.Draw(fr, area) })
	if tab.Selected() != 1 {
		t.Fatalf("selected = %d", tab.Selected())
	}
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) {
		tab.Draw(fr, area)
		activated = activated || tab.Activated()
	})
	if !activated {
		t.Fatal("Enter did not activate")
	}
	f.Click(0, 3)
	f.Draw(func(fr *Frame) { tab.Draw(fr, area) })
	if tab.Selected() != 2 {
		t.Fatalf("click selected = %d", tab.Selected())
	}
	tab.Disabled = true
	f.Press(KeyUp)
	f.Draw(func(fr *Frame) { tab.Draw(fr, area) })
	if tab.Selected() != 2 || tab.Focused() {
		t.Fatalf("disabled selected = %d focus = %v", tab.Selected(), tab.Focused())
	}
}

func TestTableAlignAndFooter(t *testing.T) {
	f := NewTestFrame(14, 4)
	tab := Table{
		Headers: []string{"item", "qty"},
		Rows:    [][]string{{"apple", "2"}, {"pear", "10"}},
		Align:   []Alignment{AlignLeft, AlignRight},
		Footer:  []string{"total", "12"},
	}
	tab.Draw(f.Frame, NewRect(0, 0, 14, 4))
	want := "item  qty\napple   2\npear   10\ntotal  12"
	if got := f.Text(); got != want {
		t.Errorf("table = %q, want %q", got, want)
	}
}

func TestTableChanged(t *testing.T) {
	f := NewTestFrame(10, 3)
	var tab Table
	tab.Headers = []string{"a"}
	tab.Rows = [][]string{{"one"}, {"two"}}
	var changed bool
	draw := func() {
		f.Draw(func(fr *Frame) {
			tab.Draw(fr, NewRect(0, 0, 10, 3))
			if !fr.Painting() {
				changed = tab.Changed()
			}
		})
	}
	draw()
	f.Press(KeyDown)
	draw()
	if !changed || tab.Selected() != 1 {
		t.Fatalf("after down changed=%v selected=%d", changed, tab.Selected())
	}
	draw()
	if changed {
		t.Fatal("Changed stayed true on idle draw")
	}
}
