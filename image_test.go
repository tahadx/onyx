package onyx

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestImageEncodesAndPlaces(t *testing.T) {
	f := NewTestFrame(10, 3)
	Image{RGBA: []byte{255, 0, 0, 255}, PixelWidth: 1, PixelHeight: 1, Label: "shot"}.Draw(f.Frame, f.Rect())
	if f.Line(1) == "" || !strings.Contains(f.Text(), "shot") {
		t.Fatalf("text = %q", f.Text())
	}
	if len(f.Buffer().images) != 1 || len(f.Buffer().images[0].png) < 8 {
		t.Fatalf("placement = %+v", f.Buffer().images)
	}
	if got := f.Buffer().images[0].png[:8]; string(got) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("png signature = %q", got)
	}
}

func TestEncodePNGRoundTrip(t *testing.T) {
	encoded := encodePNG(2, 1, []byte{255, 0, 0, 255, 0, 0, 255, 128})
	img, err := png.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		t.Fatalf("image type %T", img)
	}
	if got := nrgba.NRGBAAt(0, 0); got != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("origin = %+v", got)
	}
	if got := nrgba.NRGBAAt(1, 0); got != (color.NRGBA{B: 255, A: 128}) {
		t.Fatalf("second = %+v", got)
	}
}

func TestImageDrawsHalfBlockFallback(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "xterm")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("WEZTERM_PANE", "")
	t.Setenv("GHOSTTY_RESOURCES_DIR", "")
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	// 2x2 image: red/green top row, blue/yellow bottom row.
	png := encodePNG(2, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 0, 255,
	})
	f := NewTestFrame(4, 2)
	f.Buffer().DrawImage(Rect{X: 0, Y: 0, Width: 2, Height: 1}, png)
	cell := f.Buffer().Get(0, 0)
	if cell.Sym != "▀" {
		t.Fatalf("cell symbol = %q, want half block", cell.Sym)
	}
	r, g, b, ok := cell.Style.FG.channels()
	if !ok || r != 255 || g != 0 || b != 0 {
		t.Fatalf("top-left fg = %d,%d,%d ok=%v", r, g, b, ok)
	}
	r, g, b, ok = cell.Style.BG.channels()
	if !ok || r != 0 || g != 0 || b != 255 {
		t.Fatalf("bottom-left bg = %d,%d,%d ok=%v", r, g, b, ok)
	}
	if len(f.Buffer().images) != 1 {
		t.Fatalf("kitty placement missing: %+v", f.Buffer().images)
	}
}

func TestImageFallbackUsesThemeBackground(t *testing.T) {
	theme := DefaultTheme()
	theme.Background = RGB(1, 2, 3)
	f := NewTestFrame(4, 2)
	f.SetTheme(theme)
	png := encodePNG(1, 1, []byte{0, 0, 0, 0})
	f.Draw(func(f *Frame) {
		f.Buffer().DrawImage(Rect{X: 0, Y: 0, Width: 1, Height: 1}, png)
	})
	cell := f.Buffer().Get(0, 0)
	r, g, b, ok := cell.Style.FG.channels()
	if !ok || r != 1 || g != 2 || b != 3 {
		t.Fatalf("transparent fg = %d,%d,%d ok=%v", r, g, b, ok)
	}
	r, g, b, ok = cell.Style.BG.channels()
	if !ok || r != 1 || g != 2 || b != 3 {
		t.Fatalf("transparent bg = %d,%d,%d ok=%v", r, g, b, ok)
	}
}

func TestImageKeepsHalfBlockFallbackWithKitty(t *testing.T) {
	png := encodePNG(2, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 0, 255,
	})
	f := NewTestFrame(4, 2)
	f.Buffer().DrawImage(Rect{X: 0, Y: 0, Width: 2, Height: 1}, png)
	// The low-quality cell image is always present underneath, while the
	// sharp Kitty placement is queued above it.
	if cell := f.Buffer().Get(0, 0); cell.Sym != "▀" {
		t.Fatalf("half-block fallback missing, symbol=%q", cell.Sym)
	}
	if len(f.Buffer().images) != 1 {
		t.Fatalf("kitty placement missing: %+v", f.Buffer().images)
	}
}

func TestDrawImageClipsKittyPlacementToClip(t *testing.T) {
	f := NewTestFrame(6, 4)
	raw := encodePNG(4, 4, []byte{
		255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 0, 255,
		255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 0, 255,
		255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 0, 255,
		255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 0, 255,
	})
	buf := f.Buffer()
	buf.PushClip(Rect{X: 1, Y: 1, Width: 3, Height: 2})
	buf.DrawImage(Rect{X: 0, Y: 0, Width: 6, Height: 4}, raw)
	buf.PopClip()
	if len(buf.images) != 1 {
		t.Fatalf("placements = %+v", buf.images)
	}
	got := Rect{X: buf.images[0].x, Y: buf.images[0].y, Width: buf.images[0].w, Height: buf.images[0].h}
	if got != (Rect{X: 1, Y: 1, Width: 3, Height: 2}) {
		t.Fatalf("placement rect = %+v, want clip intersection", got)
	}
	if _, err := png.Decode(bytes.NewReader(buf.images[0].png)); err != nil {
		t.Fatalf("cropped placement is not PNG: %v", err)
	}
}
