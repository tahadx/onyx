package onyx

import "testing"

func TestBarChartHorizontalAndVertical(t *testing.T) {
	f := NewTestFrame(16, 2)
	BarChart{
		Labels:     []string{"api", "db"},
		Values:     []float64{1, 2},
		Max:        2,
		Horizontal: true,
	}.Draw(f.Frame, f.Rect())
	if got := f.Line(0); got == "" || !containsRune(got, '█') && !containsRune(got, '▌') {
		t.Fatalf("horizontal = %q", f.Text())
	}
	if f.Line(1) == "" {
		t.Fatal("missing second bar")
	}
	f = NewTestFrame(6, 4)
	BarChart{Labels: []string{"a", "b"}, Values: []float64{1, 3}, Max: 3}.Draw(f.Frame, f.Rect())
	if !containsRune(f.Text(), '█') && !containsRune(f.Text(), '▇') && !containsRune(f.Text(), '▁') {
		t.Fatalf("vertical = %q", f.Text())
	}
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}
