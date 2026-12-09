package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strings"

	"github.com/phpdave11/gofpdf"
)

// toCP1252 maps UTF-8 strings to Windows-1252 bytes for gofpdf built-in fonts
// without requiring external font map files on disk.
func toCP1252(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '€':
			b.WriteByte(0x80)
		case '‚':
			b.WriteByte(0x82)
		case '„':
			b.WriteByte(0x84)
		case '…':
			b.WriteByte(0x85)
		case '†':
			b.WriteByte(0x86)
		case '‡':
			b.WriteByte(0x87)
		case '‰':
			b.WriteByte(0x89)
		case '‹':
			b.WriteByte(0x8B)
		case '‘':
			b.WriteByte(0x91)
		case '’':
			b.WriteByte(0x92)
		case '“':
			b.WriteByte(0x93)
		case '”':
			b.WriteByte(0x94)
		case '•':
			b.WriteByte(0x95)
		case '–':
			b.WriteByte(0x96)
		case '—':
			b.WriteByte(0x97)
		case '™':
			b.WriteByte(0x99)
		case '›':
			b.WriteByte(0x9B)
		case '→':
			b.WriteString("->")
		case '←':
			b.WriteString("<-")
		case '↔':
			b.WriteString("<->")
		case '✓', '✔':
			b.WriteByte('+')
		case '✕', '✖':
			b.WriteByte('x')
		case '−':
			b.WriteByte('-')
		case '\u00A0':
			b.WriteByte(' ')
		default:
			if r <= 0xFF {
				b.WriteByte(byte(r))
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

func pdfText(s string) string {
	return toCP1252(s)
}

func preparePhoto(pdf *gofpdf.Fpdf, path string, grayscale bool) (string, bool) {
	if path == "" {
		return "", false
	}
	key := fmt.Sprintf("mw_photo:%s:%v", path, grayscale)
	if pdf.GetImageInfo(key) != nil {
		return key, true
	}
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return "", false
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return "", false
	}

	side := w
	if h < side {
		side = h
	}
	ox := b.Min.X + (w-side)/2
	oy := b.Min.Y + (h-side)/2

	outSide := side
	if outSide > 512 {
		outSide = 512
	}

	dst := image.NewRGBA(image.Rect(0, 0, outSide, outSide))
	for dy := 0; dy < outSide; dy++ {
		sy := oy + (dy*side)/outSide
		for dx := 0; dx < outSide; dx++ {
			sx := ox + (dx*side)/outSide
			r32, g32, b32, a32 := src.At(sx, sy).RGBA()
			r := uint8(r32 >> 8)
			g := uint8(g32 >> 8)
			bl := uint8(b32 >> 8)
			a := uint8(a32 >> 8)
			if a < 255 {
				// Composite transparent PNG/GIF pixels over white.
				alpha := uint16(a)
				inv := uint16(255 - a)
				r = uint8((uint16(r)*alpha + 255*inv) / 255)
				g = uint8((uint16(g)*alpha + 255*inv) / 255)
				bl = uint8((uint16(bl)*alpha + 255*inv) / 255)
			}
			if grayscale {
				lum := uint8((299*uint32(r) + 587*uint32(g) + 114*uint32(bl)) / 1000)
				r, g, bl = lum, lum, lum
			}
			dst.SetRGBA(dx, dy, color.RGBA{R: r, G: g, B: bl, A: 255})
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 92}); err != nil {
		return "", false
	}
	pdf.RegisterImageOptionsReader(key, gofpdf.ImageOptions{ImageType: "JPEG"}, bytes.NewReader(buf.Bytes()))
	return key, true
}

func placePhoto(pdf *gofpdf.Fpdf, path string, px, py, pw, ph float64, grayscale bool) {
	key, ok := preparePhoto(pdf, path, grayscale)
	if !ok {
		return
	}
	pdf.ImageOptions(key, px, py, pw, ph, false, gofpdf.ImageOptions{ImageType: "JPEG"}, 0, "")
}

func placeRoundPhoto(pdf *gofpdf.Fpdf, path string, cx, cy, r float64, grayscale bool, ringColor *rgb, ringW float64, gapColor *rgb, gapW float64, hairlineColor *rgb) {
	key, ok := preparePhoto(pdf, path, grayscale)
	if !ok {
		return
	}
	if ringColor != nil && ringW > 0 {
		setRGBFill(pdf, *ringColor)
		pdf.Circle(cx, cy, r+gapW+ringW, "F")
	}
	if gapColor != nil && gapW > 0 {
		setRGBFill(pdf, *gapColor)
		pdf.Circle(cx, cy, r+gapW, "F")
	}
	pdf.ClipCircle(cx, cy, r, false)
	pdf.ImageOptions(key, cx-r, cy-r, 2*r, 2*r, false, gofpdf.ImageOptions{ImageType: "JPEG"}, 0, "")
	pdf.ClipEnd()
	if hairlineColor != nil {
		setRGBDraw(pdf, *hairlineColor)
		pdf.SetLineWidth(0.35)
		pdf.Circle(cx, cy, r, "D")
	}
}

// Keep the full code image, including the four-module quiet zone.
func prepareQR(pdf *gofpdf.Fpdf, path string) (string, rgb, bool) {
	bg := rgb{255, 255, 255}
	if path == "" {
		return "", bg, false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", bg, false
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return "", bg, false
	}
	origin := img.Bounds().Min
	r, g, b, _ := img.At(origin.X, origin.Y).RGBA()
	bg = rgb{int(r >> 8), int(g >> 8), int(b >> 8)}
	key := "mw_qr:" + path
	if pdf.GetImageInfo(key) == nil {
		if _, err = f.Seek(0, 0); err != nil {
			return "", bg, false
		}
		pdf.RegisterImageOptionsReader(key, gofpdf.ImageOptions{ImageType: "PNG"}, f)
	}
	return key, bg, true
}

func placeSquareQR(pdf *gofpdf.Fpdf, path string, qx, qy, size float64, darkBg bool) {
	key, bgCol, ok := prepareQR(pdf, path)
	if !ok {
		return
	}
	setRGBFill(pdf, bgCol)
	if darkBg {
		pdf.RoundedRect(qx, qy, size, size, 1.4, "1234", "F")
	} else {
		pdf.Rect(qx, qy, size, size, "F")
	}
	inset := size * 0.015
	pdf.ImageOptions(key, qx+inset, qy+inset, size-2*inset, size-2*inset, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
}

func placeRoundQR(pdf *gofpdf.Fpdf, path string, cx, cy, rOuter float64, ringColor, innerRingColor rgb) {
	key, bgCol, ok := prepareQR(pdf, path)
	if !ok {
		return
	}
	setRGBFill(pdf, ringColor)
	pdf.Circle(cx, cy, rOuter, "F")
	if innerRingColor != ringColor {
		setRGBFill(pdf, innerRingColor)
		pdf.Circle(cx, cy, rOuter-1.0, "F")
	}
	rWhite := rOuter - 1.9
	if rWhite < 4 {
		rWhite = rOuter * 0.85
	}
	setRGBFill(pdf, bgCol)
	pdf.Circle(cx, cy, rWhite, "F")

	// Square inscribed inside circle of radius rWhite has max side rWhite * sqrt(2) ≈ 1.414 * rWhite.
	// Using 1.22 * rWhite keeps all 4 corners + quiet zone cleanly inside the white circle.
	qrSide := rWhite * 1.22
	pdf.ClipCircle(cx, cy, rWhite, false)
	pdf.ImageOptions(key, cx-qrSide/2, cy-qrSide/2, qrSide, qrSide, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	pdf.ClipEnd()
}
