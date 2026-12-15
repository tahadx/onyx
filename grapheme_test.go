package onyx

import "testing"

func TestGraphemeBufferAndTruncate(t *testing.T) {
	b := newBuffer(6, 1)
	b.PutString(0, 0, "e\u0301x", Style{})
	if got := b.Get(0, 0).Sym; got != "e\u0301" {
		t.Errorf("combining cell = %q", got)
	}
	if got := b.Get(1, 0).Sym; got != "x" {
		t.Errorf("next cell = %q", got)
	}
	b = newBuffer(6, 1)
	family := "👨‍👩‍👧"
	b.PutString(0, 0, family+"x", Style{})
	if got := b.Get(0, 0).Sym; got != family {
		t.Errorf("emoji cell = %q", got)
	}
	if !b.Get(1, 0).cont || b.Get(2, 0).Sym != "x" {
		t.Errorf("wide continuation wrong: %+v %+v", b.Get(1, 0), b.Get(2, 0))
	}
	if got := TruncateText(family+"x", 2, ""); got != family {
		t.Errorf("TruncateText = %q", got)
	}
	if got := TruncateText("e\u0301x", 1, ""); got != "e\u0301" {
		t.Errorf("TruncateText combining = %q", got)
	}
}

func TestTextWrapGraphemes(t *testing.T) {
	f := NewTestFrame(3, 2)
	family := "👨‍👩‍👧"
	f.Draw(func(fr *Frame) {
		Text{Text: family + family, Wrap: true}.Draw(fr, fr.Rect())
	})
	if got := f.Line(0); got != family {
		t.Errorf("wrapped line 0 = %q", got)
	}
	if got := f.Line(1); got != family {
		t.Errorf("wrapped line 1 = %q", got)
	}
}

func TestUnicodeWidthAndClusters(t *testing.T) {
	cases := []struct {
		s     string
		w     int
		count int
	}{
		{"abc", 3, 3},
		{"e\u0301", 1, 1},
		{"👨‍👩‍👧", 2, 1},
		{"🇺🇸🇬🇧", 4, 2},
		{"한글", 4, 2},
		{"\u1100\u1161\u11a8", 2, 1},
		{"1\ufe0f\u20e3", 1, 1},
		{"\r\n", 0, 1},
		{"\x1b[31m", 4, 5},
		{"\u2e3a", 3, 1},
	}
	for _, tc := range cases {
		if got := TextWidth(tc.s); got != tc.w {
			t.Errorf("TextWidth(%q) = %d, want %d", tc.s, got, tc.w)
		}
		if got := len(splitGraphemes(tc.s)); got != tc.count {
			t.Errorf("clusters(%q) = %d, want %d", tc.s, got, tc.count)
		}
	}
	if RuneWidth('界') != 2 || RuneWidth('a') != 1 || RuneWidth('\u0301') != 0 {
		t.Errorf("RuneWidth wrong")
	}
}
