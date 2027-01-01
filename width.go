package onyx

import "strings"

// TextWidth returns the number of terminal cells s occupies on a single line.
func TextWidth(s string) int {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] >= 0x7f {
			ascii = false
			break
		}
	}
	if ascii {
		return len(s)
	}
	width := 0
	for len(s) > 0 {
		size, w := nextGrapheme(s)
		if size == 0 {
			break
		}
		width += w
		s = s[size:]
	}
	return width
}

// RuneWidth returns the number of terminal cells r occupies.
func RuneWidth(r rune) int {
	return runeWidth(r)
}

// TruncateText cuts s so it fits in w cells, appending tail when truncated.
// It never splits a grapheme cluster.
func TruncateText(s string, w int, tail string) string {
	if w <= 0 {
		return ""
	}
	if TextWidth(s) <= w {
		return s
	}
	if tail != "" {
		tailW := TextWidth(tail)
		if tailW >= w {
			return truncateGraphemes(tail, w)
		}
		w -= tailW
	}
	return truncateGraphemes(s, w) + tail
}

func truncateGraphemes(s string, w int) string {
	var sb strings.Builder
	used := 0
	for len(s) > 0 {
		size, cw := nextGrapheme(s)
		if size == 0 || used+cw > w {
			break
		}
		sb.WriteString(s[:size])
		used += cw
		s = s[size:]
	}
	return sb.String()
}

// splitGraphemes splits s into user-perceived characters (grapheme clusters).
func splitGraphemes(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for len(s) > 0 {
		size, _ := nextGrapheme(s)
		if size == 0 {
			break
		}
		out = append(out, s[:size])
		s = s[size:]
	}
	return out
}

// clustersWidth returns the display width of a grapheme cluster slice.
func clustersWidth(clusters []string) int {
	var w int
	for _, c := range clusters {
		w += TextWidth(c)
	}
	return w
}

// WrapText word-wraps plain text to width cells, preserving explicit lines.
// Words longer than width are hard-broken across lines.
func WrapText(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	var out []string
	for para := range strings.SplitSeq(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := ""
		curW := 0
		for _, w := range words {
			ww := TextWidth(w)
			if curW > 0 && curW+1+ww > width {
				out = append(out, cur)
				cur, curW = "", 0
			}
			if ww > width {
				for ww > width {
					piece := TruncateText(w, width, "")
					if piece == "" {
						break
					}
					if curW > 0 {
						out = append(out, cur)
						cur, curW = "", 0
					}
					out = append(out, piece)
					used := TextWidth(piece)
					for used < len(w) {
						rest := w[used:]
						piece = TruncateText(rest, width, "")
						if piece == "" {
							break
						}
						out = append(out, piece)
						used += len(piece)
					}
					w = ""
					break
				}
				continue
			}
			if curW == 0 {
				cur, curW = w, ww
			} else {
				cur += " " + w
				curW += 1 + ww
			}
		}
		if curW > 0 || cur != "" {
			out = append(out, cur)
		}
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}
