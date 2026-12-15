package onyx

import "testing"

func TestRectGeometry(t *testing.T) {
	r := NewRect(2, 3, 10, 5)
	if r.Center() != (Point{X: 7, Y: 5}) {
		t.Errorf("Center = %+v", r.Center())
	}
	if got := r.Inset(1); got != NewRect(3, 4, 8, 3) {
		t.Errorf("Inset(1) = %+v", got)
	}
	if got := r.Top(2); got != NewRect(2, 3, 10, 2) {
		t.Errorf("Top(2) = %+v", got)
	}
	if got := r.Bottom(2); got != NewRect(2, 6, 10, 2) {
		t.Errorf("Bottom(2) = %+v", got)
	}
	if got := r.Left(3); got != NewRect(2, 3, 3, 5) {
		t.Errorf("Left(3) = %+v", got)
	}
	if got := r.Right(3); got != NewRect(9, 3, 3, 5) {
		t.Errorf("Right(3) = %+v", got)
	}
	if !r.Contains(2, 3) || r.Contains(12, 8) || r.Contains(1, 3) {
		t.Error("Contains bounds wrong")
	}
	if got := r.Centered(4, 2); got != NewRect(5, 4, 4, 2) {
		t.Errorf("Centered = %+v", got)
	}
	if got := r.Intersection(NewRect(0, 0, 5, 5)); got != NewRect(2, 3, 3, 2) {
		t.Errorf("Intersection = %+v", got)
	}
	if got := r.Translate(1, -1); got != NewRect(3, 2, 10, 5) {
		t.Errorf("Translate = %+v", got)
	}
	rows := r.SplitHeight(2)
	if len(rows) != 2 || rows[0].Height != 3 || rows[1].Height != 2 {
		t.Errorf("SplitHeight = %+v", rows)
	}
	cols := r.SplitWidth(3)
	if len(cols) != 3 || cols[0].Width != 4 || cols[1].Width != 3 || cols[2].Width != 3 {
		t.Errorf("SplitWidth = %+v", cols)
	}
}

func TestRectClamp(t *testing.T) {
	bounds := NewRect(0, 0, 10, 5)
	if got := NewRect(8, 3, 5, 4).Clamp(bounds); got != NewRect(5, 1, 5, 4) {
		t.Errorf("Clamp = %+v", got)
	}
}
