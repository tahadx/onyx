package onyx

import "testing"

func TestTreeExpandCollapseAndSelection(t *testing.T) {
	f := NewTestFrame(24, 5)
	tree := Tree{Nodes: []TreeNode{
		{ID: "src", Text: "src", Children: []TreeNode{
			{ID: "main", Text: "main.go"},
			{ID: "ui", Text: "ui.go"},
		}},
		{ID: "readme", Text: "README.md"},
	}}
	area := NewRect(0, 0, 24, 5)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area) })
	if tree.SelectedID() != "src" || tree.SelectedText() != "src" {
		t.Fatalf("initial id=%q text=%q", tree.SelectedID(), tree.SelectedText())
	}
	if f.Line(0) != "▾ src" || f.Line(1) != "    main.go" || f.Line(2) != "    ui.go" || f.Line(3) != "  README.md" {
		t.Fatalf("initial rows = %q | %q | %q | %q", f.Line(0), f.Line(1), f.Line(2), f.Line(3))
	}
	// Down twice to ui.go, then Left moves to parent src, Left collapses src.
	f.Press(KeyDown, KeyDown)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area) })
	if tree.SelectedID() != "ui" {
		t.Fatalf("selected = %q", tree.SelectedID())
	}
	f.Press(KeyLeft)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area) })
	if tree.SelectedID() != "src" {
		t.Fatalf("left selected = %q", tree.SelectedID())
	}
	f.Press(KeyLeft)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area) })
	if got := f.Line(1); got != "  README.md" && got != "▸ README.md" {
		t.Fatalf("collapsed row1 = %q", got)
	}
	if got := f.Line(0); got != "▸ src" {
		t.Fatalf("collapsed row0 = %q", got)
	}
	// Right expands again.
	f.Press(KeyRight)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area) })
	if got := f.Line(0); got != "▾ src" {
		t.Fatalf("re-expanded row0 = %q", got)
	}
	// Enter activates and toggles the folder.
	activated := false
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { tree.Draw(fr, area); activated = activated || tree.Activated() })
	if !activated {
		t.Fatal("Enter did not activate")
	}
	// Click on README.md row (row 1 after collapse).
	f.Click(1, 1)
	activated = false
	f.Draw(func(fr *Frame) { tree.Draw(fr, area); activated = activated || tree.Activated() })
	if tree.SelectedID() != "readme" || !activated {
		t.Fatalf("click selected=%q activated=%v", tree.SelectedID(), activated)
	}
}

func TestTreeDisabledAndScroll(t *testing.T) {
	f := NewTestFrame(12, 2)
	tree := Tree{Disabled: true, Nodes: []TreeNode{
		{ID: "a", Text: "a"}, {ID: "b", Text: "b"}, {ID: "c", Text: "c"},
	}}
	tree.Collapse("a")
	f.Draw(func(fr *Frame) { tree.Draw(fr, NewRect(0, 0, 12, 2)) })
	if tree.Focused() {
		t.Fatal("disabled tree focused")
	}
	want := withBG(f.Theme().Muted, f.Theme().Background)
	want.Dim = true
	if got := f.Buffer().Get(0, 0).Style; got != want {
		t.Errorf("disabled style = %+v, want %+v", got, want)
	}
}

func TestTreeChanged(t *testing.T) {
	f := NewTestFrame(10, 3)
	var tr Tree
	tr.Nodes = []TreeNode{{Text: "a"}, {Text: "b"}}
	var changed bool
	draw := func() {
		f.Draw(func(fr *Frame) {
			tr.Draw(fr, NewRect(0, 0, 10, 3))
			if !fr.Painting() {
				changed = tr.Changed()
			}
		})
	}
	draw()
	f.Press(KeyDown)
	draw()
	if !changed || tr.Selected() != 1 {
		t.Fatalf("after down changed=%v selected=%d", changed, tr.Selected())
	}
	draw()
	if changed {
		t.Fatal("Changed stayed true on idle draw")
	}
}
