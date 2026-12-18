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

func TestMarkdownCodeBlocksUseThemeCodeSurface(t *testing.T) {
	f := NewTestFrame(16, 4)
	Markdown{Text: "```\ncode\n```"}.Draw(f.Frame, f.Rect())
	if got := f.Buffer().Get(0, 0).Style.BG; got != f.Theme().Code.BG {
		t.Errorf("code line BG = %v, want %v", got, f.Theme().Code.BG)
	}
	// Code fill spans the full available width, not just the glyphs.
	if got := f.Buffer().Get(15, 0).Style.BG; got != f.Theme().Code.BG {
		t.Errorf("code fill BG = %v", got)
	}
	if got := f.Buffer().Get(0, 0).Style.FG; got != f.Theme().Code.FG {
		t.Errorf("code FG = %v, want %v", got, f.Theme().Code.FG)
	}
}

func TestMarkdownInlineCodeUsesThemeSlot(t *testing.T) {
	f := NewTestFrame(12, 1)
	Markdown{Text: "run `volt`"}.Draw(f.Frame, f.Rect())
	if got := f.Buffer().Get(4, 0).Style.FG; got != f.Theme().InlineCode.FG {
		t.Errorf("inline code FG = %v, want %v", got, f.Theme().InlineCode.FG)
	}
}
