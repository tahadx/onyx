package onyx

import (
	"strings"
	"testing"
)

func TestMarkdownDrawsSubset(t *testing.T) {
	src := "# Title\n\n**bold** and `code`\n\n- item\n\n> quote\n\n---\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	f := NewTestFrame(24, 16)
	Markdown{Text: src}.Draw(f.Frame, f.Rect())
	got := f.Text()
	for _, want := range []string{"Title", "bold", "code", "item", "quote", "a", "1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q\n%s", want, got)
		}
	}
	if strings.Contains(got, "**") || strings.Contains(got, "`code`") {
		t.Fatalf("raw markup left in frame\n%s", got)
	}
	m := Markdown{Text: src}.measure(24, 100)
	if m.H < 8 || m.growH {
		t.Fatalf("measure = %+v", m)
	}
}

func TestMarkdownTextLink(t *testing.T) {
	got := MarkdownText("[docs](https://example.com)")
	if !strings.Contains(got, "\x1b]8;;https://example.com") || !strings.Contains(got, "docs") {
		t.Fatalf("link = %q", got)
	}
	if strings.Contains(got, "](https://example.com)") {
		t.Fatalf("raw link left in %q", got)
	}
	if !strings.Contains(MarkdownText("café"), "café") {
		t.Fatal("markdown split a multi-byte word")
	}
}
