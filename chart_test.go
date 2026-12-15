package onyx

import (
	"strings"
	"testing"
)

func TestChartDrawsBraille(t *testing.T) {
	f := NewTestFrame(8, 4)
	Chart{Series: []Series{{Values: []float64{0, 1, 0, 1}}}, Min: 0, Max: 1}.Draw(f.Frame, f.Rect())
	if !hasBraille(f) {
		t.Fatalf("chart = %q", f.Text())
	}
}

func TestChartDrawsAxes(t *testing.T) {
	f := NewTestFrame(12, 5)
	Chart{
		Series:  []Series{{Values: []float64{0, 1}}},
		Min:     0,
		Max:     1,
		YAxis:   true,
		XLabels: []string{"a", "b"},
	}.Draw(f.Frame, f.Rect())
	if f.Line(0) == "" || !strings.Contains(f.Line(0), "1") {
		t.Fatalf("high axis = %q", f.Line(0))
	}
	if !strings.Contains(f.Line(3), "0") {
		t.Fatalf("low axis = %q", f.Line(3))
	}
	if !strings.Contains(f.Line(4), "a") || !strings.Contains(f.Line(4), "b") {
		t.Fatalf("x labels = %q", f.Line(4))
	}
	if !hasBraille(f) {
		t.Fatal("axes removed the plot")
	}
}

func hasBraille(f *TestFrame) bool {
	for _, r := range f.Text() {
		if r >= 0x2800 && r <= 0x28ff {
			return true
		}
	}
	return false
}
