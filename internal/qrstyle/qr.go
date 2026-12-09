package qrstyle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/skip2/go-qrcode"
)

type Style struct {
	Foreground string `json:"foreground"`
	Background string `json:"background"`
}

func Parse(raw string) Style {
	s := Style{Foreground: "#000000", Background: "#ffffff"}
	if raw == "" {
		return s
	}
	_ = json.Unmarshal([]byte(raw), &s)
	if s.Foreground == "" {
		s.Foreground = "#000000"
	}
	if s.Background == "" {
		s.Background = "#ffffff"
	}
	return s
}

func PNG(content string, size int) ([]byte, error) {
	if size < 128 {
		size = 256
	}
	return qrcode.Encode(content, qrcode.Medium, size)
}

func WritePNG(path, content string, size int) error {
	b, err := PNG(content, size)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func WriteSVG(path, content string) error {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return err
	}
	bmp := q.Bitmap()
	n := len(bmp)
	var buf bytes.Buffer
	buf.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, n, n))
	buf.WriteString(`<rect width="100%" height="100%" fill="#fff"/>`)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if bmp[y][x] {
				buf.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="1" height="1" fill="#000"/>`, x, y))
			}
		}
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
