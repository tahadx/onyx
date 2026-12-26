package onyx

import "testing"

func TestBufferBackgroundInheritance(t *testing.T) {
	f := NewTestFrame(6, 1)
	outer := Hex("#111111")
	inner := Hex("#222222")
	f.Draw(func(fr *Frame) {
		buf := fr.Buffer()
		buf.PushBackground(outer)
		buf.PutString(0, 0, "a", Style{FG: Hex("#ffffff")})
		buf.PushBackground(inner)
		buf.PutString(1, 0, "b", Style{FG: Hex("#ffffff")})
		buf.PushBackground(ColorReset)
		buf.PutString(2, 0, "c", Style{FG: Hex("#ffffff")})
		buf.PopBackground()
		buf.PopBackground()
		buf.PopBackground()
	})
	if got := f.Buffer().Get(0, 0).Style.BG; got != outer {
		t.Errorf("outer background = %v, want %v", got, outer)
	}
	if got := f.Buffer().Get(1, 0).Style.BG; got != inner {
		t.Errorf("inner background = %v, want %v", got, inner)
	}
	if got := f.Buffer().Get(2, 0).Style.BG; got != ColorReset {
		t.Errorf("opt-out background = %v, want transparent", got)
	}
	// After all pops the theme background is inherited again.
	if got := f.Buffer().Get(5, 0).Style.BG; got != f.Theme().Background {
		t.Errorf("restored background = %v, want %v", got, f.Theme().Background)
	}
}

func TestBlockSurfacePaddingAndTitleStyle(t *testing.T) {
	f := NewTestFrame(12, 5)
	surface := Hex("#101820")
	titleStyle := Style{FG: Hex("#ffcc00"), Bold: true}
	Block{
		Title:       " T ",
		Border:      BorderAll,
		BorderStyle: BorderRounded,
		PaddingX:    2,
		PaddingY:    1,
		Style:       Style{BG: surface},
		TitleStyle:  titleStyle,
		Child:       Text{Text: "hi"},
	}.Draw(f.Frame, NewRect(0, 0, 12, 5))
	// Border, padding, and surface fill use the surface background.
	if got := f.Buffer().Get(0, 0).Style.BG; got != surface {
		t.Errorf("border BG = %v", got)
	}
	if got := f.Buffer().Get(3, 2).Sym; got != "h" {
		t.Errorf("child = %q at x=3, y=2", got)
	}
	if got := f.Buffer().Get(3, 2).Style.BG; got != surface {
		t.Errorf("child BG = %v, want %v", got, surface)
	}
	if got := f.Buffer().Get(1, 0); got.Style.FG != titleStyle.FG || !got.Style.Bold {
		t.Errorf("title style = %+v", got.Style)
	}
}

func TestDialogChildSizingPaddingAndSurface(t *testing.T) {
	f := NewTestFrame(30, 10)
	f.Draw(func(fr *Frame) {
		Dialog{
			Title: " Edit ",
			Width: 20,
			Child: Column{Gap: 1, Children: []Widget{
				Text{Text: "Title"},
				Text{Text: "Description"},
			}},
			Padding: 2,
		}.Draw(fr, fr.Rect())
	})
	// Box is 20 wide and 9 tall, centered at x=5, y=0; padding 2 plus border
	// puts content at x=8, y=3.
	if got := f.Buffer().Get(5, 0).Sym; got != "┌" {
		t.Errorf("dialog corner = %q", got)
	}
	if got := f.Buffer().Get(8, 3).Sym; got != "T" {
		t.Errorf("dialog child = %q at 8,3", got)
	}
	if got := f.Buffer().Get(8, 3).Style.BG; got != f.Theme().Surface {
		t.Errorf("dialog child BG = %v, want surface", got)
	}
	if got := f.Buffer().Get(0, 0).Style.BG; got != f.Theme().Background {
		t.Errorf("outside dialog BG = %v", got)
	}
}

func TestInputAndButtonSurfaces(t *testing.T) {
	f := NewTestFrame(10, 2)
	bg := Hex("#223344")
	input := Input{Style: Style{FG: Hex("#ffffff"), BG: bg}, Placeholder: "search"}
	button := Button{Label: "ok", Style: Style{FG: Hex("#ffffff"), BG: Hex("#00aa88")}}
	f.Draw(func(fr *Frame) {
		button.Draw(fr, NewRect(0, 0, 10, 1))
		input.Draw(fr, NewRect(0, 1, 10, 1))
	})
	if got := f.Buffer().Get(9, 1).Style.BG; got != f.Theme().SurfaceAlt {
		t.Errorf("unfocused input surface BG = %v, want %v", got, f.Theme().SurfaceAlt)
	}
	// Focused filled button keeps its own colors and gains weight/underline.
	st := f.Buffer().Get(4, 0).Style
	if st.BG != Hex("#00aa88") {
		t.Errorf("filled button BG = %v", st.BG)
	}
	if st.FG == Hex("#00aa88") || st.FG == f.Theme().Accent.FG {
		t.Errorf("filled button FG was overwritten: %v", st.FG)
	}
	if !st.Bold || !st.Underline {
		t.Errorf("focused filled button cue = %+v", st)
	}
}
