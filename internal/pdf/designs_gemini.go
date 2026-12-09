package pdf

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/phpdave11/gofpdf"
)

func isGeminiDesign(id string) bool {
	switch id {
	case "color_clean", "color_executive", "color_factsheet", "color_sidebar", "color_urban":
		return true
	default:
		return false
	}
}

func drawGeminiCard(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	switch c.TemplateID {
	case "color_clean":
		drawClean(pdf, c, x, y, w, h)
	case "color_executive":
		drawExecutive(pdf, c, x, y, w, h)
	case "color_factsheet":
		drawFactsheet(pdf, c, x, y, w, h)
	case "color_sidebar":
		drawSidebar(pdf, c, x, y, w, h)
	case "color_urban":
		drawUrban(pdf, c, x, y, w, h)
	}
}

func placePhoto(pdf *gofpdf.Fpdf, path string, px, py, pw, ph float64) {
	if path == "" {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(path), "."))
	if ext == "JPG" {
		ext = "JPEG"
	}
	if ext != "JPEG" && ext != "PNG" {
		return
	}
	pdf.ImageOptions(path, px, py, pw, ph, false, gofpdf.ImageOptions{ImageType: ext}, 0, "")
}

func placeQR(pdf *gofpdf.Fpdf, path string, qx, qy, size float64) {
	if path == "" {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	pdf.ImageOptions(path, qx, qy, size, size, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
}

func qrSizeFor(printSize string) float64 {
	if printSize == "business" {
		return 18
	}
	return 26
}

func drawBadge(pdf *gofpdf.Fpdf, x, y, w, h float64, fill, textCol rgb, label string) {
	setRGBFill(pdf, fill)
	pdf.RoundedRect(x, y, w, h, 1.2, "1234", "F")
	setRGBText(pdf, textCol)
	pdf.SetFont("Helvetica", "B", 6)
	pdf.SetXY(x, y+1.1)
	pdf.CellFormat(w, h-1.5, label, "", 0, "C", false, 0, "")
}

func drawClean(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	pad := 7.0
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")

	photo := 28.0
	if c.PrintSize == "business" {
		photo = 20
	}
	px := x + w - pad - photo
	py := y + pad
	if c.ShowPhoto && c.PhotoPath != "" {
		setRGBDraw(pdf, rgb{210, 214, 220})
		pdf.SetLineWidth(0.4)
		pdf.Rect(px-0.5, py-0.5, photo+1, photo+1, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo)
	}

	textW := w - 2*pad - photo - 4
	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(x+pad, y+pad)
	pdf.MultiCell(textW, 5, strings.ToUpper(c.Name), "", "L", false)
	ty := pdf.GetY() + 0.5
	if c.Degree != "" {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 7)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(textW, 3.2, c.Degree, "", "L", false)
		ty = pdf.GetY() + 1
	}
	setRGBFill(pdf, rgb{220, 224, 230})
	pdf.Rect(x+pad, ty, textW, 0.35, "F")
	ty += 2.5
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(textW, 3.6, c.Headline, "", "L", false)
		ty = pdf.GetY() + 1.5
	}
	drawBadge(pdf, x+pad, ty, 28, 5.5, st.Accent, rgb{255, 255, 255}, "PRAXIS")
	ty += 9

	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(x+pad, ty)
	pdf.Cell(40, 4, "PROFIL")
	ty += 5
	bio := c.MiniBio
	if bio == "" {
		bio = c.Claim
	}
	if bio != "" {
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 7)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(w-2*pad, 3.3, trimRunes(bio, 220), "", "L", false)
		ty = pdf.GetY() + 2
	}
	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(x+pad, ty)
	pdf.Cell(60, 4, "SCHWERPUNKTE & STATIONEN")
	ty += 5
	for _, f := range c.Facts {
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 7)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(w-2*pad-qrSizeFor(c.PrintSize)-4, 3.2, "• "+f, "", "L", false)
		ty = pdf.GetY()
		if ty > y+h-pad-32 {
			break
		}
	}

	qs := qrSizeFor(c.PrintSize)
	placeQR(pdf, c.QRPNGPath, x+w-pad-qs, y+h-pad-qs, qs)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(x+pad, y+h-pad-3)
	pdf.Cell(40, 3, "Clean")
}

func drawExecutive(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	pad := 7.0
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	setRGBDraw(pdf, st.Accent)
	pdf.SetLineWidth(0.45)
	pdf.Rect(x+2, y+2, w-4, h-4, "D")

	photo := 26.0
	if c.PrintSize == "business" {
		photo = 18
	}
	px, py := x+pad, y+pad
	if c.ShowPhoto && c.PhotoPath != "" {
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(0.9)
		pdf.Rect(px-1, py-1, photo+2, photo+2, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo)
	}

	tx := x + pad + photo + 4
	tw := w - pad - tx
	setRGBText(pdf, st.Accent)
	pdf.SetFont("Helvetica", "", 5.5)
	pdf.SetXY(tx, y+pad)
	pdf.Cell(tw, 3, "EXECUTIVE PORTFOLIO")
	setRGBText(pdf, st.Accent)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetXY(tx, y+pad+4)
	pdf.MultiCell(tw, 4.8, strings.ToUpper(c.Name), "", "L", false)
	ty := pdf.GetY()
	if c.Degree != "" {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(tx, ty)
		pdf.MultiCell(tw, 3, c.Degree, "", "L", false)
		ty = pdf.GetY()
	}
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(tx, ty+0.5)
		pdf.MultiCell(tw, 3.3, c.Headline, "", "L", false)
		ty = pdf.GetY() + 1
	}
	drawBadge(pdf, tx, ty, 32, 5, st.Accent, rgb{10, 19, 33}, "20 JAHRE PRAXIS")
	ty = y + pad + photo + 4
	if ty < pdf.GetY()+2 {
		ty = pdf.GetY() + 2
	}

	boxH := 18.0
	setRGBFill(pdf, rgb{245, 240, 230})
	setRGBDraw(pdf, st.Accent)
	pdf.SetLineWidth(0.5)
	pdf.RoundedRect(x+pad, ty, w-2*pad, boxH, 1.5, "1234", "FD")
	setRGBText(pdf, rgb{20, 20, 25})
	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetXY(x+pad+2, ty+1.5)
	pdf.Cell(40, 3.5, "PROFIL & VISION")
	bio := c.MiniBio
	if bio == "" {
		bio = c.Claim
	}
	setRGBText(pdf, rgb{40, 40, 48})
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetXY(x+pad+2, ty+5.5)
	pdf.MultiCell(w-2*pad-4, 3, trimRunes(bio, 180), "", "L", false)
	ty += boxH + 3

	setRGBText(pdf, st.Accent)
	pdf.SetFont("Helvetica", "B", 7.5)
	pdf.SetXY(x+pad, ty)
	pdf.Cell(50, 3.5, "WERDEGANG")
	ty += 4.5
	for _, f := range c.Facts {
		setRGBFill(pdf, st.Accent)
		pdf.Circle(x+pad+1.2, ty+1.4, 1.0, "F")
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(x+pad+4, ty)
		pdf.MultiCell(w-2*pad-qrSizeFor(c.PrintSize)-8, 3, f, "", "L", false)
		ty = pdf.GetY() + 0.8
		if ty > y+h-pad-30 {
			break
		}
	}

	qs := qrSizeFor(c.PrintSize)
	placeQR(pdf, c.QRPNGPath, x+w-pad-qs, y+h-pad-qs, qs)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(x+pad, y+h-pad-3)
	pdf.Cell(50, 3, "Executive")
}

func drawFactsheet(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	pad := 6.0
	orange := rgb{217, 124, 29}
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")

	headerH := 34.0
	if c.PrintSize == "business" {
		headerH = 26
	}
	setRGBFill(pdf, *st.HeaderBG)
	pdf.Rect(x, y, w, headerH, "F")

	photo := 24.0
	if c.PrintSize == "business" {
		photo = 16
	}
	px, py := x+pad, y+5
	if c.ShowPhoto && c.PhotoPath != "" {
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(1.1)
		pdf.Rect(px-0.8, py-0.8, photo+1.6, photo+1.6, "D")
		setRGBDraw(pdf, rgb{255, 255, 255})
		pdf.SetLineWidth(0.5)
		pdf.Rect(px-0.2, py-0.2, photo+0.4, photo+0.4, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo)
	}

	tx := x + pad + photo + 4
	tw := w - pad - tx
	setRGBText(pdf, rgb{180, 200, 210})
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(tx, y+4)
	pdf.Cell(tw, 3, "EXECUTIVE KURZPROFIL")
	setRGBText(pdf, rgb{255, 255, 255})
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetXY(tx, y+8)
	pdf.MultiCell(tw, 4.5, strings.ToUpper(c.Name), "", "L", false)
	ty := pdf.GetY()
	line := c.Degree
	if c.Headline != "" {
		if line != "" {
			line += " | "
		}
		line += c.Headline
	}
	setRGBText(pdf, rgb{210, 220, 230})
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetXY(tx, ty)
	pdf.MultiCell(tw, 3, trimRunes(line, 90), "", "L", false)
	ty = pdf.GetY() + 1
	bx := tx
	for _, label := range []string{"PRAXIS", "FUEHRUNG", "BUDGET"} {
		drawBadge(pdf, bx, ty, 18, 4.5, orange, rgb{255, 255, 255}, label)
		bx += 19.5
		if bx > x+w-pad-18 {
			break
		}
	}

	ty = y + headerH + 4
	kpiW := (w - 2*pad - 6) / 4
	kpis := []string{"20+ Jahre", "Abschluss", "Fuehrung", "Events"}
	if c.Degree != "" {
		kpis[1] = trimRunes(c.Degree, 18)
	}
	for i, k := range kpis {
		kx := x + pad + float64(i)*(kpiW+2)
		setRGBFill(pdf, rgb{255, 255, 255})
		setRGBDraw(pdf, rgb{210, 215, 220})
		pdf.SetLineWidth(0.3)
		pdf.Rect(kx, ty, kpiW, 12, "FD")
		setRGBText(pdf, st.Title)
		pdf.SetFont("Helvetica", "B", 6.5)
		pdf.SetXY(kx+1, ty+3.5)
		pdf.MultiCell(kpiW-2, 2.8, k, "", "C", false)
	}
	ty += 15

	setRGBFill(pdf, rgb{248, 250, 252})
	setRGBFill(pdf, st.Accent)
	pdf.Rect(x+pad, ty, 2.2, 14, "F")
	setRGBFill(pdf, rgb{248, 250, 252})
	pdf.Rect(x+pad+2.2, ty, w-2*pad-2.2, 14, "F")
	bio := c.MiniBio
	if bio == "" {
		bio = c.Claim
	}
	setRGBText(pdf, st.Body)
	pdf.SetFont("Helvetica", "", 6.8)
	pdf.SetXY(x+pad+4, ty+2)
	pdf.MultiCell(w-2*pad-6, 3, trimRunes(bio, 160), "", "L", false)
	ty += 17

	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 7.5)
	pdf.SetXY(x+pad, ty)
	pdf.Cell(60, 3.5, "WERDEGANG & QUALIFIKATION")
	ty += 4.5
	for _, f := range c.Facts {
		setRGBFill(pdf, st.Accent)
		pdf.Circle(x+pad+1.2, ty+1.3, 1.0, "F")
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(x+pad+4, ty)
		pdf.MultiCell(w-2*pad-qrSizeFor(c.PrintSize)-10, 3, f, "", "L", false)
		ty = pdf.GetY() + 0.6
		if ty > y+h-pad-28 {
			break
		}
	}

	qs := qrSizeFor(c.PrintSize)
	placeQR(pdf, c.QRPNGPath, x+w-pad-qs, y+h-pad-qs, qs)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(x+pad, y+h-pad-3)
	pdf.Cell(50, 3, "Fact-Sheet")
}

func drawSidebar(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	navy := rgb{20, 35, 55}
	sideW := 14.0
	if c.PrintSize == "business" {
		sideW = 10
	}
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	setRGBFill(pdf, navy)
	pdf.Rect(x, y, sideW, h, "F")
	setRGBFill(pdf, st.Accent)
	pdf.Rect(x+sideW, y, 1.2, h, "F")

	pad := 6.0
	lx := x + sideW + 4
	contentW := w - sideW - pad - 4

	photo := 26.0
	if c.PrintSize == "business" {
		photo = 18
	}
	// Circle approximated: draw accent ring + square photo inset (PNG circle if prepared)
	cx := x + sideW/2
	cy := y + pad + photo/2
	if c.ShowPhoto && c.PhotoPath != "" {
		setRGBFill(pdf, st.Accent)
		pdf.Circle(cx, cy, photo/2+1.4, "F")
		setRGBFill(pdf, st.BG)
		pdf.Circle(cx, cy, photo/2+0.3, "F")
		placePhoto(pdf, c.PhotoPath, cx-photo/2, cy-photo/2, photo, photo)
	}

	ty := y + pad
	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetXY(lx, ty)
	pdf.MultiCell(contentW, 4.8, strings.ToUpper(c.Name), "", "L", false)
	ty = pdf.GetY()
	if c.Degree != "" {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(lx, ty)
		pdf.MultiCell(contentW, 3, c.Degree, "", "L", false)
		ty = pdf.GetY() + 1
	}
	setRGBFill(pdf, rgb{210, 205, 198})
	pdf.Rect(lx, ty, contentW*0.85, 0.35, "F")
	ty += 2.5
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "I", 8)
		pdf.SetXY(lx, ty)
		pdf.MultiCell(contentW, 3.4, c.Headline, "", "L", false)
		ty = pdf.GetY() + 1.5
	}
	drawBadge(pdf, lx, ty, 28, 5.2, st.Accent, rgb{255, 255, 255}, "20 JAHRE PRAXIS")
	ty += 9

	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(lx, ty)
	pdf.Cell(30, 3.5, "PROFIL")
	setRGBFill(pdf, st.Accent)
	pdf.Rect(lx, ty+4, 10, 0.7, "F")
	ty += 6
	bio := c.MiniBio
	if bio == "" {
		bio = c.Claim
	}
	setRGBFill(pdf, rgb{235, 228, 218})
	pdf.Rect(lx, ty, contentW, 16, "F")
	setRGBFill(pdf, st.Accent)
	pdf.Rect(lx, ty, 2, 16, "F")
	setRGBText(pdf, st.Body)
	pdf.SetFont("Helvetica", "", 6.8)
	pdf.SetXY(lx+3.5, ty+2)
	pdf.MultiCell(contentW-5, 3, trimRunes(bio, 150), "", "L", false)
	ty += 19

	setRGBText(pdf, st.Title)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(lx, ty)
	pdf.Cell(60, 3.5, "SCHWERPUNKTE & STATIONEN")
	setRGBFill(pdf, st.Accent)
	pdf.Rect(lx, ty+4, 10, 0.7, "F")
	ty += 6.5
	for _, f := range c.Facts {
		setRGBFill(pdf, navy)
		pdf.Circle(lx+1.2, ty+1.3, 1.0, "F")
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(lx+4, ty)
		pdf.MultiCell(contentW-qrSizeFor(c.PrintSize)-6, 3, f, "", "L", false)
		ty = pdf.GetY() + 0.6
		if ty > y+h-pad-28 {
			break
		}
	}

	qs := qrSizeFor(c.PrintSize)
	placeQR(pdf, c.QRPNGPath, x+w-pad-qs, y+h-pad-qs, qs)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(lx, y+h-pad-3)
	pdf.Cell(40, 3, "Sidebar")
}

func drawUrban(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	cyan := rgb{40, 220, 230}
	pink := rgb{255, 80, 160}
	yellow := rgb{255, 220, 40}
	pad := 6.0

	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	// Neon accent strips (simplified splatters)
	setRGBFill(pdf, pink)
	pdf.Rect(x, y, w, 3.5, "F")
	setRGBFill(pdf, cyan)
	pdf.Rect(x, y+3.5, w*0.35, 2.2, "F")
	setRGBFill(pdf, yellow)
	pdf.Rect(x+w*0.55, y+3.5, w*0.45, 2.2, "F")

	photo := 28.0
	if c.PrintSize == "business" {
		photo = 18
	}
	px, py := x+pad, y+9
	if c.ShowPhoto && c.PhotoPath != "" {
		setRGBDraw(pdf, yellow)
		pdf.SetLineWidth(1.2)
		pdf.Rect(px-1, py-1, photo+2, photo+2, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo)
		setRGBFill(pdf, rgb{10, 10, 12})
		pdf.Rect(px, py+photo+1, photo, 5, "F")
		setRGBText(pdf, yellow)
		pdf.SetFont("Helvetica", "B", 4.5)
		pdf.SetXY(px, py+photo+1.5)
		pdf.CellFormat(photo, 4, "ALL ACCESS", "", 0, "C", false, 0, "")
	}

	tx := x + pad + photo + 4
	tw := w - pad - tx
	setRGBFill(pdf, yellow)
	pdf.Rect(tx, y+9, tw, 10, "F")
	setRGBText(pdf, rgb{10, 10, 12})
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetXY(tx+1.5, y+10.5)
	pdf.MultiCell(tw-3, 4, strings.ToUpper(c.Name), "", "L", false)

	ty := y + 21
	setRGBFill(pdf, yellow)
	pdf.Rect(tx, ty, tw, 6, "F")
	setRGBFill(pdf, rgb{10, 10, 12})
	// caution stripe approx
	for i := 0; i < 8; i++ {
		pdf.SetFillColor(10, 10, 12)
		pdf.Rect(tx+float64(i)*3.2, ty, 1.4, 6, "F")
	}
	setRGBText(pdf, rgb{10, 10, 12})
	pdf.SetFont("Helvetica", "B", 6)
	pdf.SetXY(tx+1, ty+1.2)
	pdf.Cell(tw-2, 4, trimRunes(strings.ToUpper(c.Headline), 42))
	ty += 9

	setRGBFill(pdf, rgb{255, 255, 255})
	pdf.RoundedRect(tx, ty, tw, 8, 1, "1234", "F")
	setRGBText(pdf, rgb{20, 20, 25})
	pdf.SetFont("Helvetica", "", 6)
	pdf.SetXY(tx+1.5, ty+1.2)
	pdf.MultiCell(tw-3, 2.8, trimRunes(c.Degree, 80), "", "L", false)
	ty = y + pad + photo + 10
	if ty < y+40 {
		ty = y + 40
	}

	bio := c.MiniBio
	if bio == "" {
		bio = c.Claim
	}
	setRGBFill(pdf, rgb{255, 255, 255})
	pdf.RoundedRect(x+pad, ty, w-2*pad, 16, 1.5, "1234", "F")
	setRGBText(pdf, rgb{20, 20, 28})
	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetXY(x+pad+2, ty+1.5)
	pdf.Cell(40, 3, "MISSION & PROFIL")
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetXY(x+pad+2, ty+5)
	pdf.MultiCell(w-2*pad-4, 2.9, trimRunes(bio, 160), "", "L", false)
	ty += 19

	setRGBFill(pdf, rgb{255, 255, 255})
	pdf.RoundedRect(x+pad, ty, w-2*pad-qrSizeFor(c.PrintSize)-4, 22, 1.5, "1234", "F")
	setRGBText(pdf, rgb{20, 20, 28})
	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetXY(x+pad+2, ty+1.5)
	pdf.Cell(50, 3, "STATIONEN")
	fty := ty + 5.5
	for _, f := range c.Facts {
		setRGBText(pdf, pink)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(x+pad+2, fty)
		pdf.Cell(3, 3, ">")
		setRGBText(pdf, rgb{20, 20, 28})
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(x+pad+5, fty)
		pdf.MultiCell(w-2*pad-qrSizeFor(c.PrintSize)-12, 2.8, trimRunes(f, 70), "", "L", false)
		fty = pdf.GetY() + 0.4
		if fty > ty+20 {
			break
		}
	}

	// Skill pills
	pillY := y + h - pad - 12
	colors := []rgb{cyan, yellow, pink, rgb{255, 255, 255}}
	px0 := x + pad
	for i, f := range c.Facts {
		if i >= 4 {
			break
		}
		label := strings.ToUpper(trimRunes(f, 18))
		pw := float64(len(label))*1.35 + 6
		if pw > 36 {
			pw = 36
		}
		setRGBFill(pdf, colors[i%len(colors)])
		pdf.RoundedRect(px0, pillY, pw, 5.5, 1.5, "1234", "F")
		tc := rgb{10, 10, 12}
		if i == 2 {
			tc = rgb{255, 255, 255}
		}
		setRGBText(pdf, tc)
		pdf.SetFont("Helvetica", "B", 4.5)
		pdf.SetXY(px0, pillY+1.2)
		pdf.CellFormat(pw, 3.5, label, "", 0, "C", false, 0, "")
		px0 += pw + 2
		if px0 > x+w-pad-30 {
			break
		}
	}

	qs := qrSizeFor(c.PrintSize)
	setRGBFill(pdf, pink)
	pdf.Circle(x+w-pad-qs/2, y+h-pad-qs/2, qs/2+2.2, "F")
	setRGBFill(pdf, rgb{10, 10, 12})
	pdf.Circle(x+w-pad-qs/2, y+h-pad-qs/2, qs/2+0.8, "F")
	placeQR(pdf, c.QRPNGPath, x+w-pad-qs, y+h-pad-qs, qs)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 5)
	pdf.SetXY(x+pad, y+h-pad-3)
	pdf.Cell(40, 3, "Urban")
}
