package qrstyle

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStyledPNGAndSVGWithLogo(t *testing.T) {
	dir := t.TempDir()
	logoPath := filepath.Join(dir, "logo.png")
	logo := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			logo.Set(x, y, color.RGBA{R: 20, G: 120, B: 220, A: 255})
		}
	}
	f, err := os.Create(logoPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, logo); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	st := Style{Foreground: "#1e3a5f", Background: "#f8fafc"}
	pngPath := filepath.Join(dir, "qr.png")
	if err := WritePNGStyled(pngPath, "https://example.com/q/abc", 256, st, logoPath); err != nil {
		t.Fatalf("WritePNGStyled: %v", err)
	}
	decoded, err := DecodePNG(pngPath)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}
	// Corner pixel should match background (#f8fafc -> 248,250,252).
	r32, g32, b32, _ := decoded.At(0, 0).RGBA()
	if uint8(r32>>8) != 248 || uint8(g32>>8) != 250 || uint8(b32>>8) != 252 {
		t.Fatalf("unexpected QR corner bg: %d,%d,%d", r32>>8, g32>>8, b32>>8)
	}

	svgPath := filepath.Join(dir, "qr.svg")
	if err := WriteSVGStyled(svgPath, "https://example.com/q/abc", st, logoPath); err != nil {
		t.Fatalf("WriteSVGStyled: %v", err)
	}
	raw, _ := os.ReadFile(svgPath)
	svg := string(raw)
	if !strings.Contains(svg, "#1e3a5f") || !strings.Contains(svg, "#f8fafc") || !strings.Contains(svg, "data:image/png;base64,") {
		t.Fatalf("unexpected styled SVG:\n%s", svg)
	}
}

func TestQRModuleCentersAndQuietZone(t *testing.T) {
	const payload = "https://example.test/q/AbcdEFGhijklmnop012345"
	const pixels = 512
	for _, shape := range []string{"square", "rounded", "dots", "elegant", "soft"} {
		t.Run(shape, func(t *testing.T) {
			style := Style{Foreground: "#17202b", Background: "#fafafa", Gradient: "#405986", Module: shape, Frame: "round", Center: "rounded"}
			data, err := PNGStyled(payload, pixels, style, "")
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			qr, err := code(payload, nil, style.normalized())
			if err != nil {
				t.Fatal(err)
			}
			bitmap := qr.Bitmap()
			n := len(bitmap)
			for y, row := range bitmap {
				for x, want := range row {
					// Rounded finders deliberately change only their outline.
					topLeft := x >= 4 && x < 11 && y >= 4 && y < 11
					topRight := x >= n-11 && x < n-4 && y >= 4 && y < 11
					bottomLeft := x >= 4 && x < 11 && y >= n-11 && y < n-4
					if topLeft || topRight || bottomLeft {
						continue
					}
					color := color.NRGBAModel.Convert(img.At((2*x+1)*pixels/(2*n), (2*y+1)*pixels/(2*n))).(color.NRGBA)
					if got := color.R < 128; got != want {
						t.Fatalf("module at %d,%d = %t, want %t", x, y, got, want)
					}
				}
			}
		})
	}
}
