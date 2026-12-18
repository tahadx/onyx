package onyx

import "strings"

// Dialog renders a centered modal box with a bordered title and either plain
// Body text or a Child widget tree. Width and Height fix the outer box size;
// zero sizes to the content (growing children default to a capped 48×12).
// Padding defaults to one cell on every side; PaddingX and PaddingY override
// it per axis. Style overrides the border/body style; Style.BG or the theme's
// Surface fills the dialog surface.
type Dialog struct {
	Title string
	Body  string
	// Child, when non-nil, is drawn inside the dialog instead of Body.
	Child Widget
	// Width and Height fix the outer box dimensions in cells. Zero sizes to
	// the content.
	Width  int
	Height int
	// Padding adds inner space; zero uses a one-cell default on each axis.
	Padding  int
	PaddingX int
	PaddingY int
	// BorderStyle and TitleAlign are passed to the dialog's border.
	BorderStyle BorderStyle
	TitleAlign  Alignment
	// Style overrides the border and body; zero uses the frame theme.
	Style Style
}

func (d Dialog) padding() (x, y int) {
	if d.Padding == 0 && d.PaddingX == 0 && d.PaddingY == 0 {
		return 1, 1
	}
	x, y = d.Padding, d.Padding
	if d.PaddingX > 0 {
		x = d.PaddingX
	}
	if d.PaddingY > 0 {
		y = d.PaddingY
	}
	return x, y
}

// Draw draws the dialog centered in area. An empty dialog draws nothing.
func (d Dialog) Draw(f *Frame, area Rect) {
	if (d.Title == "" && d.Body == "" && d.Child == nil) || area.Width <= 0 || area.Height <= 0 {
		return
	}
	th := f.Theme()
	padX, padY := d.padding()
	insetsX, insetsY := 2+2*padX, 2+2*padY
	maxContentW := max(area.Width-insetsX, 0)
	maxContentH := max(area.Height-insetsY, 0)

	var content Widget
	contentW, contentH := 0, 0
	if d.Child != nil {
		cm := measureWidget(d.Child, maxContentW, maxContentH)
		content = d.Child
		contentW, contentH = cm.W, cm.H
		if cm.growW && d.Width == 0 {
			contentW = min(maxContentW, 48)
		}
		if cm.growH && d.Height == 0 {
			contentH = min(maxContentH, 12)
		}
	} else {
		lines := strings.Split(d.Body, "\n")
		contentH = len(lines)
		for _, line := range lines {
			contentW = max(contentW, TextWidth(line))
		}
		content = Text{Text: d.Body, Style: mergeStyle(th.Text, d.Style)}
	}
	contentW = max(contentW, TextWidth(d.Title))
	if d.Width > 0 {
		contentW = max(d.Width-insetsX, 0)
	}
	if d.Height > 0 {
		contentH = max(d.Height-insetsY, 0)
	}
	boxW := min(contentW+insetsX, area.Width)
	boxH := min(contentH+insetsY, area.Height)
	if boxW < 4 || boxH < 3 {
		return
	}
	style := d.Style
	if style.BG == ColorReset && th.Surface != ColorReset {
		style.BG = th.Surface
	}
	box := area.Centered(boxW, boxH)
	Block{
		Title:       d.Title,
		Border:      BorderAll,
		BorderStyle: d.BorderStyle,
		TitleAlign:  d.TitleAlign,
		Style:       style,
		PaddingX:    padX,
		PaddingY:    padY,
		Child:       content,
	}.Draw(f, box)
}
