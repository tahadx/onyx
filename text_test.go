package onyx

import "testing"

func TestTextRenderWrapAlign(t *testing.T) {
	f := NewTestFrame(10, 3)
	Text{Text: "one two three", Wrap: true}.Draw(f.Frame, NewRect(0, 0, 7, 3))
	if got := f.Text(); got != "one two\nthree" {
		t.Errorf("wrapped = %q", got)
	}
	f = NewTestFrame(6, 1)
	Text{Text: "hi", Align: AlignRight, Style: Style{Bold: true}}.Draw(f.Frame, NewRect(0, 0, 6, 1))
	if got := f.Text(); got != "    hi" {
		t.Errorf("aligned = %q", got)
	}
	if !f.Buffer().Get(4, 0).Style.Bold {
		t.Error("explicit style not applied")
	}
	f = NewTestFrame(6, 1)
	Text{Text: "hi", Align: AlignCenter}.Draw(f.Frame, NewRect(0, 0, 6, 1))
	if got := f.Text(); got != "  hi" {
		t.Errorf("centered = %q", got)
	}
}

func TestTextDefaultStyleAndClip(t *testing.T) {
	f := NewTestFrame(5, 1)
	Text{Text: "abcdef"}.Draw(f.Frame, NewRect(0, 0, 5, 1))
	if got := f.Text(); got != "abcde" {
		t.Errorf("clipped = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Style.FG; got != f.Theme().Text.FG {
		t.Errorf("default style = %v, want %v", got, f.Theme().Text.FG)
	}
}

func TestTextMeasure(t *testing.T) {
	m := (Text{Text: "one two three", Wrap: true}).measure(7, 5)
	if m.W != 7 || m.H != 2 {
		t.Errorf("wrap measure = %+v", m)
	}
	m = (Text{Text: "hello"}).measure(20, 5)
	if m.W != 5 || m.H != 1 {
		t.Errorf("natural measure = %+v", m)
	}
}

func TestTextSpansStylesAndWrap(t *testing.T) {
	f := NewTestFrame(10, 2)
	red := Style{FG: Hex("#ff0000")}
	blue := Style{FG: Hex("#0000ff")}
	Text{Spans: []Span{
		{Text: "hel", Style: red},
		{Text: "lo ", Style: blue},
		{Text: "world", Style: Style{Bold: true}},
	}, Wrap: true}.Draw(f.Frame, NewRect(0, 0, 6, 2))
	if got := f.Line(0); got != "hello" {
		t.Errorf("span line 0 = %q", got)
	}
	if got := f.Line(1); got != "world" {
		t.Errorf("span line 1 = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#ff0000") {
		t.Errorf("span first cell FG = %v", got)
	}
	if got := f.Buffer().Get(3, 0).Style.FG; got != Hex("#0000ff") {
		t.Errorf("span second cell FG = %v", got)
	}
	if !f.Buffer().Get(0, 1).Style.Bold {
		t.Error("span bold missing on wrapped line")
	}

	m := (Text{Spans: []Span{{Text: "hello "}, {Text: "world"}}, Wrap: true}).measure(6, 5)
	if m.W != 5 || m.H != 2 {
		t.Errorf("spans measure = %+v", m)
	}

	f = NewTestFrame(8, 1)
	Text{Spans: []Span{{Text: "ab", Style: red}, {Text: "cd", Style: blue}}, Align: AlignCenter}.Draw(f.Frame, NewRect(0, 0, 8, 1))
	if got := f.Line(0); got != "  abcd" {
		t.Errorf("centered spans = %q", got)
	}
	if got := f.Buffer().Get(4, 0).Style.FG; got != Hex("#0000ff") {
		t.Errorf("aligned span style = %v", got)
	}
}

func TestTextSpansMultilineAndLongWord(t *testing.T) {
	f := NewTestFrame(8, 3)
	Text{Spans: []Span{{Text: "a\n\nb"}}}.Draw(f.Frame, NewRect(0, 0, 8, 3))
	if got := f.Text(); got != "a\n\nb" {
		t.Errorf("multiline spans = %q", got)
	}
	f = NewTestFrame(4, 2)
	Text{Spans: []Span{{Text: "abcdefgh"}}, Wrap: true}.Draw(f.Frame, NewRect(0, 0, 4, 2))
	if got := f.Text(); got != "abcd\nefgh" {
		t.Errorf("long word spans = %q", got)
	}
}
