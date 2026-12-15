package onyx

import "testing"

func TestCanvasLine(t *testing.T) {
	f := NewTestFrame(6, 4)
	Canvas{Lines: []CanvasLine{{X0: 0, Y0: 0, X1: 1, Y1: 1}}}.Draw(f.Frame, f.Rect())
	if !hasBraille(f) {
		t.Fatalf("canvas = %q", f.Text())
	}
}
