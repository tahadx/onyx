package onyx

import "strings"

// Alignment positions rendered text lines within an area.
type Alignment int

const (
	// AlignLeft starts lines at the left edge.
	AlignLeft Alignment = iota
	// AlignCenter centers lines in the area.
	AlignCenter
	// AlignRight ends lines at the right edge.
	AlignRight

	// AlignTop places a block on the top edge. It equals AlignLeft, for Place.
	AlignTop = AlignLeft
	// AlignBottom places a block on the bottom edge. It equals AlignRight, for Place.
	AlignBottom = AlignRight
)

// Text renders plain text, optionally wrapping at word boundaries and
// aligning each line. The zero Text renders nothing.
type Text struct {
	Text string
	// Spans, when non-empty, renders styled runs instead of Text. Wrapping
	// and alignment apply across style boundaries.
	Spans []Span
	Wrap  bool
	Align Alignment
	// Style overrides the frame theme's Text slot for Text and as the base
	// style for Spans.
	Style Style
}

// Span is a styled run of text inside Text.Spans.
type Span struct {
	Text  string
	Style Style
	// link is an OSC 8 target for MarkdownText. Widgets paint Style instead.
	link string
}

func (t Text) measure(maxW, maxH int) metrics {
	if len(t.Spans) > 0 {
		lines := t.richLines(maxW, Style{})
		w := 0
		for _, line := range lines {
			w = max(w, line.width)
		}
		return metrics{W: min(w, maxW), H: min(len(lines), maxH)}
	}
	lines := t.lines(maxW)
	w := 0
	for _, line := range lines {
		w = max(w, TextWidth(line))
	}
	return metrics{W: min(w, maxW), H: min(len(lines), maxH)}
}

// Draw renders the text into area.
func (t Text) Draw(f *Frame, area Rect) {
	buf := f.Buffer()
	st := mergeStyle(f.Theme().Text, t.Style)
	if len(t.Spans) > 0 {
		if area.Width <= 0 || area.Height <= 0 {
			return
		}
		buf.PushClip(area)
		defer buf.PopClip()
		for i, line := range t.richLines(area.Width, st) {
			if i >= area.Height {
				break
			}
			x := area.X
			switch t.Align {
			case AlignCenter:
				x = area.X + (area.Width-line.width)/2
			case AlignRight:
				x = area.X + area.Width - line.width
			}
			x = max(x, area.X)
			for _, c := range line.clusters {
				cw := TextWidth(c.text)
				if cw == 0 {
					continue
				}
				buf.Put(x, area.Y+i, Cell{Sym: c.text, Style: c.style})
				x += cw
			}
		}
		return
	}
	lines := t.lines(area.Width)
	for i, line := range lines {
		if i >= area.Height {
			break
		}
		x := area.X
		switch t.Align {
		case AlignCenter:
			x = area.X + (area.Width-TextWidth(line))/2
		case AlignRight:
			x = area.X + area.Width - TextWidth(line)
		}
		x = max(x, area.X)
		buf.PutString(x, area.Y+i, line, st)
	}
}

type styledCluster struct {
	text  string
	style Style
}

type richLine struct {
	clusters []styledCluster
	width    int
	fillBG   Color
}

// richClusters flattens Spans into styled grapheme clusters. Newlines become
// newline clusters; tabs expand to four spaces.
func (t Text) richClusters(base Style) []styledCluster {
	var out []styledCluster
	for _, span := range t.Spans {
		st := mergeStyle(base, span.Style)
		text := span.Text
		for len(text) > 0 {
			size, _ := nextGrapheme(text)
			if size == 0 {
				break
			}
			cluster := text[:size]
			text = text[size:]
			switch cluster {
			case "\r\n", "\r", "\n":
				out = append(out, styledCluster{text: "\n", style: st})
			case "\t":
				for range 4 {
					out = append(out, styledCluster{text: " ", style: st})
				}
			default:
				out = append(out, styledCluster{text: cluster, style: st})
			}
		}
	}
	return out
}

func (t Text) richLines(maxW int, base Style) []richLine {
	clusters := t.richClusters(base)
	if len(clusters) == 0 {
		return []richLine{{}}
	}
	if !t.Wrap || maxW <= 0 {
		lines := []richLine{{}}
		for _, c := range clusters {
			if c.text == "\n" {
				lines = append(lines, richLine{})
				continue
			}
			cur := &lines[len(lines)-1]
			cur.clusters = append(cur.clusters, c)
			cur.width += TextWidth(c.text)
		}
		return lines
	}

	var lines []richLine
	cur := richLine{}
	flush := func() {
		lines = append(lines, cur)
		cur = richLine{}
	}
	var word []styledCluster
	var wordW int
	var pendingSpace *styledCluster
	flushWord := func() {
		if len(word) == 0 {
			return
		}
		if wordW <= maxW {
			sepW := 0
			if pendingSpace != nil {
				sepW = 1
			}
			if cur.width > 0 && cur.width+sepW+wordW > maxW {
				flush()
			}
			if pendingSpace != nil && cur.width > 0 {
				cur.clusters = append(cur.clusters, *pendingSpace)
				cur.width++
			}
			pendingSpace = nil
			for _, c := range word {
				cur.clusters = append(cur.clusters, c)
				cur.width += TextWidth(c.text)
			}
			word = word[:0]
			wordW = 0
			return
		}
		// A word wider than the line starts on its own line and breaks
		// between grapheme clusters.
		if cur.width > 0 {
			flush()
		}
		pendingSpace = nil
		for _, c := range word {
			cw := TextWidth(c.text)
			if cur.width > 0 && cur.width+cw > maxW {
				flush()
			}
			cur.clusters = append(cur.clusters, c)
			cur.width += cw
		}
		word = word[:0]
		wordW = 0
	}
	for _, c := range clusters {
		switch c.text {
		case "\n":
			flushWord()
			flush()
			pendingSpace = nil
		case " ":
			flushWord()
			if pendingSpace == nil {
				sp := c
				pendingSpace = &sp
			}
		default:
			word = append(word, c)
			wordW += TextWidth(c.text)
		}
	}
	flushWord()
	flush()
	return lines
}

func (t Text) lines(limit int) []string {
	raw := strings.Split(t.Text, "\n")
	if !t.Wrap || limit <= 0 {
		return raw
	}
	var lines []string
	for _, line := range raw {
		words := strings.Fields(line)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		var out []string
		var cur string
		var curW int
		flush := func() {
			if curW > 0 {
				out = append(out, cur)
			}
			cur = ""
			curW = 0
		}
		for _, w := range words {
			wW := TextWidth(w)
			if wW > limit {
				flush()
				var cur string
				curW := 0
				for _, cluster := range splitGraphemes(w) {
					cw := TextWidth(cluster)
					if curW+cw > limit && curW > 0 {
						out = append(out, cur)
						cur = ""
						curW = 0
					}
					cur += cluster
					curW += cw
				}
				if cur != "" {
					out = append(out, cur)
				}
				continue
			}
			if curW > 0 && curW+1+wW > limit {
				flush()
			}
			if curW == 0 {
				cur = w
				curW = wW
			} else {
				cur += " " + w
				curW += 1 + wW
			}
		}
		flush()
		lines = append(lines, out...)
	}
	return lines
}
