package onyx

// Image draws a picture in its rectangle. PNG is the encoded image. When PNG
// is empty, RGBA and PixelWidth/PixelHeight are encoded as a PNG.
//
// Terminals that support the Kitty graphics protocol show the picture over
// the cells. Every terminal also draws Label (or "image") so the rectangle
// stays readable where the protocol is ignored.
type Image struct {
	PNG         []byte
	RGBA        []byte
	PixelWidth  int
	PixelHeight int
	Label       string
	Style       Style
}

func (im Image) measure(maxW, maxH int) metrics {
	w := TextWidth(im.caption())
	return metrics{growW: true, growH: true, W: min(max(w, 8), maxW), H: min(3, maxH)}
}

// Draw places the image and paints the caption into area.
func (im Image) Draw(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	png := im.PNG
	if len(png) == 0 {
		png = encodePNG(im.PixelWidth, im.PixelHeight, im.RGBA)
	}
	if len(png) > 0 {
		f.Buffer().placeImage(area, png)
	}
	st := mergeStyle(f.Theme().Muted, im.Style)
	caption := im.caption()
	x := area.X + max((area.Width-TextWidth(caption))/2, 0)
	y := area.Y + max(area.Height/2, 0)
	f.Buffer().PutString(x, y, caption, st)
}

func (im Image) caption() string {
	if im.Label != "" {
		return im.Label
	}
	return "image"
}
