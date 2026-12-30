package onyx

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	stddraw "image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"sync"
)

// Image draws a picture in its rectangle. PNG is the encoded image (PNG, JPEG
// or GIF). When PNG is empty, RGBA and PixelWidth/PixelHeight are encoded as a
// PNG.
//
// Terminals that support the Kitty graphics protocol show the picture over
// the cells. Every terminal also gets a truecolor half-block rendering in the
// cell grid (▀ with foreground/background per pixel pair), so images remain
// visible on terminals without Kitty graphics support. Label (or "image") is
// drawn as a caption on top.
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
		f.Buffer().DrawImage(area, png)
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

// DrawImage draws an encoded image (PNG, JPEG or GIF) in r. It queues the
// Kitty graphics placement for terminals that support it and always paints a
// fallback into cells using half blocks. Callers can therefore rely on the
// picture being visible on every truecolor terminal.
func (b *Buffer) DrawImage(r Rect, png []byte) {
	if len(png) == 0 || r.Width <= 0 || r.Height <= 0 {
		return
	}
	// Always paint the truecolor half-block cells as a low-quality image. On
	// Kitty-graphics terminals the placement above (z=1) covers them with the
	// sharp picture; elsewhere this fallback is the picture itself.
	img := decodeImage(png)
	if img == nil {
		return
	}
	vis := r.Intersection(b.clip)
	if vis.Width <= 0 || vis.Height <= 0 {
		return
	}
	placement := png
	if vis != r {
		placement = cropPNGForRect(img, r, vis)
	}
	if len(placement) > 0 {
		b.placeImage(vis, placement)
	}
	b.drawImageCells(r, img)
}

// cropPNGForRect extracts the visible portion of img corresponding to vis
// inside the full cell rectangle r, so clipped scroll regions never place a
// Kitty image outside their viewport.
func cropPNGForRect(img image.Image, full, vis Rect) []byte {
	bounds := img.Bounds()
	iw, ih := bounds.Dx(), bounds.Dy()
	if iw <= 0 || ih <= 0 || full.Width <= 0 || full.Height <= 0 {
		return nil
	}
	x0 := (vis.X - full.X) * iw / full.Width
	x1 := (vis.X - full.X + vis.Width) * iw / full.Width
	y0 := (vis.Y - full.Y) * ih / full.Height
	y1 := (vis.Y - full.Y + vis.Height) * ih / full.Height
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}
	x0 = min(max(x0, 0), iw-1)
	y0 = min(max(y0, 0), ih-1)
	x1 = min(max(x1, x0+1), iw)
	y1 = min(max(y1, y0+1), ih)
	sw, sh := x1-x0, y1-y0
	// Cap very large crops to keep PNG encoding bounded.
	dw, dh := sw, sh
	const maxDim = 2048
	if max(sw, sh) > maxDim {
		if sw >= sh {
			dw = maxDim
			dh = max(sh*dw/sw, 1)
		} else {
			dh = maxDim
			dw = max(sw*dh/sh, 1)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	if dw == sw && dh == sh {
		stddraw.Draw(dst, dst.Bounds(), img, image.Pt(bounds.Min.X+x0, bounds.Min.Y+y0), stddraw.Src)
	} else {
		// Nearest-neighbor scale keeps this helper dependency-free.
		for y := range dh {
			sy := y0 + y*sh/dh
			for x := range dw {
				sx := x0 + x*sw/dw
				dst.Set(x, y, img.At(bounds.Min.X+sx, bounds.Min.Y+sy))
			}
		}
	}
	return encodePNG(dw, dh, dst.Pix)
}

const decodedImageCacheLimit = 32

type decodedImageEntry struct {
	key [32]byte
	img image.Image
}

var decodedImageCache struct {
	mu      sync.Mutex
	entries []decodedImageEntry
}

func decodeImage(data []byte) image.Image {
	key := sha256.Sum256(data)
	decodedImageCache.mu.Lock()
	for _, e := range decodedImageCache.entries {
		if e.key == key {
			img := e.img
			decodedImageCache.mu.Unlock()
			return img
		}
	}
	decodedImageCache.mu.Unlock()

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || img == nil {
		return nil
	}

	decodedImageCache.mu.Lock()
	if len(decodedImageCache.entries) >= decodedImageCacheLimit {
		copy(decodedImageCache.entries, decodedImageCache.entries[1:])
		decodedImageCache.entries = decodedImageCache.entries[:decodedImageCacheLimit-1]
	}
	decodedImageCache.entries = append(decodedImageCache.entries, decodedImageEntry{key: key, img: img})
	decodedImageCache.mu.Unlock()
	return img
}

// drawImageCells renders img into the cell grid using upper-half-block glyphs.
// Each cell covers two vertically stacked source samples, so a 2x1 cell avatar
// is a 2x2 pixel grid and a 10x5 avatar is a 10x10 pixel grid.
func (b *Buffer) drawImageCells(r Rect, img image.Image) {
	bounds := img.Bounds()
	iw, ih := bounds.Dx(), bounds.Dy()
	if iw <= 0 || ih <= 0 || r.Width <= 0 || r.Height <= 0 {
		return
	}
	bg := b.imageBackground()
	cols, rows := r.Width, r.Height
	pixelsH := rows * 2
	for cy := range rows {
		for cx := range cols {
			top := sampleImage(img, bounds, cx, cols, cy*2, pixelsH, bg)
			bottom := sampleImage(img, bounds, cx, cols, cy*2+1, pixelsH, bg)
			style := Style{FG: RGB(top.R, top.G, top.B), BG: RGB(bottom.R, bottom.G, bottom.B)}
			b.Put(r.X+cx, r.Y+cy, Cell{Sym: "▀", Style: style})
		}
	}
}

// imageBackground returns the color transparent image samples blend into.
func (b *Buffer) imageBackground() color.NRGBA {
	dark := b.scheme == ColorSchemeDark
	c := b.currentBackground()
	if c == ColorReset {
		c = semanticBackground
	}
	if r, g, bl, ok := c.resolve(dark).channels(); ok {
		return color.NRGBA{R: r, G: g, B: bl, A: 255}
	}
	r, g, bl, _ := semanticBackground.resolve(dark).channels()
	return color.NRGBA{R: r, G: g, B: bl, A: 255}
}

// sampleImage averages the source region mapped to one output pixel.
func sampleImage(img image.Image, bounds image.Rectangle, ox, ow, oy, oh int, bg color.NRGBA) color.NRGBA {
	if ow <= 0 || oh <= 0 {
		return bg
	}
	iw, ih := float64(bounds.Dx()), float64(bounds.Dy())
	x0 := bounds.Min.X + int(float64(ox)*iw/float64(ow))
	x1 := bounds.Min.X + int(float64(ox+1)*iw/float64(ow))
	y0 := bounds.Min.Y + int(float64(oy)*ih/float64(oh))
	y1 := bounds.Min.Y + int(float64(oy+1)*ih/float64(oh))
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}
	if x1 > bounds.Max.X {
		x1 = bounds.Max.X
	}
	if y1 > bounds.Max.Y {
		y1 = bounds.Max.Y
	}
	var sr, sg, sb, sa, n float64
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			// RGBA returns alpha-premultiplied 16-bit values; shift to 8-bit.
			sr += float64(r >> 8)
			sg += float64(g >> 8)
			sb += float64(bl >> 8)
			sa += float64(a >> 8)
			n++
		}
	}
	if n == 0 {
		return bg
	}
	cov := sa / (n * 255)
	return color.NRGBA{
		R: clampByte(sr/n + float64(bg.R)*(1-cov)),
		G: clampByte(sg/n + float64(bg.G)*(1-cov)),
		B: clampByte(sb/n + float64(bg.B)*(1-cov)),
		A: 255,
	}
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}
