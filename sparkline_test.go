package onyx

import "testing"

func TestSparkline(t *testing.T) {
	f := NewTestFrame(8, 1)
	Sparkline{Values: []float64{0, 1, 2, 3, 4, 5, 6, 7}}.Draw(f.Frame, NewRect(0, 0, 8, 1))
	if got := f.Line(0); got != "▁▂▃▄▅▆▇█" {
		t.Errorf("sparkline = %q", got)
	}
	f = NewTestFrame(4, 1)
	Sparkline{Values: []float64{-1, 0, 1}, Min: -1, Max: 1}.Draw(f.Frame, NewRect(0, 0, 4, 1))
	if got := f.Line(0); got != "▁▅█" {
		t.Errorf("ranged sparkline = %q", got)
	}
	if got := (Sparkline{Values: []float64{1, 2, 3}}).measure(2, 1); got.W != 2 || got.H != 1 {
		t.Errorf("measure = %+v", got)
	}
}
