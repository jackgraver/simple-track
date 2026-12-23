package site

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"math"

	"be-simpletracker/internal/upstream"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	CoverSize   = 800
	previewSize = 200
	maxPixels   = 24_000_000
	minSide     = 120
)

var ErrNotImage = errors.New("not a usable image")

// Fit is how an image fills its box: photos are cropped to it, logos and drawings are shown whole
// on Background.
type Fit string

const (
	FitCover   Fit = "cover"
	FitContain Fit = "contain"
)

// Image is a re-encoded copy: nothing from the site is stored or served as it came.
type Image struct {
	Data        []byte
	ContentType string
	Fit         Fit
	Background  string // "#rrggbb" for FitContain, else ""
}

// Image fetches rawURL and scales it to fit within CoverSize.
func (c *Client) Image(ctx context.Context, rawURL string) (*Image, error) {
	return c.image(ctx, rawURL, CoverSize)
}

func (c *Client) image(ctx context.Context, rawURL string, size int) (*Image, error) {
	body, _, err := c.web.Get(ctx, rawURL, "image/webp,image/png,image/jpeg,image/gif", maxImgBytes)
	if err != nil {
		return nil, err
	}
	select {
	case c.decoding <- struct{}{}:
		defer func() { <-c.decoding }()
	case <-ctx.Done():
		return nil, upstream.Errorf(upstream.ErrFailed, "waiting to decode: %v", ctx.Err())
	}
	return process(body, size)
}

func process(body []byte, size int) (*Image, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || cfg.Width < minSide || cfg.Height < minSide || cfg.Width > maxPixels/cfg.Height {
		return nil, ErrNotImage
	}
	src, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, ErrNotImage
	}
	img := scale(src, size)
	if format == "jpeg" {
		img = orient(img, exifOrientation(body))
	}

	out := &Image{Fit: FitCover, ContentType: "image/jpeg"}
	if bg, ok := logoBackground(img); ok {
		out.Fit, out.Background, out.ContentType = FitContain, hex(bg), "image/png"
	}
	var buf bytes.Buffer
	if out.Fit == FitContain {
		err = png.Encode(&buf, img)
	} else {
		err = jpeg.Encode(&buf, flatten(img), &jpeg.Options{Quality: 82})
	}
	if err != nil {
		return nil, err
	}
	out.Data = buf.Bytes()
	return out, nil
}

func scale(src image.Image, size int) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if longest := max(w, h); longest > size {
		w, h = max(1, w*size/longest), max(1, h*size/longest)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func flatten(img *image.NRGBA) image.Image {
	dst := image.NewRGBA(img.Bounds())
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, image.Point{}, draw.Over)
	return dst
}

// logoBackground tells logos and drawings from photos and picks what to show them on. One with
// transparency gets a pale shade of its own colour, or a deep one if it's too light to read on that;
// one with a plain border gets the border's colour.
func logoBackground(img *image.NRGBA) (color.NRGBA, bool) {
	var r, g, b, solid, clear float64
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] < 128 {
			clear++
			continue
		}
		r, g, b, solid = r+float64(img.Pix[i]), g+float64(img.Pix[i+1]), b+float64(img.Pix[i+2]), solid+1
	}
	if solid > 0 && clear/(clear+solid) > 0.05 {
		mean := color.NRGBA{uint8(r / solid), uint8(g / solid), uint8(b / solid), 255}
		pale, deep := mix(mean, 255, 0.88), mix(mean, 0, 0.84)
		if contrast(mean, pale) >= 3 {
			return pale, true
		}
		return deep, true
	}
	return plainBorder(img)
}

func plainBorder(img *image.NRGBA) (color.NRGBA, bool) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	first := img.NRGBAAt(0, 0)
	same, total := 0, 0
	check := func(x, y int) {
		total++
		c := img.NRGBAAt(x, y)
		if near(c.R, first.R) && near(c.G, first.G) && near(c.B, first.B) {
			same++
		}
	}
	for x := range w {
		check(x, 0)
		check(x, h-1)
	}
	for y := range h {
		check(0, y)
		check(w-1, y)
	}
	first.A = 255
	return first, float64(same) >= 0.97*float64(total)
}

func near(a, b uint8) bool { return max(a, b)-min(a, b) <= 10 }

func mix(c color.NRGBA, to, amount float64) color.NRGBA {
	f := func(v uint8) uint8 { return uint8(math.Round(float64(v)*(1-amount) + to*amount)) }
	return color.NRGBA{f(c.R), f(c.G), f(c.B), 255}
}

// contrast is the WCAG contrast ratio.
func contrast(a, b color.NRGBA) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(c color.NRGBA) float64 {
	f := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

func hex(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// exifOrientation reads tag 0x0112 from a JPEG's Exif segment; 1 (upright) when there is none.
// Re-encoding drops the tag, so the rotation has to be applied to the pixels.
func exifOrientation(b []byte) int {
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		size := int(binary.BigEndian.Uint16(b[i+2:]))
		if b[i+1] == 0xDA || size < 2 || i+2+size > len(b) {
			return 1
		}
		if seg := b[i+4 : i+2+size]; b[i+1] == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.LittleEndian
	if t[0] == 'M' {
		order = binary.BigEndian
	}
	at := int64(order.Uint32(t[4:]))
	if at+2 > int64(len(t)) {
		return 1
	}
	count := int64(order.Uint16(t[at:]))
	for i := range count {
		e := at + 2 + i*12
		if e+12 > int64(len(t)) {
			return 1
		}
		if order.Uint16(t[e:]) == 0x0112 {
			if v := int(order.Uint16(t[e+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

func orient(src *image.NRGBA, o int) *image.NRGBA {
	if o == 1 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	size := image.Rect(0, 0, w, h)
	if o >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	dst := image.NewNRGBA(size)
	for y := range h {
		for x := range w {
			dx, dy := x, y
			switch o {
			case 2:
				dx = w - 1 - x
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dy = h - 1 - y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.SetNRGBA(dx, dy, src.NRGBAAt(x, y))
		}
	}
	return dst
}
