package site

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func pngOf(t *testing.T, w, h int, at func(x, y int) color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, at(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func photo(x, y int) color.NRGBA { return color.NRGBA{uint8(x), uint8(y), uint8(x + y), 255} }

func logo(ink color.NRGBA) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		if x > 50 && x < 150 && y > 50 && y < 150 {
			return ink
		}
		return color.NRGBA{}
	}
}

func TestPublicAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"198.185.159.144": true, "2606:4700::1": true,
		"127.0.0.1": false, "10.0.0.5": false, "172.17.0.1": false, "192.168.1.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "0.0.0.0": false, "224.0.0.1": false, "255.255.255.255": false,
		"::1": false, "fe80::1": false, "fd00::1": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
		"64:ff9b::7f00:1": false, "2002:7f00:1::": false,
	} {
		if got := publicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("publicAddr(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestClientRefusesPrivateAddresses(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	for _, u := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		if _, err := newClient(false).Lookup(context.Background(), u); !errors.Is(err, ErrBadURL) {
			t.Errorf("Lookup(%s) = %v, want ErrBadURL", u, err)
		}
		if _, err := newClient(false).Image(context.Background(), u); !errors.Is(err, ErrBadURL) {
			t.Errorf("Image(%s) = %v, want ErrBadURL", u, err)
		}
	}
	if hit {
		t.Fatal("the private server was reached")
	}
}

func TestNormalize(t *testing.T) {
	if got, err := Normalize(" classclown.ca "); err != nil || got != "https://classclown.ca" {
		t.Errorf("Normalize = %q, %v", got, err)
	}
	for _, bad := range []string{"", "javascript://x/%0aalert(1)", "ftp://a.com", "https://user:pw@a.com", "https://"} {
		if got, err := Normalize(bad); err == nil {
			t.Errorf("Normalize(%q) = %q, want an error", bad, got)
		}
	}
}

func TestLookup(t *testing.T) {
	files := map[string][]byte{
		"/room.png": pngOf(t, 400, 300, photo),
		"/logo.png": pngOf(t, 200, 200, logo(color.NRGBA{255, 235, 180, 255})),
		"/tiny.png": pngOf(t, 16, 16, photo),
		"/dish.png": pngOf(t, 300, 300, func(x, y int) color.NRGBA { return photo(y, x+40) }),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(`<title>Home | Class Clown</title><meta property="og:site_name" content="Class &amp; Clown">
				<meta property="og:image" content="/room.png"><img src="/tiny.png"><img src="data:image/gif;base64,AA" data-src="/logo.png">
				<img src="/room.png"><img src="/gone.png"><img src="/logo.svg"><a href="/about">About</a><a href="/cart">Cart</a>`))
		case "/about":
			_, _ = w.Write([]byte(`<img src="/dish.png">`))
		default:
			if b, ok := files[r.URL.Path]; ok {
				_, _ = w.Write(b)
				return
			}
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	got, err := newClient(true).Lookup(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Class & Clown" {
		t.Errorf("name = %q", got.Name)
	}
	var urls []string
	for _, c := range got.Covers {
		urls = append(urls, strings.TrimPrefix(c.URL, srv.URL))
		if !strings.HasPrefix(c.Preview, "data:image/") {
			t.Errorf("%s preview = %.30q", c.URL, c.Preview)
		}
	}
	if want := "/room.png /logo.png /dish.png"; strings.Join(urls, " ") != want {
		t.Fatalf("covers = %v, want %s", urls, want)
	}
	if got.Covers[0].Fit != FitCover || got.Covers[1].Fit != FitContain || got.Covers[1].Background == "" {
		t.Errorf("fits: %+v", []Fit{got.Covers[0].Fit, got.Covers[1].Fit})
	}
}

func TestPageNameFallsBackToTheTitle(t *testing.T) {
	base, _ := url.Parse("https://a.com/")
	if got := parsePage([]byte("<title>Pizzaface | Best pizza</title>"), base).name(); got != "Pizzaface" {
		t.Errorf("name = %q", got)
	}
}

func TestLogoBackgroundStandsOut(t *testing.T) {
	for name, ink := range map[string]color.NRGBA{"cream": {255, 235, 180, 255}, "navy": {20, 20, 60, 255}} {
		img, err := process(pngOf(t, 200, 200, logo(ink)), CoverSize)
		if err != nil {
			t.Fatal(err)
		}
		var bg color.NRGBA
		if _, err := hexScan(img.Background, &bg); err != nil || contrast(ink, bg) < 4.5 {
			t.Errorf("%s logo on %s: contrast %.1f (%v)", name, img.Background, contrast(ink, bg), err)
		}
	}
	white := func(x, y int) color.NRGBA {
		if x > 40 && x < 160 && y > 40 && y < 160 {
			return photo(x, y)
		}
		return color.NRGBA{255, 255, 255, 255}
	}
	if img, err := process(pngOf(t, 200, 200, white), CoverSize); err != nil || img.Fit != FitContain || img.Background != "#ffffff" {
		t.Errorf("a drawing on white: %+v, %v", img, err)
	}
}

func hexScan(s string, c *color.NRGBA) (int, error) {
	b := []byte(s)
	if len(b) != 7 {
		return 0, errors.New("not #rrggbb")
	}
	digit := func(i int) uint8 { return uint8(strings.IndexByte("0123456789abcdef", b[i])) }
	c.R, c.G, c.B, c.A = digit(1)<<4|digit(2), digit(3)<<4|digit(4), digit(5)<<4|digit(6), 255
	return 3, nil
}

func TestProcessScalesAndRejects(t *testing.T) {
	img, err := process(pngOf(t, 1600, 400, photo), CoverSize)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil || format != "jpeg" || cfg.Width != 800 || cfg.Height != 200 {
		t.Errorf("got %s %dx%d (%v), want jpeg 800x200", format, cfg.Width, cfg.Height, err)
	}
	if _, err := process([]byte("<html>"), CoverSize); !errors.Is(err, ErrNotImage) {
		t.Errorf("html: %v, want ErrNotImage", err)
	}
	// A header that claims 60000x60000 must be refused before anything that size is allocated.
	huge := pngOf(t, 200, 200, photo)
	binary.BigEndian.PutUint32(huge[16:], 60000)
	binary.BigEndian.PutUint32(huge[20:], 60000)
	if _, err := process(huge, CoverSize); !errors.Is(err, ErrNotImage) {
		t.Errorf("huge: %v, want ErrNotImage", err)
	}
}

func TestExifOrientationIsApplied(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for i := range src.Pix {
		src.Pix[i] = uint8(i)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, nil); err != nil {
		t.Fatal(err)
	}
	exif := []byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00")
	seg := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(exif) + 2)}, exif...)
	rotated := append(seg, buf.Bytes()[2:]...)
	if got := exifOrientation(rotated); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
	img, err := process(rotated, CoverSize)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, _, _ := image.DecodeConfig(bytes.NewReader(img.Data)); cfg.Width != 200 || cfg.Height != 300 {
		t.Errorf("size = %dx%d, want 200x300", cfg.Width, cfg.Height)
	}
	// 6 is "rotate 90 clockwise to show": the stored bottom-left becomes the top-left.
	small := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	small.SetNRGBA(0, 1, color.NRGBA{9, 9, 9, 255})
	if orient(small, 6).NRGBAAt(0, 0).R != 9 {
		t.Error("orientation 6 turned the wrong way")
	}
	for cut := range len(rotated[:60]) {
		exifOrientation(rotated[:cut]) // must not panic on a truncated file
	}
}
