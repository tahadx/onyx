package onyx

import "strings"

// Dialog renders a modal box centered in its area: a bordered frame with a
// Title on the top edge and a Body of rows inside. It is sized to its content
// and clamped to the area.
type Dialog struct {
	Title string
	Body  string
	// BorderStyle and TitleAlign are passed to the dialog's border.
	BorderStyle BorderStyle
	TitleAlign  Alignment
	// Style overrides the border and body; zero uses the frame theme.
	Style Style
}

// Draw draws the dialog centered in area. An empty dialog draws nothing.
func (d Dialog) Draw(f *Frame, area Rect) {
	if (d.Title == "" && d.Body == "") || area.Width <= 0 || area.Height <= 0 {
		return
	}
	body := strings.Split(d.Body, "\n")
	bodyW := 0
	for _, line := range body {
		bodyW = max(bodyW, TextWidth(line))
	}
	contentW := max(bodyW, TextWidth(d.Title))
	boxW := min(area.Width, contentW+4)
	boxH := min(area.Height, len(body)+2)
	if boxW < 4 || boxH < 3 {
		return
	}
	box := area.Centered(boxW, boxH)
	th := f.Theme()
	buf := f.Buffer()
	buf.FillRect(box, Cell{Sym: " ", Style: Style{BG: th.Background}})
	block := Block{
		Title:       d.Title,
		Border:      BorderAll,
		BorderStyle: d.BorderStyle,
		TitleAlign:  d.TitleAlign,
		Style:       d.Style,
	}
	block.Draw(f, box)
	inner := block.inner(box)
	bodyStyle := mergeStyle(th.Text, d.Style)
	buf.PushClip(inner)
	for i, line := range body {
		if i >= inner.Height {
			break
		}
		buf.PutString(inner.X, inner.Y+i, line, bodyStyle)
	}
	buf.PopClip()
}
