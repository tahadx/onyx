package onyx

import "testing"

type rectRecorder struct {
	rects []Rect
}

func (r *rectRecorder) Draw(_ *Frame, area Rect) {
	r.rects = append(r.rects, area)
}

type sizedRecorder struct {
	w, h         int
	growW, growH bool
	rects        []Rect
}

func (r *sizedRecorder) measure(maxW, maxH int) metrics {
	return metrics{W: min(r.w, maxW), H: min(r.h, maxH), growW: r.growW, growH: r.growH}
}

func (r *sizedRecorder) Draw(_ *Frame, area Rect) {
	r.rects = append(r.rects, area)
}

func TestColumnFixedAndFill(t *testing.T) {
	f := NewTestFrame(12, 10)
	head := &sizedRecorder{w: 12, h: 1}
	body := &sizedRecorder{growH: true}
	foot := &sizedRecorder{w: 12, h: 2}

	f.Frame.Draw(Column{Gap: 1, Children: []Widget{head, body, foot}})
	if head.rects[0] != NewRect(0, 0, 12, 1) {
		t.Errorf("head = %+v", head.rects[0])
	}
	if body.rects[0] != NewRect(0, 2, 12, 5) {
		t.Errorf("body = %+v", body.rects[0])
	}
	if foot.rects[0] != NewRect(0, 8, 12, 2) {
		t.Errorf("foot = %+v", foot.rects[0])
	}
}

func TestRowWeightsByFillAndWidth(t *testing.T) {
	f := NewTestFrame(20, 3)
	left := &sizedRecorder{w: 3, h: 1}
	mid := &sizedRecorder{growW: true}
	right := &sizedRecorder{w: 3, h: 1}
	f.Frame.Draw(Row{Gap: 1, Children: []Widget{Width(5, left), mid, Width(4, right)}})
	if left.rects[0] != NewRect(0, 0, 5, 3) {
		t.Errorf("left = %+v", left.rects[0])
	}
	if mid.rects[0] != NewRect(6, 0, 9, 3) {
		t.Errorf("mid = %+v", mid.rects[0])
	}
	if right.rects[0] != NewRect(16, 0, 4, 3) {
		t.Errorf("right = %+v", right.rects[0])
	}
}

func TestWidthHeightCrossAxis(t *testing.T) {
	f := NewTestFrame(10, 5)
	a := &sizedRecorder{w: 2, h: 1}
	b := &sizedRecorder{w: 2, h: 1}
	f.Frame.Draw(Column{Gap: 0, Children: []Widget{Width(4, a), b}})
	if a.rects[0] != NewRect(0, 0, 4, 1) {
		t.Errorf("width-wrapped = %+v", a.rects[0])
	}
	if b.rects[0] != NewRect(0, 1, 10, 1) {
		t.Errorf("stretched = %+v", b.rects[0])
	}

	f = NewTestFrame(10, 5)
	c := &sizedRecorder{w: 2, h: 1}
	d := &sizedRecorder{w: 2, h: 1}
	f.Frame.Draw(Row{Gap: 0, Children: []Widget{Height(2, c), d}})
	if c.rects[0] != NewRect(0, 0, 2, 2) {
		t.Errorf("height-wrapped = %+v", c.rects[0])
	}
	if d.rects[0] != NewRect(2, 0, 2, 5) {
		t.Errorf("stretched = %+v", d.rects[0])
	}
}

func TestBlockAndNestedLayout(t *testing.T) {
	f := NewTestFrame(12, 10)
	body := &sizedRecorder{w: 4, h: 1}
	list := &rectRecorder{}
	f.Frame.Draw(Column{
		Children: []Widget{
			Block{
				Title:   " T ",
				Border:  BorderAll,
				Padding: 1,
				Child:   body,
			},
			list,
		},
	})
	if body.rects[0] != NewRect(2, 2, 8, 1) {
		t.Errorf("block child = %+v", body.rects[0])
	}
	if list.rects[0] != NewRect(0, 5, 12, 5) {
		t.Errorf("list = %+v", list.rects[0])
	}
}

func TestCustomWidgetFills(t *testing.T) {
	f := NewTestFrame(8, 4)
	rec := &rectRecorder{}
	f.Frame.Draw(rec)
	if rec.rects[0] != NewRect(0, 0, 8, 4) {
		t.Errorf("custom fill = %+v", rec.rects[0])
	}
}

func TestStackOverflowAndEmpty(t *testing.T) {
	f := NewTestFrame(5, 3)
	a := &sizedRecorder{w: 4, h: 3}
	b := &sizedRecorder{w: 4, h: 3}
	f.Frame.Draw(Row{Gap: 1, Children: []Widget{a, b}})
	if a.rects[0].Width != 4 || len(b.rects) != 0 {
		t.Errorf("overflow widths = %d, second drawn = %d", a.rects[0].Width, len(b.rects))
	}
	f2 := NewTestFrame(5, 3)
	f2.Frame.Draw(Column{})
	f2.Frame.Draw(Block{})
}

func TestCenterNaturalSize(t *testing.T) {
	f := NewTestFrame(20, 10)
	child := &sizedRecorder{w: 6, h: 2}
	f.Frame.Draw(Center(child))
	if child.rects[0] != NewRect(7, 4, 6, 2) {
		t.Errorf("centered = %+v", child.rects[0])
	}
}

func TestCenterFillWidgetUsesWholeArea(t *testing.T) {
	f := NewTestFrame(12, 4)
	var l List
	l.Items = []ListItem{{Text: "a"}, {Text: "b"}, {Text: "c"}, {Text: "d"}}
	f.Draw(func(fr *Frame) { Center(&l).Draw(fr, fr.Rect()) })
	if got := f.Line(3); got != "d" {
		t.Errorf("centered list row 3 = %q", got)
	}
}

func TestSpacePushesSiblings(t *testing.T) {
	f := NewTestFrame(10, 5)
	f.Frame.Draw(Column{Children: []Widget{
		Text{Text: "top"},
		Space{},
		Text{Text: "bottom"},
	}})
	if got := f.Line(0); got != "top" {
		t.Errorf("row 0 = %q", got)
	}
	if got := f.Line(4); got != "bottom" {
		t.Errorf("row 4 = %q", got)
	}
	f = NewTestFrame(10, 1)
	f.Frame.Draw(Row{Children: []Widget{
		Text{Text: "left"},
		Space{},
		Text{Text: "right"},
	}})
	if got := f.Line(0); got != "left right" {
		t.Errorf("row = %q", got)
	}
}

func TestPercentAndMinSize(t *testing.T) {
	f := NewTestFrame(20, 4)
	left := &sizedRecorder{w: 2, h: 1}
	right := &sizedRecorder{w: 2, h: 1}
	f.Frame.Draw(Row{Children: []Widget{PercentWidth(50, left), right}})
	if left.rects[0].Width != 10 {
		t.Fatalf("percent width = %d", left.rects[0].Width)
	}

	f = NewTestFrame(20, 6)
	tall := &sizedRecorder{w: 2, h: 1}
	f.Frame.Draw(Column{Children: []Widget{PercentHeight(50, tall)}})
	if tall.rects[0].Height != 3 {
		t.Fatalf("percent height = %d", tall.rects[0].Height)
	}

	f = NewTestFrame(20, 1)
	narrow := &sizedRecorder{w: 2, h: 1}
	f.Frame.Draw(Row{Children: []Widget{MinWidth(6, narrow), Space{}}})
	if narrow.rects[0].Width != 6 {
		t.Fatalf("min width = %d", narrow.rects[0].Width)
	}

	f = NewTestFrame(10, 1)
	fixed := &sizedRecorder{w: 2, h: 1}
	flex := &sizedRecorder{w: 1, h: 1, growW: true}
	f.Frame.Draw(Row{Children: []Widget{Width(2, fixed), Weight(1, MinWidth(6, flex))}})
	if flex.rects[0].Width < 6 {
		t.Fatalf("flex min = %d", flex.rects[0].Width)
	}

	f = NewTestFrame(4, 1)
	clipped := &sizedRecorder{w: 1, h: 1, growW: true}
	f.Frame.Draw(Row{Children: []Widget{Weight(1, MinWidth(6, clipped))}})
	if clipped.rects[0].Width != 4 {
		t.Fatalf("clipped min = %d", clipped.rects[0].Width)
	}
}

func TestMaxWidthAndMaxHeight(t *testing.T) {
	f := NewTestFrame(20, 5)
	f.Frame.Draw(Column{Children: []Widget{
		MaxWidth(6, Text{Text: "abcdefgh"}),
		MaxWidth(6, Text{Text: "hi"}),
	}})
	if got := f.Line(0); got != "abcdef" {
		t.Errorf("max width clip = %q", got)
	}
	if got := f.Line(1); got != "hi" {
		t.Errorf("max width natural = %q", got)
	}
	f = NewTestFrame(5, 5)
	f.Frame.Draw(Column{Children: []Widget{
		MaxHeight(2, Column{Children: []Widget{
			Text{Text: "a"}, Text{Text: "b"}, Text{Text: "c"},
		}}),
		Text{Text: "after"},
	}})
	if got := f.Line(0); got != "a" || f.Line(1) != "b" {
		t.Errorf("max height rows = %q %q", f.Line(0), f.Line(1))
	}
	if got := f.Line(2); got != "after" {
		t.Errorf("after max height = %q", got)
	}
}

func TestRowWrappedTextHeight(t *testing.T) {
	f := NewTestFrame(12, 4)
	f.Frame.Draw(Column{Children: []Widget{
		Row{Children: []Widget{
			Width(5, Text{Text: "hello world", Wrap: true}),
			Text{Text: "x"},
		}},
		Text{Text: "after"},
	}})
	// Row allocates the fixed width 5; "hello world" wraps to "hello" /
	// "world" and "x" sits beside it.
	if got := f.Line(0); got != "hellox" {
		t.Errorf("row line 0 = %q", got)
	}
	if got := f.Line(1); got != "world" {
		t.Errorf("row line 1 = %q", got)
	}
	if got := f.Line(2); got != "after" {
		t.Errorf("after wrapped row = %q", got)
	}
}

func TestSpaceInNestedRowKeepsHeight(t *testing.T) {
	f := NewTestFrame(12, 4)
	f.Frame.Draw(Column{Children: []Widget{
		Row{Children: []Widget{
			Text{Text: "left"},
			Space{},
			Text{Text: "right"},
		}},
		Text{Text: "footer"},
	}})
	if got := f.Line(0); got != "left   right" {
		t.Errorf("row = %q", got)
	}
	if got := f.Line(1); got != "footer" {
		t.Errorf("footer row = %q", got)
	}
}

func TestWeightedRowAndColumn(t *testing.T) {
	f := NewTestFrame(13, 6)
	a := &sizedRecorder{w: 1, h: 1}
	b := &sizedRecorder{w: 1, h: 1}
	f.Frame.Draw(Row{Children: []Widget{Weight(1, a), Weight(2, b)}})
	if a.rects[0] != NewRect(0, 0, 4, 6) {
		t.Errorf("weight 1 row = %+v", a.rects[0])
	}
	if b.rects[0] != NewRect(4, 0, 9, 6) {
		t.Errorf("weight 2 row = %+v", b.rects[0])
	}

	f = NewTestFrame(8, 10)
	top := &sizedRecorder{w: 1, h: 1}
	bottom := &sizedRecorder{w: 1, h: 1}
	f.Frame.Draw(Column{Children: []Widget{Weight(1, top), Weight(3, bottom)}})
	if top.rects[0] != NewRect(0, 0, 8, 2) && top.rects[0] != NewRect(0, 0, 8, 3) {
		t.Errorf("weighted column top = %+v", top.rects[0])
	}
	if top.rects[0].Height+bottom.rects[0].Height != 10 {
		t.Errorf("weighted column heights = %d + %d", top.rects[0].Height, bottom.rects[0].Height)
	}
	if bottom.rects[0].Height <= top.rects[0].Height*2 {
		t.Errorf("weighted column not proportional: %+v %+v", top.rects[0], bottom.rects[0])
	}
}

func TestWeightedMixedWithFill(t *testing.T) {
	f := NewTestFrame(12, 2)
	a := &sizedRecorder{w: 2, h: 1}
	b := &sizedRecorder{growW: true}
	f.Frame.Draw(Row{Children: []Widget{a, Weight(2, b)}})
	if a.rects[0].Width != 2 || b.rects[0].Width != 10 {
		t.Errorf("mixed widths = %d, %d", a.rects[0].Width, b.rects[0].Width)
	}
}

func TestWeightedFillChildPropagatesHeight(t *testing.T) {
	f := NewTestFrame(10, 6)
	body := &sizedRecorder{growW: true, growH: true}
	f.Frame.Draw(Column{Children: []Widget{
		Row{Children: []Widget{Weight(1, body)}},
		Text{Text: "footer"},
	}})
	if len(body.rects) == 0 || body.rects[0].Height != 5 {
		t.Fatalf("weighted fill height = %+v", body.rects)
	}
	if got := f.Line(5); got != "footer" {
		t.Errorf("footer = %q", got)
	}
}

type sizedProbe struct {
	size  Size
	drawn Rect
}

func (p *sizedProbe) Measure(maxW, maxH int) Size {
	return Size{
		Width:      min(p.size.Width, maxW),
		Height:     min(p.size.Height, maxH),
		GrowWidth:  p.size.GrowWidth,
		GrowHeight: p.size.GrowHeight,
	}
}

func (p *sizedProbe) Draw(f *Frame, area Rect) {
	p.drawn = area
}

func TestCustomMeasurerNaturalSize(t *testing.T) {
	f := NewTestFrame(20, 5)
	probe := &sizedProbe{size: Size{Width: 7, Height: 2}}
	filler := &sizedProbe{size: Size{GrowWidth: true, GrowHeight: true}}
	f.Draw(func(fr *Frame) {
		fr.Draw(Column{Children: []Widget{probe, filler}})
	})
	if probe.drawn != (Rect{X: 0, Y: 0, Width: 20, Height: 2}) {
		t.Errorf("probe area = %+v, want full width and natural height 2", probe.drawn)
	}
	if filler.drawn != (Rect{X: 0, Y: 2, Width: 20, Height: 3}) {
		t.Errorf("filler area = %+v, want remaining height 3", filler.drawn)
	}

	f.Draw(func(fr *Frame) {
		fr.Draw(Row{Children: []Widget{probe, filler}})
	})
	if probe.drawn != (Rect{X: 0, Y: 0, Width: 7, Height: 5}) {
		t.Errorf("probe in Row = %+v, want natural width 7", probe.drawn)
	}
	if filler.drawn != (Rect{X: 7, Y: 0, Width: 13, Height: 5}) {
		t.Errorf("filler in Row = %+v, want remaining width 13", filler.drawn)
	}
}
