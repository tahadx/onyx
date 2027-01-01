package onyx

import (
	"strings"
	"testing"
)

func TestScrollWheelClipsAndClamps(t *testing.T) {
	f := NewTestFrame(8, 2)
	content := Column{Children: []Widget{
		Text{Text: "a"},
		Text{Text: "b"},
		Text{Text: "c"},
		Text{Text: "d"},
	}}
	s := Scroll{Child: content}
	area := NewRect(0, 0, 8, 2)
	f.Draw(func(fr *Frame) { s.Draw(fr, area) })
	if got := f.Text(); got != "a\nb" {
		t.Fatalf("initial = %q", got)
	}
	f.events = append(f.events, event{kind: eventMouse, x: 1, y: 1, wheel: -1})
	f.Draw(func(fr *Frame) { s.Draw(fr, area) })
	if s.Offset() != 1 {
		t.Fatalf("offset after down wheel = %d", s.Offset())
	}
	if got := f.Text(); got != "b\nc" {
		t.Fatalf("scrolled = %q", got)
	}
	s.SetOffset(99)
	f.Draw(func(fr *Frame) { s.Draw(fr, area) })
	if s.Offset() != 2 {
		t.Fatalf("clamped offset = %d, want 2", s.Offset())
	}
	if got := f.Text(); got != "c\nd" {
		t.Fatalf("bottom = %q", got)
	}
	s.Disabled = true
	s.SetOffset(0)
	f.events = append(f.events, event{kind: eventMouse, x: 1, y: 0, wheel: -1})
	f.Draw(func(fr *Frame) { s.Draw(fr, area) })
	if s.Offset() != 0 {
		t.Fatalf("disabled wheel moved offset to %d", s.Offset())
	}
}

func TestScrollGrowChildFills(t *testing.T) {
	f := NewTestFrame(8, 3)
	var l List
	l.Items = []ListItem{{Text: "one"}, {Text: "two"}, {Text: "three"}, {Text: "four"}}
	s := Scroll{Child: &l}
	f.Draw(func(fr *Frame) { s.Draw(fr, fr.Rect()) })
	if s.Offset() != 0 {
		t.Errorf("grow child offset = %d", s.Offset())
	}
	if got := f.Line(0); got != "▸ one" {
		t.Errorf("grow child line 0 = %q", got)
	}
}

func TestScrollRevealsFocusedChildAndReportsMetrics(t *testing.T) {
	f := NewTestFrame(20, 3)
	var first, second, third Input
	first.Placeholder = "first"
	second.Placeholder = "second"
	third.Placeholder = "third"
	s := Scroll{Child: Column{Children: []Widget{&first, &second, &third}}}

	draw := func() {
		f.Draw(func(fr *Frame) {
			fr.Draw(testRoot(func(fr *Frame, area Rect) {
				(&s).Draw(fr, Rect{X: 0, Y: 0, Width: 20, Height: 3})
			}))
		})
	}
	draw()
	draw()
	if s.ContentHeight() != 3 || s.VisibleHeight() != 3 || s.MaxOffset() != 0 {
		t.Fatalf("metrics content=%d visible=%d max=%d", s.ContentHeight(), s.VisibleHeight(), s.MaxOffset())
	}
	if s.Offset() != 0 {
		t.Fatalf("offset = %d, want 0", s.Offset())
	}

	// Make the content taller than the viewport and tab to the last field.
	var fourth, fifth Input
	fourth.Placeholder = "fourth"
	fifth.Placeholder = "fifth"
	s.Child = Column{Children: []Widget{&first, &second, &third, &fourth, &fifth}}
	draw()
	f.Press(KeyTab)
	f.Press(KeyTab)
	f.Press(KeyTab)
	f.Press(KeyTab)
	draw()
	if s.ContentHeight() != 5 || s.VisibleHeight() != 3 || s.MaxOffset() != 2 {
		t.Fatalf("tall metrics content=%d visible=%d max=%d", s.ContentHeight(), s.VisibleHeight(), s.MaxOffset())
	}
	if s.Offset() != 2 {
		t.Fatalf("offset after tabbing to last field = %d, want 2", s.Offset())
	}
	if got := f.Text(); !strings.Contains(got, "fifth") {
		t.Fatalf("focused field not visible:\n%s", got)
	}
}

func TestScrollClippedChildIsNotClickableOutsideViewport(t *testing.T) {
	f := NewTestFrame(20, 4)
	var hidden Input
	hidden.Placeholder = "hidden"
	var footer Button
	footer.Label = "footer"
	s := Scroll{Child: Column{Children: []Widget{&hidden}}}
	// Put the footer where the clipped child would extend, then draw the
	// Scroll after it so its hidden region is registered later.
	draw := func() {
		f.Draw(func(fr *Frame) {
			fr.Draw(testRoot(func(fr *Frame, area Rect) {
				footer.Draw(fr, Rect{X: 0, Y: 3, Width: 20, Height: 1})
				(&s).Draw(fr, Rect{X: 0, Y: 2, Width: 20, Height: 1})
			}))
		})
	}
	// Content is height 1, so make it taller with filler rows.
	s.Child = Column{Children: []Widget{&hidden, Text{Text: "a"}, Text{Text: "b"}}}
	draw()
	f.Click(1, 3)
	draw()
	if hidden.Focused() {
		t.Fatal("clipped input outside the Scroll viewport took focus")
	}
	if !footer.Focused() {
		t.Fatal("footer did not take focus")
	}
}

func TestScrollKeyboardAndFocus(t *testing.T) {
	f := NewTestFrame(10, 3)
	content := Column{Children: []Widget{
		Text{Text: "a"}, Text{Text: "b"}, Text{Text: "c"}, Text{Text: "d"}, Text{Text: "e"},
	}}
	s := Scroll{Child: content, Focusable: true}
	draw := func() { f.Draw(func(fr *Frame) { s.Draw(fr, Rect{X: 0, Y: 0, Width: 10, Height: 3}) }) }
	draw()
	if !s.Focused() {
		t.Fatal("focusable scroll should claim focus")
	}
	f.Press(KeyDown)
	draw()
	if s.Offset() != 1 {
		t.Fatalf("offset after KeyDown = %d, want 1", s.Offset())
	}
	f.Press('j')
	draw()
	if s.Offset() != 2 {
		t.Fatalf("offset after j = %d, want 2", s.Offset())
	}
	f.Press(KeyEnd)
	draw()
	if s.Offset() != s.MaxOffset() {
		t.Fatalf("offset after End = %d, want %d", s.Offset(), s.MaxOffset())
	}
	if got := f.Text(); !strings.Contains(got, "e") {
		t.Fatalf("bottom text missing:\n%s", got)
	}
	f.Press(KeyHome)
	draw()
	if s.Offset() != 0 {
		t.Fatalf("offset after Home = %d, want 0", s.Offset())
	}

	plain := Scroll{Child: content}
	f.Press(KeyDown)
	f.Draw(func(fr *Frame) { plain.Draw(fr, Rect{X: 0, Y: 0, Width: 10, Height: 3}) })
	if plain.Offset() != 0 || plain.Focused() {
		t.Fatalf("non-focusable scroll moved: offset=%d focused=%v", plain.Offset(), plain.Focused())
	}
}

func TestScrollbarDrawsAndReservesColumn(t *testing.T) {
	f := NewTestFrame(14, 4)
	content := Column{Children: []Widget{
		Text{Text: "row-0"}, Text{Text: "row-1"}, Text{Text: "row-2"},
		Text{Text: "row-3"}, Text{Text: "row-4"}, Text{Text: "row-5"},
	}}
	s := Scroll{Child: content, Scrollbar: true, Focusable: true}
	f.Draw(func(fr *Frame) { s.Draw(fr, Rect{X: 0, Y: 0, Width: 14, Height: 4}) })
	if s.MaxOffset() == 0 {
		t.Fatalf("content should scroll: max=%d", s.MaxOffset())
	}
	full := strings.Split(f.Text(), "\n")
	for i, ln := range full {
		if strings.TrimRight(ln, " ") == "row-"+string(rune('0'+i)) {
			t.Fatalf("row %d did not reserve scrollbar column: %q", i, ln)
		}
	}
	bar := false
	for _, sym := range []string{"│", "█", "▐", "▁", "▂", "▃", "▄", "▅", "▆", "▇"} {
		if strings.Contains(f.Text(), sym) {
			bar = true
			break
		}
	}
	if !bar {
		t.Fatalf("scrollbar not drawn:\n%s", f.Text())
	}
	// Short content still fits within the narrower content column.
	if got := f.Line(0); len([]rune(got)) > 14 {
		t.Fatalf("line wider than viewport: %q", got)
	}
}
