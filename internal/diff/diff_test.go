package diff

import (
	"reflect"
	"testing"
)

func TestCells(t *testing.T) {
	cur := []int{1, 2, 3, 4, 5}
	prev := []int{1, 9, 3, 4, 0}

	got := Cells(cur, prev)
	if want := []int{1, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("Cells = %v, want %v", got, want)
	}
}

func TestCellsEmpty(t *testing.T) {
	if got := Cells([]int{1, 2}, []int{1, 2}); got != nil {
		t.Errorf("Cells = %v, want nil", got)
	}
}
