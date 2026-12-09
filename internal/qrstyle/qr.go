package qrstyle

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/skip2/go-qrcode"
)

type Style struct {
	Foreground string `json:"foreground"`
	Background string `json:"background"`
	Gradient   string `json:"gradient,omitempty"`
	Module     string `json:"module,omitempty"`
	Frame      string `json:"frame,omitempty"`
	Center     string `json:"center,omitempty"`
}

func ParseHexColor(raw string, fallback color.RGBA) (color.RGBA, string) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "#") {
		s = s[1:]
	}
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) == 6 {
		if v, err := strconv.ParseUint(s, 16, 32); err == nil {
			c := color.RGBA{
				R: uint8((v >> 16) & 0xFF),
				G: uint8((v >> 8) & 0xFF),
				B: uint8(v & 0xFF),
				A: 255,
			}
			return c, fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
		}
	}
	return fallback, fmt.Sprintf("#%02x%02x%02x", fallback.R, fallback.G, fallback.B)
}

func Parse(raw string) Style {
	s := Style{Foreground: "#000000", Background: "#ffffff"}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &s)
	}
	return s.normalized()
}

func (s Style) normalized() Style {
	_, s.Foreground = ParseHexColor(s.Foreground, color.RGBA{0, 0, 0, 255})
	_, s.Background = ParseHexColor(s.Background, color.RGBA{255, 255, 255, 255})
	if s.Gradient != "" {
		_, s.Gradient = ParseHexColor(s.Gradient, color.RGBA{0, 0, 0, 255})
	}
	s.Module = shape(s.Module, "rounded", "dots", "elegant", "soft")
	s.Frame = shape(s.Frame, "rounded", "round", "elegant")
	s.Center = shape(s.Center, "rounded", "round")
	return s
}

// PrintableContrast requires dark modules against a lighter field at both gradient endpoints.
func (s Style) PrintableContrast() bool {
	s = s.normalized()
	fg, _ := ParseHexColor(s.Foreground, color.RGBA{})
	bg, _ := ParseHexColor(s.Background, color.RGBA{})
	end, _ := ParseHexColor(s.Gradient, fg)
	return (luminance(bg)+.05)/(math.Max(luminance(fg), luminance(end))+.05) >= 4.5
}

func luminance(c color.RGBA) float64 {
	linear := func(value uint8) float64 {
		v := float64(value) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}

func shape(value string, choices ...string) string {
	for _, choice := range choices {
		if value == choice {
			return value
		}
	}
	return "square"
}

type tile struct {
	x, y, side, radius float64
	background         bool
}

func tiles(bitmap [][]bool, st Style) []tile {
	n := len(bitmap)
	const border = 4
	eyes := [][2]int{{border, border}, {n - border - 7, border}, {border, n - border - 7}}
	var out []tile
	for y, row := range bitmap {
		for x, dark := range row {
			if !dark {
				continue
			}
			eye := false
			for _, e := range eyes {
				if x >= e[0] && x < e[0]+7 && y >= e[1] && y < e[1]+7 {
					eye = true
					break
				}
			}
			if eye {
				continue
			}
			t := tile{x: float64(x), y: float64(y), side: 1}
			switch st.Module {
			case "rounded":
				t.radius = .20
			case "dots":
				t.x += .04
				t.y += .04
				t.side = .92
				t.radius = .46
			case "elegant":
				t.x += .03
				t.y += .03
				t.side = .94
				t.radius = .12
			case "soft":
				t.radius = .43
			}
			out = append(out, t)
		}
	}
	for _, e := range eyes {
		x, y := float64(e[0]), float64(e[1])
		var frame, inner, center float64
		switch st.Frame {
		case "rounded":
			frame, inner = 1.35, .8
		case "round":
			frame, inner = 3.5, 2.5
		case "elegant":
			frame, inner = 2.2, 1.45
		}
		switch st.Center {
		case "rounded":
			center = .65
		case "round":
			center = 1.5
		}
		out = append(out, tile{x, y, 7, frame, false}, tile{x + 1, y + 1, 5, inner, true}, tile{x + 2, y + 2, 3, center, false})
	}
	return out
}

func DecodeLogo(r io.ReadSeeker) (image.Image, error) {
	config, _, err := image.DecodeConfig(r)
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 12_000_000 {
		return nil, fmt.Errorf("QR-Logo überschreitet die Bildgrößengrenze")
	}
	if _, err = r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(r)
	return img, err
}

// LogoThumbnail crops the source to a square and bounds the embedded logo size.
func LogoThumbnail(img image.Image) image.Image {
	bounds := img.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	size := min(side, 192)
	result := image.NewNRGBA(image.Rect(0, 0, size, size))
	x0 := bounds.Min.X + (bounds.Dx()-side)/2
	y0 := bounds.Min.Y + (bounds.Dy()-side)/2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			result.Set(x, y, img.At(x0+x*side/size, y0+y*side/size))
		}
	}
	return result
}

func loadLogo(path string) (image.Image, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := DecodeLogo(f)
	if err != nil {
		return nil, err
	}
	return LogoThumbnail(img), nil
}

func code(content string, logo image.Image, st Style) (*qrcode.QRCode, error) {
	level := qrcode.Medium
	if logo != nil || st.Module != "square" || st.Frame != "square" || st.Center != "square" {
		level = qrcode.High
	}
	return qrcode.New(content, level)
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{uint8(float64(a.R)*(1-t) + float64(b.R)*t), uint8(float64(a.G)*(1-t) + float64(b.G)*t), uint8(float64(a.B)*(1-t) + float64(b.B)*t), 255}
}

func PNG(content string, size int) ([]byte, error) {
	return PNGStyled(content, size, Parse(""), "")
}

func PNGStyled(content string, size int, st Style, logoPath string) ([]byte, error) {
	if size < 128 {
		size = 256
	}
	st = st.normalized()
	fg, _ := ParseHexColor(st.Foreground, color.RGBA{})
	bg, _ := ParseHexColor(st.Background, color.RGBA{})
	end, _ := ParseHexColor(st.Gradient, fg)
	logo, err := loadLogo(logoPath)
	if err != nil {
		return nil, err
	}
	q, err := code(content, logo, st)
	if err != nil {
		return nil, err
	}
	bitmap := q.Bitmap()
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dst.SetRGBA(x, y, bg)
		}
	}
	scale := float64(size) / float64(len(bitmap))
	for _, t := range tiles(bitmap, st) {
		for y := int(t.y * scale); y < int(math.Ceil((t.y+t.side)*scale)); y++ {
			for x := int(t.x * scale); x < int(math.Ceil((t.x+t.side)*scale)); x++ {
				dx, dy := (float64(x)+.5)/scale-t.x, (float64(y)+.5)/scale-t.y
				if dx < 0 || dy < 0 || dx >= t.side || dy >= t.side {
					continue
				}
				rx := math.Max(0, math.Max(t.radius-dx, dx-(t.side-t.radius)))
				ry := math.Max(0, math.Max(t.radius-dy, dy-(t.side-t.radius)))
				if rx*rx+ry*ry > t.radius*t.radius {
					continue
				}
				c := mix(fg, end, (float64(x+y)+1)/float64(2*size))
				if t.background {
					c = bg
				}
				dst.SetRGBA(x, y, c)
			}
		}
	}
	if logo != nil {
		drawCenterLogo(dst, logo, bg, fg)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawCenterLogo(dst *image.RGBA, logo image.Image, bg, fg color.RGBA) {
	db := dst.Bounds()
	w, h := db.Dx(), db.Dy()
	plateSide := (w * 24) / 100
	if plateSide < 24 {
		plateSide = 24
	}
	pad := plateSide / 8
	if pad < 3 {
		pad = 3
	}
	logoSide := plateSide - 2*pad
	px0 := db.Min.X + (w-plateSide)/2
	py0 := db.Min.Y + (h-plateSide)/2

	// Draw crisp background plate with subtle 1px border in foreground tint.
	for y := py0; y < py0+plateSide; y++ {
		for x := px0; x < px0+plateSide; x++ {
			if x == px0 || y == py0 || x == px0+plateSide-1 || y == py0+plateSide-1 {
				dst.SetRGBA(x, y, fg)
			} else {
				dst.SetRGBA(x, y, bg)
			}
		}
	}

	lb := logo.Bounds()
	lw, lh := lb.Dx(), lb.Dy()
	if lw <= 0 || lh <= 0 || logoSide <= 0 {
		return
	}
	// Center-crop square from logo and composite over bg.
	srcSide := lw
	if lh < srcSide {
		srcSide = lh
	}
	ox := lb.Min.X + (lw-srcSide)/2
	oy := lb.Min.Y + (lh-srcSide)/2
	lx0 := px0 + pad
	ly0 := py0 + pad
	for dy := 0; dy < logoSide; dy++ {
		sy := oy + (dy*srcSide)/logoSide
		for dx := 0; dx < logoSide; dx++ {
			sx := ox + (dx*srcSide)/logoSide
			src := color.NRGBAModel.Convert(logo.At(sx, sy)).(color.NRGBA)
			a := uint16(src.A)
			inv := 255 - a
			r := uint8((uint16(src.R)*a + uint16(bg.R)*inv) / 255)
			g := uint8((uint16(src.G)*a + uint16(bg.G)*inv) / 255)
			bl := uint8((uint16(src.B)*a + uint16(bg.B)*inv) / 255)
			dst.SetRGBA(lx0+dx, ly0+dy, color.RGBA{R: r, G: g, B: bl, A: 255})
		}
	}
}

func WritePNG(path, content string, size int) error {
	return WritePNGStyled(path, content, size, Parse(""), "")
}

func WritePNGStyled(path, content string, size int, st Style, logoPath string) error {
	b, err := PNGStyled(content, size, st, logoPath)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func WriteSVG(path, content string) error {
	return WriteSVGStyled(path, content, Parse(""), "")
}

func WriteSVGStyled(path, content string, st Style, logoPath string) error {
	st = st.normalized()
	fgHex, bgHex := st.Foreground, st.Background
	logo, err := loadLogo(logoPath)
	if err != nil {
		return err
	}
	q, err := code(content, logo, st)
	if err != nil {
		return err
	}
	var logoDataURI string
	if logo != nil {
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, logo); err != nil {
			return err
		}
		logoDataURI = "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	}
	bmp := q.Bitmap()
	n := len(bmp)
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d"><rect width="100%%" height="100%%" fill="%s"/>`, n, n, bgHex)
	fill := fgHex
	if st.Gradient != "" {
		fmt.Fprintf(&buf, `<defs><linearGradient id="qr-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="%d" y2="%d"><stop stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`, n, n, fgHex, st.Gradient)
		fill = "url(#qr-gradient)"
	}
	for _, t := range tiles(bmp, st) {
		paint := fill
		if t.background {
			paint = bgHex
		}
		fmt.Fprintf(&buf, `<rect x="%g" y="%g" width="%g" height="%g" rx="%g" fill="%s"/>`, t.x, t.y, t.side, t.side, t.radius, paint)
	}
	if logoDataURI != "" {
		plate := float64(n) * 0.24
		pos := (float64(n) - plate) / 2
		pad := plate * 0.14
		logoSize := plate - 2*pad
		buf.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.2f" fill="%s" stroke="%s" stroke-width="0.35"/>`,
			pos, pos, plate, plate, plate*0.12, bgHex, fgHex))
		buf.WriteString(fmt.Sprintf(`<image href="%s" x="%.2f" y="%.2f" width="%.2f" height="%.2f" preserveAspectRatio="xMidYMid slice"/>`,
			logoDataURI, pos+pad, pos+pad, logoSize, logoSize))
	}
	buf.WriteString(`</svg>`)
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func DecodePNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	return img, err
}
