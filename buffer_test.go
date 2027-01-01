package onyx

import "testing"

func TestBufferPutAndClip(t *testing.T) {
	b := newBuffer(4, 2)
	b.PutString(0, 0, "hi", Style{Bold: true})
	if got := b.Get(0, 0); got.Sym != "h" || !got.Style.Bold {
		t.Errorf("cell = %+v", got)
	}
	b.PushClip(NewRect(1, 0, 2, 1))
	b.Put(0, 0, Cell{Sym: "x"})
	b.Put(2, 0, Cell{Sym: "y"})
	b.PopClip()
	if b.Get(0, 0).Sym != "h" || b.Get(2, 0).Sym != "y" {
		t.Errorf("clip wrong: %+v %+v", b.Get(0, 0), b.Get(2, 0))
	}
	if b.Cell(0, 0) == nil {
		t.Error("Cell returned nil")
	}
}

func TestBufferFillAndAdaptive(t *testing.T) {
	b := newBuffer(2, 1)
	b.scheme = ColorSchemeLight
	b.Fill(Cell{Sym: " ", Style: Style{FG: LightDark(Hex("#111111"), Hex("#eeeeee"))}})
	if got := b.Get(0, 0).Style.FG; got != Hex("#111111") {
		t.Errorf("adaptive fill = %v", got)
	}
	if got := b.Get(5, 0); got != (Cell{}) {
		t.Errorf("out of range Get = %+v", got)
	}
	b.FillRect(NewRect(0, 0, 1, 1), Cell{Sym: "x"})
	if b.Get(0, 0).Sym != "x" || b.Get(1, 0).Sym != " " {
		t.Errorf("FillRect wrong")
	}
}

func TestPutTextClipsWithEllipsis(t *testing.T) {
	f := NewTestFrame(8, 1)
	f.Draw(func(fr *Frame) {
		buf := fr.Buffer()
		if n := buf.PutText(0, 0, 4, "abcdef", Style{}); n != 4 {
			t.Errorf("PutText returned %d, want 4", n)
		}
		buf.PutString(5, 0, "Z", Style{})
	})
	if got := f.Line(0); got != "abc… Z" {
		t.Fatalf("line = %q, want %q", got, "abc… Z")
	}
}
