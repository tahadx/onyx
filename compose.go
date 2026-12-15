package onyx

import "strings"

// JoinVertical stacks blocks with gap blank lines between them.
func JoinVertical(gap int, blocks ...string) string {
	if len(blocks) == 0 {
		return ""
	}
	gap = max(gap, 0)
	var b strings.Builder
	for i, block := range blocks {
		if i > 0 {
			b.WriteByte('\n')
			for range gap {
				b.WriteByte('\n')
			}
		}
		b.WriteString(block)
	}
	return b.String()
}

// JoinHorizontal places blocks side by side, aligned to the top, with gap
// columns between them. Lines are padded to each block's visible width, and
// ANSI color sequences do not count toward that width.
func JoinHorizontal(gap int, blocks ...string) string {
	if len(blocks) == 0 {
		return ""
	}
	gap = max(gap, 0)
	parts := make([][]string, len(blocks))
	widths := make([]int, len(blocks))
	height := 0
	for i, block := range blocks {
		parts[i] = splitLines(block)
		height = max(height, len(parts[i]))
		for _, ln := range parts[i] {
			widths[i] = max(widths[i], visibleWidth(ln))
		}
	}
	var b strings.Builder
	for y := range height {
		if y > 0 {
			b.WriteByte('\n')
		}
		for i, lines := range parts {
			if i > 0 {
				b.WriteString(strings.Repeat(" ", gap))
			}
			ln := ""
			if y < len(lines) {
				ln = lines[y]
			}
			b.WriteString(ln)
			if pad := widths[i] - visibleWidth(ln); pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
			}
		}
	}
	return b.String()
}

// Pad adds n spaces around text on every side.
func Pad(text string, n int) string {
	if n <= 0 {
		return text
	}
	lines := splitLines(text)
	width := 0
	for _, ln := range lines {
		width = max(width, visibleWidth(ln))
	}
	side := strings.Repeat(" ", n)
	blank := strings.Repeat(" ", width+2*n)
	var b strings.Builder
	for range n {
		b.WriteString(blank)
		b.WriteByte('\n')
	}
	for i, ln := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(side)
		b.WriteString(ln)
		if pad := width - visibleWidth(ln); pad > 0 {
			b.WriteString(strings.Repeat(" ", pad))
		}
		b.WriteString(side)
	}
	for range n {
		b.WriteByte('\n')
		b.WriteString(blank)
	}
	return b.String()
}

// Place fits text into a width-by-height box. hAlign places each line.
// vAlign places the block: AlignTop at the top, AlignCenter in the middle,
// AlignBottom at the bottom. Lines past the box are dropped from the opposite
// edge. ANSI sequences do not count as cells, and a truncated line is reset.
func Place(width, height int, hAlign, vAlign Alignment, text string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := splitLines(text)
	fitted := make([]string, len(lines))
	for i, ln := range lines {
		fitted[i] = fitVisible(ln, width, hAlign)
	}
	if len(fitted) > height {
		switch vAlign {
		case AlignBottom:
			fitted = fitted[len(fitted)-height:]
		case AlignCenter:
			extra := len(fitted) - height
			fitted = fitted[extra/2 : extra/2+height]
		default:
			fitted = fitted[:height]
		}
	}
	padLines := height - len(fitted)
	top := 0
	switch vAlign {
	case AlignBottom:
		top = padLines
	case AlignCenter:
		top = padLines / 2
	}
	blank := strings.Repeat(" ", width)
	var b strings.Builder
	for y := range height {
		if y > 0 {
			b.WriteByte('\n')
		}
		if y < top || y >= top+len(fitted) {
			b.WriteString(blank)
			continue
		}
		b.WriteString(fitted[y-top])
	}
	return b.String()
}

// SetWidth pads or truncates each line to width cells. align places the text
// when a line is shorter. ANSI sequences are preserved and do not count as
// cells. A line cut in the middle of a style is reset.
func SetWidth(text string, width int, align Alignment) string {
	width = max(width, 0)
	lines := splitLines(text)
	var b strings.Builder
	for i, ln := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(fitVisible(ln, width, align))
	}
	return b.String()
}

// Enclose draws a border around text using style's box glyphs. title is
// written into the top edge; an empty title leaves that edge plain.
func Enclose(text, title string, style BorderStyle) string {
	lines := splitLines(text)
	width := 0
	for _, ln := range lines {
		width = max(width, visibleWidth(ln))
	}
	g := glyphsFor(style)
	var b strings.Builder
	b.WriteString(g.topLeft)
	b.WriteString(encloseTop(g.horizontal, title, width))
	b.WriteString(g.topRight)
	for _, ln := range lines {
		b.WriteByte('\n')
		b.WriteString(g.vertical)
		b.WriteString(ln)
		if pad := width - visibleWidth(ln); pad > 0 {
			b.WriteString(strings.Repeat(" ", pad))
		}
		b.WriteString(g.vertical)
	}
	b.WriteByte('\n')
	b.WriteString(g.bottomLeft)
	b.WriteString(strings.Repeat(g.horizontal, width))
	b.WriteString(g.bottomRight)
	return b.String()
}

func encloseTop(horizontal, title string, width int) string {
	if title == "" {
		return strings.Repeat(horizontal, width)
	}
	label := " " + title + " "
	if visibleWidth(label) > width {
		label = truncateVisible(label, width)
	}
	pad := width - visibleWidth(label)
	left := pad / 2
	return strings.Repeat(horizontal, left) + label + strings.Repeat(horizontal, pad-left)
}

func splitLines(s string) []string {
	if s == "" {
		return []string{""}
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n")
}

func fitVisible(s string, width int, align Alignment) string {
	w := visibleWidth(s)
	if w == width {
		return s
	}
	if w > width {
		return truncateVisible(s, width)
	}
	pad := width - w
	switch align {
	case AlignRight:
		return strings.Repeat(" ", pad) + s
	case AlignCenter:
		left := pad / 2
		return strings.Repeat(" ", left) + s + strings.Repeat(" ", pad-left)
	default:
		return s + strings.Repeat(" ", pad)
	}
}

func visibleWidth(s string) int {
	w := 0
	for len(s) > 0 {
		if s[0] == 0x1b {
			n := ansiSeqLen(s)
			s = s[n:]
			continue
		}
		size, cw := nextGrapheme(s)
		if size == 0 {
			break
		}
		w += cw
		s = s[size:]
	}
	return w
}

func truncateVisible(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	cut := false
	for len(s) > 0 {
		if s[0] == 0x1b {
			n := ansiSeqLen(s)
			b.WriteString(s[:n])
			s = s[n:]
			continue
		}
		size, cw := nextGrapheme(s)
		if size == 0 || used+cw > width {
			cut = len(s) > 0
			break
		}
		b.WriteString(s[:size])
		used += cw
		s = s[size:]
	}
	if cut && strings.Contains(b.String(), "\x1b") && !strings.HasSuffix(b.String(), "\x1b[0m") {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func ansiSeqLen(s string) int {
	if len(s) < 2 || s[0] != 0x1b {
		return 1
	}
	switch s[1] {
	case '[':
		i := 2
		for i < len(s) && !csiFinal(s[i]) {
			i++
		}
		if i < len(s) {
			i++
		}
		return i
	case ']':
		i := 2
		for i < len(s) {
			if s[i] == 0x07 {
				return i + 1
			}
			if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			i++
		}
		return i
	default:
		return 2
	}
}

func csiFinal(b byte) bool {
	return b >= 0x40 && b <= 0x7e
}
