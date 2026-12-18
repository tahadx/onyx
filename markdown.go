package onyx

import (
	"io"
	"strings"
	"unicode/utf8"
)

// Markdown draws a practical subset of GitHub-flavored markdown: ATX headings,
// paragraphs, emphasis, inline code, links, lists, quotes, fenced code,
// thematic breaks, and tables. It has a natural height and grows in width, so
// Scroll can move it. Fenced code is not parsed for inline markup.
type Markdown struct {
	Text  string
	Style Style
}

// MarkdownText renders src as a string for CLI output written to os.Stdout.
// Links use OSC 8 when color is enabled for stdout. The same subset as
// Markdown is recognized.
func MarkdownText(src string) string {
	return markdownString(nil, src)
}

// MarkdownTextTo is MarkdownText for the writer w. Nil means os.Stdout.
// Color and OSC 8 links follow w.
func MarkdownTextTo(w io.Writer, src string) string {
	return markdownString(w, src)
}

func markdownString(w io.Writer, src string) string {
	blocks := parseMarkdown(src)
	var b strings.Builder
	for i, block := range blocks {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(block.ansi(w))
	}
	return b.String()
}

func (m Markdown) measure(maxW, maxH int) metrics {
	if maxW <= 0 || strings.TrimSpace(m.Text) == "" {
		return metrics{growW: true}
	}
	lines := m.render(maxW, Theme{})
	w := 0
	for _, line := range lines {
		w = max(w, line.width)
	}
	return metrics{W: min(w, maxW), H: min(len(lines), maxH), growW: true}
}

// Draw paints the markdown into area.
func (m Markdown) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 || strings.TrimSpace(m.Text) == "" {
		return
	}
	lines := m.render(area.Width, f.Theme())
	buf := f.Buffer()
	buf.PushClip(area)
	defer buf.PopClip()
	for i, line := range lines {
		if i >= area.Height {
			break
		}
		if line.fillBG != ColorReset {
			buf.FillRect(Rect{X: area.X, Y: area.Y + i, Width: area.Width, Height: 1},
				Cell{Sym: " ", Style: Style{BG: line.fillBG}})
		}
		x := area.X
		for _, c := range line.clusters {
			w := TextWidth(c.text)
			if w == 0 {
				continue
			}
			buf.Put(x, area.Y+i, Cell{Sym: c.text, Style: c.style})
			x += w
		}
	}
}

func (m Markdown) render(width int, th Theme) []richLine {
	base := mergeStyle(th.Text, m.Style)
	link := th.Accent
	link.Underline = true
	code := th.Code
	if code.isZero() {
		code = Style{Reverse: true}
	}
	inline := th.InlineCode
	if inline.isZero() {
		inline = code
	}
	var lines []richLine
	blocks := parseMarkdown(m.Text)
	for i, block := range blocks {
		if i > 0 {
			lines = append(lines, richLine{})
		}
		lines = append(lines, block.lines(width, base, th, link, code, inline)...)
	}
	return lines
}

type mdKind int

const (
	mdParagraph mdKind = iota
	mdHeading
	mdCode
	mdQuote
	mdList
	mdRule
	mdTable
)

type mdBlock struct {
	kind   mdKind
	text   string
	items  []mdItem
	header []string
	rows   [][]string
}

type mdItem struct {
	marker string
	text   string
}

func parseMarkdown(src string) []mdBlock {
	raw := strings.Split(src, "\n")
	lines := make([]string, len(raw))
	for i, line := range raw {
		lines[i] = strings.TrimRight(line, "\r")
	}
	var blocks []mdBlock
	for i := 0; i < len(lines); {
		trim := strings.TrimSpace(lines[i])
		if trim == "" {
			i++
			continue
		}
		if fence, ok := openFence(trim); ok {
			var body []string
			i++
			for i < len(lines) && !closeFence(strings.TrimSpace(lines[i]), fence) {
				body = append(body, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdCode, text: strings.Join(body, "\n")})
			continue
		}
		if text, ok := atxHeading(trim); ok {
			blocks = append(blocks, mdBlock{kind: mdHeading, text: text})
			i++
			continue
		}
		if isRule(trim) {
			blocks = append(blocks, mdBlock{kind: mdRule})
			i++
			continue
		}
		if i+1 < len(lines) && strings.Contains(trim, "|") && isTableSep(strings.TrimSpace(lines[i+1])) {
			header := splitTableRow(trim)
			i += 2
			var rows [][]string
			for i < len(lines) {
				row := strings.TrimSpace(lines[i])
				if row == "" || !strings.Contains(row, "|") {
					break
				}
				rows = append(rows, splitTableRow(row))
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdTable, header: header, rows: rows})
			continue
		}
		if strings.HasPrefix(trim, ">") {
			var quote []string
			for i < len(lines) {
				row := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(row, ">") {
					break
				}
				row = strings.TrimSpace(strings.TrimPrefix(row, ">"))
				quote = append(quote, row)
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdQuote, text: strings.Join(quote, " ")})
			continue
		}
		if _, _, ok := listMarker(trim); ok {
			var items []mdItem
			for i < len(lines) {
				row := strings.TrimSpace(lines[i])
				mark, item, rowOK := listMarker(row)
				if !rowOK {
					break
				}
				items = append(items, mdItem{marker: mark, text: item})
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdList, items: items})
			continue
		}
		var para []string
		for i < len(lines) {
			row := strings.TrimSpace(lines[i])
			if row == "" || startsBlock(lines, i) {
				break
			}
			para = append(para, row)
			i++
		}
		if len(para) > 0 {
			blocks = append(blocks, mdBlock{kind: mdParagraph, text: strings.Join(para, " ")})
		}
	}
	return blocks
}

func startsBlock(lines []string, i int) bool {
	trim := strings.TrimSpace(lines[i])
	if trim == "" {
		return false
	}
	if _, ok := openFence(trim); ok {
		return true
	}
	if _, ok := atxHeading(trim); ok {
		return true
	}
	if isRule(trim) {
		return true
	}
	if strings.HasPrefix(trim, ">") {
		return true
	}
	if _, _, ok := listMarker(trim); ok {
		return true
	}
	if i+1 < len(lines) && strings.Contains(trim, "|") && isTableSep(strings.TrimSpace(lines[i+1])) {
		return true
	}
	return false
}

func openFence(trim string) (string, bool) {
	switch {
	case strings.HasPrefix(trim, "```"):
		return "```", true
	case strings.HasPrefix(trim, "~~~"):
		return "~~~", true
	default:
		return "", false
	}
}

func closeFence(trim, fence string) bool {
	if !strings.HasPrefix(trim, fence) {
		return false
	}
	for _, r := range trim {
		if string(r) != fence[:1] {
			return false
		}
	}
	return true
}

func atxHeading(trim string) (string, bool) {
	i := 0
	for i < len(trim) && trim[i] == '#' {
		i++
	}
	if i == 0 || i > 6 {
		return "", false
	}
	if i < len(trim) && trim[i] != ' ' {
		return "", false
	}
	text := strings.TrimSpace(trim[i:])
	text = strings.TrimRight(text, "# ")
	return strings.TrimSpace(text), true
}

func isRule(trim string) bool {
	s := strings.ReplaceAll(trim, " ", "")
	if len(s) < 3 {
		return false
	}
	r := s[0]
	if r != '-' && r != '*' && r != '_' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != r {
			return false
		}
	}
	return true
}

func listMarker(trim string) (marker, rest string, ok bool) {
	switch {
	case strings.HasPrefix(trim, "- "), strings.HasPrefix(trim, "* "), strings.HasPrefix(trim, "+ "):
		return "- ", trim[2:], true
	}
	i := 0
	for i < len(trim) && trim[i] >= '0' && trim[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(trim) || trim[i] != '.' || trim[i+1] != ' ' {
		return "", "", false
	}
	return trim[:i+2], trim[i+2:], true
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.Trim(line, "|")
	parts := strings.Split(line, "|")
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = strings.TrimSpace(part)
	}
	return out
}

func isTableSep(line string) bool {
	if !strings.Contains(line, "-") {
		return false
	}
	cells := splitTableRow(line)
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if strings.Trim(cell, " :-") != "" || !strings.Contains(cell, "-") {
			return false
		}
	}
	return true
}

func parseInline(src string, link, code, inline Style) []Span {
	var out []Span
	var plain strings.Builder
	flush := func() {
		if plain.Len() == 0 {
			return
		}
		out = append(out, Span{Text: plain.String()})
		plain.Reset()
	}
	for i := 0; i < len(src); {
		if src[i] == '\\' && i+1 < len(src) {
			_, size := utf8.DecodeRuneInString(src[i+1:])
			if size < 1 {
				size = 1
			}
			plain.WriteString(src[i+1 : i+1+size])
			i += 1 + size
			continue
		}
		if src[i] == '`' {
			end := strings.IndexByte(src[i+1:], '`')
			if end >= 0 {
				flush()
				out = append(out, Span{Text: src[i+1 : i+1+end], Style: inline})
				i += end + 2
				continue
			}
		}
		if strings.HasPrefix(src[i:], "~~") {
			if end := strings.Index(src[i+2:], "~~"); end >= 0 {
				flush()
				out = append(out, emphasize(parseInline(src[i+2:i+2+end], link, code, inline), Style{Strike: true})...)
				i += end + 4
				continue
			}
		}
		if strings.HasPrefix(src[i:], "**") || strings.HasPrefix(src[i:], "__") {
			delim := src[i : i+2]
			if end := strings.Index(src[i+2:], delim); end >= 0 {
				flush()
				out = append(out, emphasize(parseInline(src[i+2:i+2+end], link, code, inline), Style{Bold: true})...)
				i += end + 4
				continue
			}
		}
		if src[i] == '*' || src[i] == '_' {
			end := strings.IndexByte(src[i+1:], src[i])
			if end > 0 {
				flush()
				out = append(out, emphasize(parseInline(src[i+1:i+1+end], link, code, inline), Style{Italic: true})...)
				i += end + 2
				continue
			}
		}
		if label, url, n, ok := parseLink(src[i:]); ok {
			flush()
			st := link
			out = append(out, Span{Text: label, Style: st, link: url})
			i += n
			continue
		}
		_, size := utf8.DecodeRuneInString(src[i:])
		if size < 1 {
			break
		}
		plain.WriteString(src[i : i+size])
		i += size
	}
	flush()
	if len(out) == 0 {
		return []Span{{Text: ""}}
	}
	return out
}

func emphasize(spans []Span, extra Style) []Span {
	out := make([]Span, len(spans))
	for i, span := range spans {
		span.Style = mergeStyle(span.Style, extra)
		out[i] = span
	}
	return out
}

func parseLink(src string) (label, url string, n int, ok bool) {
	if len(src) < 4 || src[0] != '[' {
		return "", "", 0, false
	}
	closeLabel := strings.IndexByte(src, ']')
	if closeLabel <= 0 || closeLabel+1 >= len(src) || src[closeLabel+1] != '(' {
		return "", "", 0, false
	}
	end := strings.IndexByte(src[closeLabel+2:], ')')
	if end < 0 {
		return "", "", 0, false
	}
	return src[1:closeLabel], src[closeLabel+2 : closeLabel+2+end], closeLabel + 2 + end + 1, true
}

func (b mdBlock) lines(width int, base Style, th Theme, link, code, inline Style) []richLine {
	switch b.kind {
	case mdHeading:
		head := th.Title
		head.Bold = true
		return wrapSpans(width, base, []Span{{Text: b.text, Style: head}})
	case mdCode:
		return codeLines(width, base, code, b.text)
	case mdQuote:
		body := wrapSpans(max(width-2, 1), base, parseInline(b.text, link, code, inline))
		bar := th.borderMutedStyle()
		for i := range body {
			body[i].clusters = append([]styledCluster{{text: "│", style: bar}, {text: " ", style: bar}}, body[i].clusters...)
			body[i].width += 2
		}
		return body
	case mdList:
		var lines []richLine
		for _, item := range b.items {
			spans := parseInline(item.text, link, code, inline)
			spans = append([]Span{{Text: item.marker}}, spans...)
			lines = append(lines, wrapSpans(width, base, spans)...)
		}
		return lines
	case mdRule:
		return []richLine{repeatGlyph(glyphsFor(BorderSingle).horizontal, max(width, 0), th.borderMutedStyle())}
	case mdTable:
		return tableLines(width, base, link, code, inline, b.header, b.rows)
	default:
		return wrapSpans(width, base, parseInline(b.text, link, code, inline))
	}
}

func wrapSpans(width int, base Style, spans []Span) []richLine {
	if width <= 0 {
		return nil
	}
	return (Text{Spans: spans, Wrap: true}).richLines(width, base)
}

func codeLines(width int, base, code Style, text string) []richLine {
	st := mergeStyle(base, code)
	fill := st.BG
	if text == "" {
		ln := lineFrom(st, " ")
		ln.fillBG = fill
		return []richLine{ln}
	}
	var lines []richLine
	for line := range strings.SplitSeq(text, "\n") {
		ln := lineFrom(st, TruncateText(line, width, ""))
		ln.fillBG = fill
		lines = append(lines, ln)
	}
	return lines
}

func lineFrom(st Style, text string) richLine {
	clusters := make([]styledCluster, 0, len(text))
	width := 0
	for _, g := range splitGraphemes(text) {
		if g == "\n" {
			continue
		}
		clusters = append(clusters, styledCluster{text: g, style: st})
		width += TextWidth(g)
	}
	return richLine{clusters: clusters, width: width}
}

func repeatGlyph(glyph string, n int, st Style) richLine {
	if n <= 0 || glyph == "" {
		return richLine{}
	}
	clusters := make([]styledCluster, n)
	gw := TextWidth(glyph)
	for i := range n {
		clusters[i] = styledCluster{text: glyph, style: st}
	}
	return richLine{clusters: clusters, width: n * gw}
}

func tableLines(width int, base, link, code, inline Style, header []string, rows [][]string) []richLine {
	cols := len(header)
	for _, row := range rows {
		cols = max(cols, len(row))
	}
	if cols == 0 {
		return nil
	}
	widths := make([]int, cols)
	measure := func(cells []string) {
		for i := 0; i < cols; i++ {
			text := ""
			if i < len(cells) {
				text = cells[i]
			}
			widths[i] = max(widths[i], TextWidth(plainInline(text)))
		}
	}
	measure(header)
	for _, row := range rows {
		measure(row)
	}
	var lines []richLine
	lines = append(lines, tableRow(width, base, link, code, inline, header, widths, true))
	lines = append(lines, repeatGlyph(glyphsFor(BorderSingle).horizontal, max(width, 1), base))
	for _, row := range rows {
		lines = append(lines, tableRow(width, base, link, code, inline, row, widths, false))
	}
	return lines
}

func tableRow(width int, base, link, code, inline Style, cells []string, widths []int, head bool) richLine {
	var spans []Span
	for i, col := range widths {
		if i > 0 {
			spans = append(spans, Span{Text: "  "})
		}
		text := ""
		if i < len(cells) {
			text = cells[i]
		}
		cell := parseInline(text, link, code, inline)
		if head {
			cell = emphasize(cell, Style{Bold: true})
		}
		spans = append(spans, cell...)
		pad := col - TextWidth(plainInline(text))
		if pad > 0 {
			spans = append(spans, Span{Text: strings.Repeat(" ", pad)})
		}
	}
	lines := wrapSpans(max(width, 1), base, spans)
	if len(lines) == 0 {
		return richLine{}
	}
	return lines[0]
}

func plainInline(src string) string {
	var b strings.Builder
	for _, span := range parseInline(src, Style{}, Style{}, Style{}) {
		b.WriteString(span.Text)
	}
	return b.String()
}

func (b mdBlock) ansi(w io.Writer) string {
	switch b.kind {
	case mdHeading:
		return spanString(w, []Span{{Text: b.text, Style: Style{Bold: true}}})
	case mdCode:
		if b.text == "" {
			return Style{Reverse: true}.RenderTo(w, " ")
		}
		var lines []string
		for line := range strings.SplitSeq(b.text, "\n") {
			lines = append(lines, Style{Reverse: true}.RenderTo(w, line))
		}
		return strings.Join(lines, "\n")
	case mdQuote:
		return "│ " + spanString(w, parseInline(b.text, Style{Underline: true}, Style{}, Style{Reverse: true}))
	case mdList:
		var lines []string
		for _, item := range b.items {
			lines = append(lines, item.marker+spanString(w, parseInline(item.text, Style{Underline: true}, Style{}, Style{Reverse: true})))
		}
		return strings.Join(lines, "\n")
	case mdRule:
		return strings.Repeat(glyphsFor(BorderSingle).horizontal, 8)
	case mdTable:
		var lines []string
		lines = append(lines, spanString(w, emphasize(parseInline(strings.Join(b.header, "  "), Style{Underline: true}, Style{}, Style{Reverse: true}), Style{Bold: true})))
		for _, row := range b.rows {
			lines = append(lines, spanString(w, parseInline(strings.Join(row, "  "), Style{Underline: true}, Style{}, Style{Reverse: true})))
		}
		return strings.Join(lines, "\n")
	default:
		return spanString(w, parseInline(b.text, Style{Underline: true}, Style{}, Style{Reverse: true}))
	}
}

func spanString(w io.Writer, spans []Span) string {
	var b strings.Builder
	for _, span := range spans {
		text := span.Style.RenderTo(w, span.Text)
		if span.link != "" {
			text = LinkTo(w, span.link, text)
		}
		b.WriteString(text)
	}
	return b.String()
}
