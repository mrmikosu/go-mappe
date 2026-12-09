package pdf

import (
	"os"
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

func qrSizeFor(printSize string, w float64) float64 {
	if printSize == "business" {
		return 17.5
	}
	if printSize == "a5" && w > 120 {
		return 31.0
	}
	return 26.0
}

func drawBadge(pdf *gofpdf.Fpdf, x, y, w, h float64, fill, textCol rgb, label string) {
	setRGBFill(pdf, fill)
	pdf.RoundedRect(x, y, w, h, 1.2, "1234", "F")
	setRGBText(pdf, textCol)
	pdf.SetFont("Helvetica", "B", 5.8)
	pdf.SetXY(x, y+0.9)
	pdf.CellFormat(w, h-1.4, pdfText(label), "", 0, "C", false, 0, "")
}

func hasValidPhoto(c CardInput) bool {
	if !c.ShowPhoto || c.PhotoPath == "" {
		return false
	}
	_, err := os.Stat(c.PhotoPath)
	return err == nil
}

func drawClean(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	isBiz := c.PrintSize == "business"
	pad := 7.0
	if isBiz {
		pad = 4.5
	}
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")

	photo := 26.0
	if isBiz {
		photo = 16.5
	}
	hasPh := hasValidPhoto(c)
	px := x + w - pad - photo
	py := y + pad
	if hasPh {
		setRGBDraw(pdf, rgb{210, 214, 220})
		pdf.SetLineWidth(0.4)
		pdf.Rect(px-0.5, py-0.5, photo+1, photo+1, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo, false)
	}

	textW := w - 2*pad
	if hasPh {
		textW -= photo + 4
	}
	setRGBText(pdf, st.Title)
	nameSz := 13.0
	if isBiz {
		nameSz = 10.5
	}
	pdf.SetFont("Helvetica", "B", nameSz)
	pdf.SetXY(x+pad, y+pad)
	pdf.MultiCell(textW, 4.6, pdfText(strings.ToUpper(c.Name)), "", "L", false)
	ty := pdf.GetY() + 0.2
	if c.Degree != "" {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(textW, 3.1, pdfText(c.Degree), "", "L", false)
		ty = pdf.GetY() + 0.8
	}
	setRGBFill(pdf, rgb{220, 224, 230})
	pdf.Rect(x+pad, ty, textW, 0.35, "F")
	ty += 2.0
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "B", 7.8)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(textW, 3.4, pdfText(c.Headline), "", "L", false)
		ty = pdf.GetY() + 1.5
	}
	if !isBiz {
		drawBadge(pdf, x+pad, ty, 28, 5.2, st.Accent, rgb{255, 255, 255}, "PRAXIS")
		ty += 8
		if ty < py+photo+2 {
			ty = py + photo + 2
		}
	} else {
		if ty < py+photo+1.5 {
			ty = py + photo + 1.5
		}
	}

	qs := qrSizeFor(c.PrintSize, w)
	qx := x + w - pad - qs
	qy := y + h - pad - qs
	factW := w - 2*pad - qs - 4

	if !isBiz {
		setRGBText(pdf, st.Title)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetXY(x+pad, ty)
		pdf.Cell(40, 4, "PROFIL")
		ty += 4.5
		bio := c.MiniBio
		if bio == "" {
			bio = c.Claim
		}
		if bio != "" {
			setRGBText(pdf, st.Body)
			pdf.SetFont("Helvetica", "", 7)
			pdf.SetXY(x+pad, ty)
			pdf.MultiCell(w-2*pad, 3.2, pdfText(trimRunes(bio, 210)), "", "L", false)
			ty = pdf.GetY() + 2
		}
		if ty < qy-4 {
			setRGBText(pdf, st.Title)
			pdf.SetFont("Helvetica", "B", 8)
			pdf.SetXY(x+pad, ty)
			pdf.Cell(60, 4, "SCHWERPUNKTE & STATIONEN")
			ty += 4.5
		}
	}

	for _, f := range c.Facts {
		if ty > y+h-pad-4 {
			break
		}
		curW := w - 2*pad
		if ty+3.5 >= qy {
			curW = factW
		}
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(x+pad, ty)
		pdf.MultiCell(curW, 3.1, pdfText("• "+f), "", "L", false)
		ty = pdf.GetY() + 0.3
	}

	placeSquareQR(pdf, c.QRPNGPath, qx, qy, qs, false)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(x+pad, y+h-pad-2.6)
	pdf.Cell(40, 2.6, "Clean")
}

func drawExecutive(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	isBiz := c.PrintSize == "business"
	pad := 7.0
	if isBiz {
		pad = 4.5
	}
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	setRGBDraw(pdf, st.Accent)
	pdf.SetLineWidth(0.45)
	pdf.Rect(x+2, y+2, w-4, h-4, "D")

	photo := 25.0
	if isBiz {
		photo = 16.0
	}
	hasPh := hasValidPhoto(c)
	px, py := x+pad, y+pad
	if hasPh {
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(0.85)
		pdf.Rect(px-0.9, py-0.9, photo+1.8, photo+1.8, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo, false)
	}

	tx := x + pad
	if hasPh {
		tx += photo + 4
	}
	tw := x + w - pad - tx
	setRGBText(pdf, st.Accent)
	pdf.SetFont("Helvetica", "", 5.2)
	pdf.SetXY(tx, y+pad)
	pdf.Cell(tw, 2.8, "EXECUTIVE PORTFOLIO")
	setRGBText(pdf, st.Accent)
	nameSz := 11.5
	if isBiz {
		nameSz = 9.5
	}
	pdf.SetFont("Helvetica", "B", nameSz)
	pdf.SetXY(tx, y+pad+3.4)
	pdf.MultiCell(tw, 4.2, pdfText(strings.ToUpper(c.Name)), "", "L", false)
	ty := pdf.GetY() + 0.2
	if c.Degree != "" {
		setRGBText(pdf, rgb{215, 208, 190})
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(tx, ty)
		pdf.MultiCell(tw, 2.9, pdfText(c.Degree), "", "L", false)
		ty = pdf.GetY()
	}
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "B", 7.2)
		pdf.SetXY(tx, ty+0.4)
		pdf.MultiCell(tw, 3.1, pdfText(c.Headline), "", "L", false)
		ty = pdf.GetY() + 1.0
	}
	if !isBiz {
		drawBadge(pdf, tx, ty, 32, 4.8, st.Accent, rgb{10, 19, 33}, "20 JAHRE PRAXIS")
		ty = pdf.GetY() + 2
	}
	if hasPh && ty < y+pad+photo+2.5 {
		ty = y + pad + photo + 2.5
	}

	qs := qrSizeFor(c.PrintSize, w)
	qx := x + w - pad - qs
	qy := y + h - pad - qs

	if !isBiz {
		boxH := 17.5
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
		pdf.SetXY(x+pad+2, ty+5.2)
		pdf.MultiCell(w-2*pad-4, 3, pdfText(trimRunes(bio, 175)), "", "L", false)
		ty += boxH + 3
	}

	if ty < y+h-pad-8 {
		setRGBText(pdf, st.Accent)
		pdf.SetFont("Helvetica", "B", 7.2)
		pdf.SetXY(x+pad, ty)
		pdf.Cell(50, 3.2, "WERDEGANG")
		ty += 4.2
	}
	for _, f := range c.Facts {
		if ty > y+h-pad-4 {
			break
		}
		curW := w - 2*pad - 6
		if ty+3.5 >= qy {
			curW = qx - (x + pad + 4) - 3
		}
		if curW < 20 {
			break
		}
		setRGBFill(pdf, st.Accent)
		pdf.Circle(x+pad+1.2, ty+1.4, 0.9, "F")
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "", 6.6)
		pdf.SetXY(x+pad+3.8, ty)
		pdf.MultiCell(curW, 3, pdfText(f), "", "L", false)
		ty = pdf.GetY() + 0.6
	}

	placeSquareQR(pdf, c.QRPNGPath, qx, qy, qs, true)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(x+pad, y+h-pad-2.6)
	pdf.Cell(50, 2.6, "Executive")
}

func drawFactsheet(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	isBiz := c.PrintSize == "business"
	pad := 6.0
	if isBiz {
		pad = 4.5
	}
	orange := rgb{217, 124, 29}
	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")

	headerH := 33.0
	if isBiz {
		headerH = 22.0
	}
	setRGBFill(pdf, *st.HeaderBG)
	pdf.Rect(x, y, w, headerH, "F")

	photo := 23.0
	if isBiz {
		photo = 15.0
	}
	hasPh := hasValidPhoto(c)
	px, py := x+pad, y+4.5
	if isBiz {
		py = y + 3.5
	}
	if hasPh {
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(1.0)
		pdf.Rect(px-0.8, py-0.8, photo+1.6, photo+1.6, "D")
		setRGBDraw(pdf, rgb{255, 255, 255})
		pdf.SetLineWidth(0.45)
		pdf.Rect(px-0.2, py-0.2, photo+0.4, photo+0.4, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo, false)
	}

	tx := x + pad
	if hasPh {
		tx += photo + 4
	}
	tw := x + w - pad - tx
	setRGBText(pdf, rgb{180, 200, 210})
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(tx, y+3.5)
	pdf.Cell(tw, 2.8, "EXECUTIVE KURZPROFIL")
	setRGBText(pdf, rgb{255, 255, 255})
	nameSz := 11.5
	if isBiz {
		nameSz = 9.5
	}
	pdf.SetFont("Helvetica", "B", nameSz)
	pdf.SetXY(tx, y+6.8)
	pdf.MultiCell(tw, 4.0, pdfText(strings.ToUpper(c.Name)), "", "L", false)
	ty := pdf.GetY() + 0.2
	if c.Degree != "" {
		setRGBText(pdf, rgb{230, 238, 245})
		degSz := 6.6
		if isBiz {
			degSz = 6.0
		}
		pdf.SetFont("Helvetica", "", degSz)
		pdf.SetXY(tx, ty)
		pdf.MultiCell(tw, 2.8, pdfText(c.Degree), "", "L", false)
		ty = pdf.GetY() + 0.4
	}
	if c.Headline != "" {
		setRGBText(pdf, rgb{195, 210, 222})
		pdf.SetFont("Helvetica", "", 6.0)
		pdf.SetXY(tx, ty)
		pdf.MultiCell(tw, 2.8, pdfText(trimRunes(c.Headline, 68)), "", "L", false)
		ty = pdf.GetY() + 0.8
	}
	if !isBiz && ty < y+headerH-5 {
		bx := tx
		for _, label := range []string{"PRAXIS", "FÜHRUNG", "BUDGET"} {
			drawBadge(pdf, bx, ty, 18, 4.3, orange, rgb{255, 255, 255}, label)
			bx += 19.5
			if bx > x+w-pad-18 {
				break
			}
		}
	}

	ty = y + headerH + 3.5
	qs := qrSizeFor(c.PrintSize, w)
	qx := x + w - pad - qs
	qy := y + h - pad - qs

	if !isBiz {
		kpiW := (w - 2*pad - 6) / 4
		kpis := []string{"20+ Jahre", "Abschluss", "Führung", "Events"}
		if c.Degree != "" {
			kpis[1] = trimRunes(c.Degree, 18)
		}
		for i, k := range kpis {
			kx := x + pad + float64(i)*(kpiW+2)
			setRGBFill(pdf, rgb{255, 255, 255})
			setRGBDraw(pdf, rgb{210, 215, 220})
			pdf.SetLineWidth(0.3)
			pdf.Rect(kx, ty, kpiW, 11.5, "FD")
			setRGBText(pdf, st.Title)
			pdf.SetFont("Helvetica", "B", 6.2)
			pdf.SetXY(kx+1, ty+3.2)
			pdf.MultiCell(kpiW-2, 2.7, pdfText(k), "", "C", false)
		}
		ty += 14.5

		setRGBFill(pdf, st.Accent)
		pdf.Rect(x+pad, ty, 2.2, 13.5, "F")
		setRGBFill(pdf, rgb{248, 250, 252})
		pdf.Rect(x+pad+2.2, ty, w-2*pad-2.2, 13.5, "F")
		bio := c.MiniBio
		if bio == "" {
			bio = c.Claim
		}
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.7)
		pdf.SetXY(x+pad+4, ty+1.8)
		pdf.MultiCell(w-2*pad-6, 2.9, pdfText(trimRunes(bio, 155)), "", "L", false)
		ty += 16.5
	}

	if ty < y+h-pad-7 {
		setRGBText(pdf, st.Title)
		pdf.SetFont("Helvetica", "B", 7.2)
		pdf.SetXY(x+pad, ty)
		pdf.Cell(60, 3.2, "WERDEGANG & QUALIFIKATION")
		ty += 4.2
	}
	for _, f := range c.Facts {
		if ty > y+h-pad-4 {
			break
		}
		curW := w - 2*pad - 5
		if ty+3.5 >= qy {
			curW = qx - (x + pad + 4) - 3
		}
		if curW < 20 {
			break
		}
		setRGBFill(pdf, st.Accent)
		pdf.Circle(x+pad+1.2, ty+1.3, 0.9, "F")
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.6)
		pdf.SetXY(x+pad+3.8, ty)
		pdf.MultiCell(curW, 3, pdfText(f), "", "L", false)
		ty = pdf.GetY() + 0.5
	}

	placeSquareQR(pdf, c.QRPNGPath, qx, qy, qs, false)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(x+pad, y+h-pad-2.6)
	pdf.Cell(50, 2.6, "Fact-Sheet")
}

func drawSidebar(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	isBiz := c.PrintSize == "business"
	navy := rgb{20, 35, 55}
	sideW := 28.0
	photo := 19.5
	pad := 5.5
	if isBiz {
		sideW = 21.0
		photo = 14.0
		pad = 4.0
	}

	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	setRGBFill(pdf, navy)
	pdf.Rect(x, y, sideW, h, "F")
	setRGBFill(pdf, st.Accent)
	pdf.Rect(x+sideW, y, 1.2, h, "F")

	lx := x + sideW + 4.5
	contentW := x + w - pad - lx

	// Center round photo cleanly inside the Navy sidebar (never overhanging the left edge).
	if hasValidPhoto(c) {
		cx := x + sideW/2
		cy := y + pad + photo/2 + 1.0
		ring := st.Accent
		gap := st.BG
		placeRoundPhoto(pdf, c.PhotoPath, cx, cy, photo/2, false, &ring, 1.1, &gap, 0.45, nil)
	}

	ty := y + pad
	setRGBText(pdf, st.Title)
	nameSz := 11.5
	if isBiz {
		nameSz = 9.5
	}
	pdf.SetFont("Helvetica", "B", nameSz)
	pdf.SetXY(lx, ty)
	pdf.MultiCell(contentW, 4.4, pdfText(strings.ToUpper(c.Name)), "", "L", false)
	ty = pdf.GetY()
	if c.Degree != "" {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 6.3)
		pdf.SetXY(lx, ty)
		pdf.MultiCell(contentW, 2.9, pdfText(c.Degree), "", "L", false)
		ty = pdf.GetY() + 0.8
	}
	setRGBFill(pdf, rgb{210, 205, 198})
	pdf.Rect(lx, ty, contentW*0.85, 0.35, "F")
	ty += 2.0
	if c.Headline != "" {
		setRGBText(pdf, st.Sub)
		pdf.SetFont("Helvetica", "I", 7.5)
		pdf.SetXY(lx, ty)
		pdf.MultiCell(contentW, 3.2, pdfText(c.Headline), "", "L", false)
		ty = pdf.GetY() + 1.4
	}
	if !isBiz {
		drawBadge(pdf, lx, ty, 28, 4.8, st.Accent, rgb{255, 255, 255}, "20 JAHRE PRAXIS")
		ty += 8.0

		setRGBText(pdf, st.Title)
		pdf.SetFont("Helvetica", "B", 7.8)
		pdf.SetXY(lx, ty)
		pdf.Cell(30, 3.2, "PROFIL")
		setRGBFill(pdf, st.Accent)
		pdf.Rect(lx, ty+3.6, 10, 0.65, "F")
		ty += 5.2
		bio := c.MiniBio
		if bio == "" {
			bio = c.Claim
		}
		setRGBFill(pdf, rgb{235, 228, 218})
		pdf.Rect(lx, ty, contentW, 15.5, "F")
		setRGBFill(pdf, st.Accent)
		pdf.Rect(lx, ty, 1.8, 15.5, "F")
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.6)
		pdf.SetXY(lx+3.2, ty+1.8)
		pdf.MultiCell(contentW-4.5, 2.9, pdfText(trimRunes(bio, 145)), "", "L", false)
		ty += 18.0
	}

	qs := qrSizeFor(c.PrintSize, w)
	qx := x + w - pad - qs
	qy := y + h - pad - qs

	if ty < y+h-pad-8 {
		setRGBText(pdf, st.Title)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(lx, ty)
		pdf.Cell(55, 3.2, "SCHWERPUNKTE & STATIONEN")
		setRGBFill(pdf, st.Accent)
		pdf.Rect(lx, ty+3.6, 10, 0.65, "F")
		ty += 5.5
	}
	for _, f := range c.Facts {
		if ty > y+h-pad-4 {
			break
		}
		curW := contentW - 4
		if ty+3.5 >= qy {
			curW = qx - (lx + 3.8) - 3
		}
		if curW < 18 {
			break
		}
		setRGBFill(pdf, navy)
		pdf.Circle(lx+1.2, ty+1.3, 0.9, "F")
		setRGBText(pdf, st.Body)
		pdf.SetFont("Helvetica", "", 6.6)
		pdf.SetXY(lx+3.8, ty)
		pdf.MultiCell(curW, 2.9, pdfText(f), "", "L", false)
		ty = pdf.GetY() + 0.5
	}

	placeSquareQR(pdf, c.QRPNGPath, qx, qy, qs, false)
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(lx, y+h-pad-2.6)
	pdf.Cell(40, 2.6, "Sidebar")
}

func drawUrban(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	st := styleFor(c.TemplateID, c.Mode)
	isBiz := c.PrintSize == "business"
	cyan := rgb{40, 220, 230}
	pink := rgb{255, 80, 160}
	yellow := rgb{255, 220, 40}
	pad := 6.0
	if isBiz {
		pad = 4.0
	}

	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")
	// Neon accent strips
	setRGBFill(pdf, pink)
	pdf.Rect(x, y, w, 3.2, "F")
	setRGBFill(pdf, cyan)
	pdf.Rect(x, y+3.2, w*0.35, 2.0, "F")
	setRGBFill(pdf, yellow)
	pdf.Rect(x+w*0.55, y+3.2, w*0.45, 2.0, "F")

	photo := 26.0
	if isBiz {
		photo = 15.5
	}
	hasPh := hasValidPhoto(c)
	px, py := x+pad, y+7.5
	if isBiz {
		py = y + 6.5
	}
	if hasPh {
		setRGBDraw(pdf, yellow)
		pdf.SetLineWidth(1.1)
		pdf.Rect(px-0.9, py-0.9, photo+1.8, photo+1.8, "D")
		placePhoto(pdf, c.PhotoPath, px, py, photo, photo, false)
		if !isBiz {
			setRGBFill(pdf, rgb{10, 10, 12})
			pdf.Rect(px, py+photo+1, photo, 4.5, "F")
			setRGBText(pdf, yellow)
			pdf.SetFont("Helvetica", "B", 4.3)
			pdf.SetXY(px, py+photo+1.3)
			pdf.CellFormat(photo, 3.8, "ALL ACCESS", "", 0, "C", false, 0, "")
		}
	}

	tx := x + pad
	if hasPh {
		tx += photo + 4
	}
	tw := x + w - pad - tx
	nameH := 8.5
	degH := 4.8
	headH := 5.0
	nameSz := 10.5
	if isBiz {
		nameH = 7.0
		degH = 4.2
		headH = 4.2
		nameSz = 8.8
	}
	setRGBFill(pdf, yellow)
	pdf.Rect(tx, py, tw, nameH, "F")
	setRGBText(pdf, rgb{10, 10, 12})
	pdf.SetFont("Helvetica", "B", nameSz)
	pdf.SetXY(tx+1.5, py+1.2)
	pdf.MultiCell(tw-3, 3.5, pdfText(strings.ToUpper(c.Name)), "", "L", false)

	ty := py + nameH + 1.0
	if c.Degree != "" {
		setRGBFill(pdf, rgb{255, 255, 255})
		pdf.RoundedRect(tx, ty, tw, degH, 0.9, "1234", "F")
		setRGBText(pdf, rgb{20, 20, 25})
		degSz := 6.0
		if isBiz {
			degSz = 5.4
		}
		pdf.SetFont("Helvetica", "B", degSz)
		pdf.SetXY(tx+1.5, ty+0.9)
		pdf.Cell(tw-3, degH-1.6, pdfText(trimRunes(c.Degree, 42)))
		ty += degH + 1.0
	}

	setRGBFill(pdf, yellow)
	pdf.Rect(tx, ty, tw, headH, "F")
	setRGBText(pdf, rgb{10, 10, 12})
	headSz := 5.8
	if isBiz {
		headSz = 5.2
	}
	pdf.SetFont("Helvetica", "B", headSz)
	pdf.SetXY(tx+1.2, ty+0.8)
	pdf.Cell(tw-2.4, headH-1.4, pdfText(trimRunes(strings.ToUpper(c.Headline), 38)))
	ty += headH + 1.2

	minBottom := py + photo + 7.5
	if isBiz {
		minBottom = py + photo + 2.5
	}
	if ty < minBottom {
		ty = minBottom
	}

	qs := qrSizeFor(c.PrintSize, w)
	rOuter := qs/2 + 2.0
	if isBiz {
		rOuter = qs/2 + 1.5
	}
	qrCx := x + w - pad - rOuter
	qrCy := y + h - pad - rOuter

	if !isBiz {
		bio := c.MiniBio
		if bio == "" {
			bio = c.Claim
		}
		setRGBFill(pdf, rgb{255, 255, 255})
		pdf.RoundedRect(x+pad, ty, w-2*pad, 15.0, 1.5, "1234", "F")
		setRGBText(pdf, rgb{20, 20, 28})
		pdf.SetFont("Helvetica", "B", 6.8)
		pdf.SetXY(x+pad+2, ty+1.4)
		pdf.Cell(40, 3, "MISSION & PROFIL")
		pdf.SetFont("Helvetica", "", 6.3)
		pdf.SetXY(x+pad+2, ty+4.8)
		pdf.MultiCell(w-2*pad-4, 2.8, pdfText(trimRunes(bio, 150)), "", "L", false)
		ty += 17.5
	}

	boxW := qrCx - rOuter - (x + pad) - 3.5
	boxH := y + h - pad - ty - 9.0
	if isBiz {
		boxH = y + h - pad - ty - 3.5
	}
	if boxW > 20 && boxH > 10 {
		setRGBFill(pdf, rgb{255, 255, 255})
		pdf.RoundedRect(x+pad, ty, boxW, boxH, 1.5, "1234", "F")
		setRGBText(pdf, rgb{20, 20, 28})
		pdf.SetFont("Helvetica", "B", 6.8)
		pdf.SetXY(x+pad+2, ty+1.4)
		pdf.Cell(45, 3, "STATIONEN")
		fty := ty + 5.0
		for _, f := range c.Facts {
			if fty > ty+boxH-3.2 {
				break
			}
			setRGBText(pdf, pink)
			pdf.SetFont("Helvetica", "B", 6.8)
			pdf.SetXY(x+pad+2, fty)
			pdf.Cell(3, 2.8, ">")
			setRGBText(pdf, rgb{20, 20, 28})
			pdf.SetFont("Helvetica", "", 6.2)
			pdf.SetXY(x+pad+5, fty)
			pdf.MultiCell(boxW-7, 2.7, pdfText(trimRunes(f, 62)), "", "L", false)
			fty = pdf.GetY() + 0.4
		}
	}

	if !isBiz {
		pillY := y + h - pad - 8.8
		colors := []rgb{cyan, yellow, pink, rgb{255, 255, 255}}
		px0 := x + pad
		for i, f := range c.Facts {
			if i >= 4 {
				break
			}
			label := strings.ToUpper(trimRunes(f, 14))
			pw := float64(len(label))*1.3 + 5
			if pw > 28 {
				pw = 28
			}
			if px0+pw > qrCx-rOuter-2.5 {
				break
			}
			setRGBFill(pdf, colors[i%len(colors)])
			pdf.RoundedRect(px0, pillY, pw, 4.8, 1.4, "1234", "F")
			tc := rgb{10, 10, 12}
			if i == 2 {
				tc = rgb{255, 255, 255}
			}
			setRGBText(pdf, tc)
			pdf.SetFont("Helvetica", "B", 4.2)
			pdf.SetXY(px0, pillY+1.0)
			pdf.CellFormat(pw, 3.0, pdfText(label), "", 0, "C", false, 0, "")
			px0 += pw + 1.8
		}
	}

	// True round QR badge (all square corners strictly inside the white circle)
	placeRoundQR(pdf, c.QRPNGPath, qrCx, qrCy, rOuter, pink, rgb{10, 10, 12})
	setRGBText(pdf, st.Muted)
	pdf.SetFont("Helvetica", "", 4.8)
	pdf.SetXY(x+pad, y+h-pad-2.4)
	pdf.Cell(30, 2.4, "Urban")
}
