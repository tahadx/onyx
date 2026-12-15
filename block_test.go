package onyx

import "testing"

func TestBlockRenderPaddingAndChild(t *testing.T) {
	f := NewTestFrame(10, 5)
	child := Text{Text: "hi"}
	Block{Title: " T ", Border: BorderAll, Padding: 1, Child: child}.Draw(f.Frame, NewRect(0, 0, 10, 5))
	if got := f.Buffer().Get(0, 0).Sym; got != "┌" {
		t.Errorf("corner = %q", got)
	}
	if got := f.Buffer().Get(2, 0).Sym; got != "T" {
		t.Errorf("title = %q", got)
	}
	if got := f.Buffer().Get(9, 4).Sym; got != "┘" {
		t.Errorf("bottom-right = %q", got)
	}
	if got := f.Buffer().Get(2, 2).Sym; got != "h" {
		t.Errorf("padded child = %q", got)
	}
	if got := f.Buffer().Get(2, 2).Style; got != f.Theme().Text {
		t.Errorf("child style = %+v", got)
	}
	if got := f.Buffer().Get(0, 0).Style; got != f.Theme().Border {
		t.Errorf("border style = %+v", got)
	}
}

func TestBlockNoBorderPaddingAndPartial(t *testing.T) {
	f := NewTestFrame(6, 3)
	Block{Padding: 1, Child: Text{Text: "x"}}.Draw(f.Frame, NewRect(0, 0, 6, 3))
	if got := f.Buffer().Get(1, 1).Sym; got != "x" {
		t.Errorf("padded child = %q", got)
	}
	if got := f.Buffer().Get(0, 0).Sym; got != "" {
		t.Errorf("no border drew %q", got)
	}

	f = NewTestFrame(5, 3)
	st := Style{FG: Hex("#ff0000")}
	Block{Border: BorderTop | BorderBottom, Style: st}.Draw(f.Frame, NewRect(0, 0, 5, 3))
	if f.Buffer().Get(0, 0).Sym != "─" || f.Buffer().Get(0, 2).Sym != "─" {
		t.Errorf("partial border wrong: %q %q", f.Buffer().Get(0, 0).Sym, f.Buffer().Get(0, 2).Sym)
	}
	if f.Buffer().Get(0, 1).Sym != "" {
		t.Errorf("left edge drawn: %q", f.Buffer().Get(0, 1).Sym)
	}
	if got := f.Buffer().Get(0, 0).Style.FG; got != Hex("#ff0000") {
		t.Errorf("style = %v", got)
	}
	f = NewTestFrame(1, 1)
	Block{Border: BorderAll}.Draw(f.Frame, NewRect(0, 0, 1, 1))
	if f.Text() != "" {
		t.Errorf("tiny block drew %q", f.Text())
	}
}

func TestBlockBorderStylesAndTitleAlign(t *testing.T) {
	cases := []struct {
		style  BorderStyle
		corner string
		edge   string
	}{
		{BorderRounded, "╭", "─"},
		{BorderDouble, "╔", "═"},
		{BorderHeavy, "┏", "━"},
		{BorderASCII, "+", "-"},
	}
	for _, tc := range cases {
		f := NewTestFrame(10, 3)
		Block{Title: " t ", Border: BorderAll, BorderStyle: tc.style}.Draw(f.Frame, NewRect(0, 0, 10, 3))
		if got := f.Buffer().Get(0, 0).Sym; got != tc.corner {
			t.Errorf("style %v corner = %q, want %q", tc.style, got, tc.corner)
		}
		if got := f.Buffer().Get(9, 2).Sym; tc.style == BorderASCII && got != "+" {
			t.Errorf("style %v bottom right = %q", tc.style, got)
		} else if tc.style != BorderASCII && got != map[BorderStyle]string{
			BorderRounded: "╯", BorderDouble: "╝", BorderHeavy: "┛",
		}[tc.style] {
			t.Errorf("style %v bottom right = %q", tc.style, got)
		}
		if got := f.Buffer().Get(5, 0).Sym; got != tc.edge {
			t.Errorf("style %v horizontal = %q, want %q", tc.style, got, tc.edge)
		}
	}

	f := NewTestFrame(12, 3)
	Block{Title: " hi ", Border: BorderAll, TitleAlign: AlignCenter}.Draw(f.Frame, NewRect(0, 0, 12, 3))
	if got := f.Line(0); got != "┌─── hi ───┐" {
		t.Errorf("centered title = %q", got)
	}
	if got := f.Buffer().Get(5, 0).Sym; got != "h" {
		t.Errorf("center title start = %q", got)
	}
	f = NewTestFrame(12, 3)
	Block{Title: "hi", Border: BorderAll, TitleAlign: AlignRight}.Draw(f.Frame, NewRect(0, 0, 12, 3))
	if got := f.Line(0); got != "┌────────hi┐" {
		t.Errorf("right title = %q", got)
	}
	f = NewTestFrame(12, 3)
	Dialog{Title: " T ", Body: "b", BorderStyle: BorderRounded, TitleAlign: AlignCenter}.Draw(f.Frame, NewRect(0, 0, 12, 3))
	if got := f.Buffer().Get(2, 0).Sym; got != "╭" {
		t.Errorf("dialog rounded corner = %q", got)
	}
}
