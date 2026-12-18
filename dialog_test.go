package onyx

import "testing"

func TestDialogRenderAndClip(t *testing.T) {
	f := NewTestFrame(20, 8)
	Dialog{Title: "T", Body: "B"}.Draw(f.Frame, NewRect(0, 0, 20, 8))
	if got := f.Buffer().Get(7, 1).Sym; got != "┌" {
		t.Errorf("corner = %q", got)
	}
	if got := f.Buffer().Get(8, 1).Sym; got != "T" {
		t.Errorf("title = %q", got)
	}
	if got := f.Buffer().Get(9, 3).Sym; got != "B" {
		t.Errorf("body = %q", got)
	}
	if got := f.Buffer().Get(9, 3).Style; got != withBG(f.Theme().Text, f.Theme().Surface) {
		t.Errorf("body style = %+v", got)
	}
	if got := f.Buffer().Get(7, 1).Style; got != withBG(f.Theme().Border, f.Theme().Surface) {
		t.Errorf("border style = %+v", got)
	}

	f = NewTestFrame(10, 4)
	Dialog{Title: "Delete?", Body: "Really?"}.Draw(f.Frame, NewRect(0, 0, 10, 4))
	if got := f.Buffer().Get(0, 0).Sym; got != "┌" {
		t.Errorf("clamped corner = %q", got)
	}
	if got := f.Buffer().Get(9, 0).Sym; got != "┐" {
		t.Errorf("clamped right corner = %q", got)
	}
	f = NewTestFrame(4, 2)
	Dialog{Body: "x"}.Draw(f.Frame, NewRect(0, 0, 4, 2))
	if f.Text() != "" {
		t.Errorf("narrow dialog drew %q", f.Text())
	}
}
