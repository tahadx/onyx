package onyx

import (
	"reflect"
	"testing"
)

func TestWrapText(t *testing.T) {
	got := WrapText("alpha beta gamma delta\n\nabcdefghij kl", 6)
	want := []string{"alpha", "beta", "gamma", "delta", "", "abcdef", "ghij", "kl"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WrapText = %#v, want %#v", got, want)
	}
	if WrapText("a", 0) != nil {
		t.Fatal("zero width should return nil")
	}
}
