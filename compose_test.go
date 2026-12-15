package onyx

import (
	"strings"
	"testing"
)

func TestComposeJoinPadWidthAndBorder(t *testing.T) {
	joined := JoinHorizontal(1, "ab", "c\nd")
	if joined != "ab c\n   d" {
		t.Fatalf("horizontal = %q", joined)
	}
	stacked := JoinVertical(1, "a", "b")
	if stacked != "a\n\nb" {
		t.Fatalf("vertical = %q", stacked)
	}
	if got := Pad("x", 1); got != "   \n x \n   " {
		t.Fatalf("pad = %q", got)
	}
	styled := Style{Bold: true}.Render("hi")
	if got := SetWidth(styled, 4, AlignRight); visibleWidth(got) != 4 {
		t.Fatalf("width = %q (%d)", got, visibleWidth(got))
	}
	boxed := Enclose("hello", "t", BorderASCII)
	if boxed != "+- t -+\n|hello|\n+-----+" {
		t.Fatalf("border = %q", boxed)
	}
	placed := Place(4, 3, AlignRight, AlignBottom, "ab")
	if placed != "    \n    \n  ab" {
		t.Fatalf("place = %q", placed)
	}
	cut := SetWidth(styled, 2, AlignLeft)
	if visibleWidth(cut) != 2 || !strings.HasSuffix(cut, "\x1b[0m") {
		t.Fatalf("truncate = %q", cut)
	}
	linked := Link("https://example.com", "docs")
	if !strings.Contains(linked, "\x1b]8;;https://example.com\x1b\\") || !strings.Contains(linked, "docs") {
		t.Fatalf("link = %q", linked)
	}
	if Link("bad\x1burl", "docs") != "docs" || Link("", "docs") != "docs" {
		t.Fatal("link accepted an empty or unsafe url")
	}
}
