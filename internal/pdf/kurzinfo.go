package pdf

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/phpdave11/gofpdf"
)

type CardInput struct {
	Name       string
	Headline   string
	Degree     string
	MiniBio    string
	Facts      []string
	Claim      string
	City       string
	Email      string
	Phone      string
	QRPNGPath  string
	PhotoPath  string
	CopyLabel  string
	PrintSize  string // business | a6 | a5
	ShowPhoto  bool
	Mode       string // color | bw
	TemplateID string
}

type SeriesInput struct {
	Cards       []CardInput
	Title       string
	OutPath     string
	PrintLayout string // a4_sheet | single
}

type rgb struct{ R, G, B int }

type cardStyle struct {
	Dark        bool
	BG          rgb
	HeaderBG    *rgb
	Accent      rgb
	Title       rgb
	HeaderTitle rgb
	Sub         rgb
	Body        rgb
	Muted       rgb
	Frame       string // "", "double", "left_bar", "accent_rule", "blocks", "soft_grid", "horizon", "navy_border"
	HeaderH     float64
}

func highestDegree(careers []models.CareerEntry) string {
	for _, c := range careers {
		if c.IsHighestDegree {
			return c.Title
		}
	}
	for _, c := range careers {
		if c.Kind == "education" {
			return c.Title
		}
	}
	return ""
}

func BuildFacts(p *models.Profile, careers []models.CareerEntry, skills []string) []string {
	var facts []string
	for _, c := range careers {
		if c.Kind == "job" {
			line := c.Title
			if c.Org != "" {
				line += " · " + c.Org
			}
			facts = append(facts, line)
			break
		}
	}
	if d := highestDegree(careers); d != "" {
		facts = append(facts, d)
	}
	for i, sk := range skills {
		if i >= 3 {
			break
		}
		facts = append(facts, sk)
	}
	return facts
}

func GenerateSeries(in SeriesInput) error {
	if err := os.MkdirAll(filepath.Dir(in.OutPath), 0o755); err != nil {
		return err
	}
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(pdfText(in.Title), false)
	pdf.SetAutoPageBreak(false, 0)
	for i, card := range in.Cards {
		if in.PrintLayout == "single" {
			w, h := cardMM(card.PrintSize)
			pdf.AddPageFormat("P", gofpdf.SizeType{Wd: w, Ht: h})
			drawCard(pdf, card, 0, 0, w, h)
			continue
		}
		switch card.PrintSize {
		case "business":
			if i%10 == 0 {
				pdf.AddPageFormat("P", gofpdf.SizeType{Wd: 210, Ht: 297})
			}
			slot := i % 10
			col := slot % 2
			row := slot / 2
			cw, ch := 90.0, 55.0
			x := 12.0 + float64(col)*(cw+6)
			y := 8.0 + float64(row)*(ch+2.5)
			drawCard(pdf, card, x, y, cw, ch)
		case "a5":
			if i%2 == 0 {
				pdf.AddPageFormat("P", gofpdf.SizeType{Wd: 297, Ht: 210})
			}
			col := i % 2
			cw, ch := 148.0, 210.0
			x := float64(col) * (cw + 1.0)
			drawCard(pdf, card, x, 0, cw, ch)
		default:
			if i%4 == 0 {
				pdf.AddPageFormat("P", gofpdf.SizeType{Wd: 210, Ht: 297})
			}
			col := i % 2
			row := (i % 4) / 2
			cw, ch := 95.0, 130.0
			x := 10.0 + float64(col)*(cw+5)
			y := 10.0 + float64(row)*(ch+5)
			drawCard(pdf, card, x, y, cw, ch)
		}
	}
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPageFormat("P", gofpdf.SizeType{Wd: 210, Ht: 297})
	pdf.SetFont("Helvetica", "B", 16)
	pdf.Cell(0, 10, pdfText("Verteilblatt · "+in.Title))
	pdf.Ln(14)
	pdf.SetFont("Helvetica", "", 11)
	for _, c := range in.Cards {
		line := c.CopyLabel
		if c.CopyLabel == "" {
			line = c.Name
		}
		pdf.Cell(0, 8, pdfText(line))
		pdf.Ln(8)
	}
	return pdf.OutputFileAndClose(in.OutPath)
}

func cardMM(size string) (float64, float64) {
	switch size {
	case "business":
		return 90, 55
	case "a5":
		return 148, 210
	default:
		return 105, 148
	}
}

func styleFor(templateID, mode string) cardStyle {
	_, tid := ResolveTemplate(mode, templateID)
	ink := rgb{23, 32, 43}
	lime := rgb{216, 243, 106}
	orange := rgb{255, 121, 89}
	navy := rgb{30, 58, 95}
	paper := rgb{247, 244, 238}
	sand := rgb{235, 232, 224}
	coral := rgb{232, 120, 108}
	moss := rgb{74, 110, 86}
	slate := rgb{70, 90, 110}
	sunset := rgb{232, 150, 90}

	switch tid {
	case "bw_minimal":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}}
	case "bw_frame":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "double"}
	case "bw_rule":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{75, 80, 90}, Body: rgb{60, 65, 75}, Muted: rgb{105, 110, 120}, Frame: "left_bar"}
	case "bw_type":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{65, 70, 80}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "accent_rule"}
	case "bw_blocks":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: rgb{220, 220, 220}, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{95, 100, 110}, Frame: "blocks"}
	case "bw_column":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: rgb{184, 188, 194}, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "left_bar"}
	case "bw_horizon":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: rgb{140, 145, 153}, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "horizon"}
	case "bw_grid":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "soft_grid"}
	case "bw_ink":
		return cardStyle{BG: rgb{255, 255, 255}, Accent: ink, Title: ink, Sub: rgb{65, 70, 80}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, Frame: "accent_rule"}
	case "bw_folio":
		h := rgb{230, 232, 235}
		return cardStyle{BG: rgb{255, 255, 255}, HeaderBG: &h, Accent: rgb{140, 145, 153}, Title: ink, HeaderTitle: ink, Sub: rgb{70, 75, 85}, Body: rgb{55, 60, 70}, Muted: rgb{100, 105, 115}, HeaderH: 26}
	case "color_signal":
		return cardStyle{Dark: true, BG: ink, HeaderBG: &lime, Accent: lime, Title: rgb{243, 245, 247}, HeaderTitle: ink, Sub: lime, Body: rgb{220, 227, 234}, Muted: rgb{178, 194, 209}, HeaderH: 26}
	case "color_stage":
		return cardStyle{Dark: true, BG: rgb{20, 15, 18}, Accent: orange, Title: rgb{246, 239, 232}, HeaderTitle: rgb{246, 239, 232}, Sub: orange, Body: rgb{221, 210, 204}, Muted: rgb{180, 170, 165}, Frame: "left_bar"}
	case "color_nord":
		return cardStyle{BG: rgb{245, 247, 248}, Accent: navy, Title: navy, Sub: rgb{70, 85, 100}, Body: rgb{50, 65, 80}, Muted: rgb{100, 115, 130}, Frame: "navy_border"}
	case "color_studio":
		return cardStyle{BG: sand, Accent: ink, Title: ink, Sub: rgb{70, 75, 80}, Body: rgb{50, 55, 60}, Muted: rgb{110, 110, 110}, Frame: "blocks"}
	case "color_coral":
		h := coral
		return cardStyle{BG: paper, HeaderBG: &h, Accent: coral, Title: ink, HeaderTitle: rgb{255, 250, 248}, Sub: rgb{90, 60, 55}, Body: rgb{55, 45, 42}, Muted: rgb{130, 110, 105}, HeaderH: 25}
	case "color_moss":
		return cardStyle{BG: rgb{246, 248, 244}, Accent: moss, Title: rgb{30, 50, 38}, Sub: rgb{70, 90, 75}, Body: rgb{45, 60, 50}, Muted: rgb{110, 125, 115}, Frame: "left_bar"}
	case "color_slate":
		return cardStyle{BG: rgb{247, 250, 252}, Accent: slate, Title: navy, Sub: rgb{71, 92, 112}, Body: rgb{66, 82, 97}, Muted: rgb{107, 122, 138}, Frame: "soft_grid"}
	case "color_sunset":
		h := sunset
		return cardStyle{BG: rgb{252, 246, 238}, HeaderBG: &h, Accent: sunset, Title: ink, HeaderTitle: rgb{40, 25, 15}, Sub: rgb{120, 80, 50}, Body: rgb{60, 45, 35}, Muted: rgb{140, 120, 100}, HeaderH: 24}
	case "color_paper":
		return cardStyle{BG: paper, Accent: lime, Title: ink, Sub: rgb{70, 80, 85}, Body: rgb{50, 55, 60}, Muted: rgb{120, 120, 120}, Frame: "horizon"}
	case "color_clean":
		navyDeep := rgb{0, 48, 73}
		return cardStyle{BG: rgb{255, 255, 255}, Accent: navyDeep, Title: navyDeep, Sub: rgb{30, 40, 50}, Body: rgb{40, 50, 60}, Muted: rgb{110, 118, 128}, Frame: "clean"}
	case "color_executive":
		gold := rgb{197, 160, 89}
		return cardStyle{Dark: true, BG: rgb{10, 19, 33}, Accent: gold, Title: gold, HeaderTitle: gold, Sub: rgb{240, 235, 220}, Body: rgb{230, 225, 210}, Muted: rgb{160, 150, 130}, Frame: "executive"}
	case "color_factsheet":
		teal := rgb{23, 116, 132}
		headerNavy := rgb{27, 43, 58}
		return cardStyle{BG: rgb{255, 255, 255}, Accent: teal, Title: headerNavy, Sub: rgb{40, 55, 70}, Body: rgb{45, 55, 65}, Muted: rgb{100, 110, 120}, HeaderBG: &headerNavy, HeaderTitle: rgb{255, 255, 255}, HeaderH: 36, Frame: "factsheet"}
	case "color_sidebar":
		cream := rgb{245, 240, 232}
		terra := rgb{196, 110, 72}
		return cardStyle{BG: cream, Accent: terra, Title: rgb{20, 35, 55}, Sub: rgb{30, 45, 65}, Body: rgb{40, 50, 60}, Muted: rgb{120, 115, 110}, Frame: "sidebar"}
	case "color_urban":
		return cardStyle{Dark: true, BG: rgb{28, 18, 48}, Accent: rgb{255, 220, 40}, Title: rgb{10, 10, 12}, HeaderTitle: rgb{10, 10, 12}, Sub: rgb{250, 250, 255}, Body: rgb{240, 240, 250}, Muted: rgb{200, 190, 220}, Frame: "urban"}
	default: // color_editorial
		return cardStyle{BG: paper, HeaderBG: &ink, Accent: lime, Title: ink, HeaderTitle: rgb{243, 240, 233}, Sub: rgb{64, 77, 89}, Body: rgb{61, 71, 82}, Muted: rgb{97, 107, 117}, HeaderH: 26}
	}
}

func setRGBFill(pdf *gofpdf.Fpdf, c rgb) { pdf.SetFillColor(c.R, c.G, c.B) }
func setRGBDraw(pdf *gofpdf.Fpdf, c rgb) { pdf.SetDrawColor(c.R, c.G, c.B) }
func setRGBText(pdf *gofpdf.Fpdf, c rgb) { pdf.SetTextColor(c.R, c.G, c.B) }

func drawCard(pdf *gofpdf.Fpdf, c CardInput, x, y, w, h float64) {
	if strings.TrimSpace(c.Degree) == "" {
		c.Degree = "Dipl.Betriebswirt (FH)"
	}
	if isGeminiDesign(c.TemplateID) {
		drawGeminiCard(pdf, c, x, y, w, h)
		return
	}
	st := styleFor(c.TemplateID, c.Mode)
	isBW := c.Mode == "bw" || strings.HasPrefix(c.TemplateID, "bw_")
	isBiz := c.PrintSize == "business"
	hasPhoto := c.ShowPhoto && c.PhotoPath != ""
	if hasPhoto {
		if _, err := os.Stat(c.PhotoPath); err != nil {
			hasPhoto = false
		}
	}

	pad := 6.0
	if isBiz {
		pad = 4.5
	} else if c.PrintSize == "a5" && w > 120 {
		pad = 8.0
	}

	setRGBFill(pdf, st.BG)
	pdf.Rect(x, y, w, h, "F")

	switch st.Frame {
	case "double":
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(0.6)
		pdf.Rect(x+1.5, y+1.5, w-3, h-3, "D")
		pdf.SetLineWidth(0.25)
		pdf.Rect(x+3, y+3, w-6, h-6, "D")
	case "navy_border":
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(0.8)
		pdf.Rect(x+1.2, y+1.2, w-2.4, h-2.4, "D")
	case "soft_grid":
		g := pad + 1.5
		guide := rgb{224, 227, 230}
		setRGBFill(pdf, guide)
		pdf.Rect(x+g, y+h*0.42, w-g*2, 0.55, "F")
		pdf.Rect(x+w*0.62, y+g, 0.55, h-g*2, "F")
		barW := w * 0.28
		if barW > 72 {
			barW = 72
		}
		setRGBFill(pdf, st.Accent)
		pdf.Rect(x+g, y+h-g-2.0, barW, 2.0, "F")
	case "blocks":
		setRGBFill(pdf, rgb{st.Accent.R, st.Accent.G, st.Accent.B})
		if !st.Dark && st.Accent.R > 200 {
			pdf.SetFillColor(235, 235, 235)
		}
		pdf.Rect(x+pad, y+h*0.42, w-2*pad, 0.4, "F")
	}

	if st.Frame == "left_bar" {
		setRGBFill(pdf, st.Accent)
		pdf.Rect(x, y, 3.2, h, "F")
		pad = 7.5
		if isBiz {
			pad = 5.5
		}
	}

	headerH := st.HeaderH
	if isBiz && headerH > 0 {
		headerH = 15.5
	}
	if st.HeaderBG != nil && headerH > 0 {
		setRGBFill(pdf, *st.HeaderBG)
		pdf.Rect(x, y, w, headerH, "F")
		if st.Accent != *st.HeaderBG {
			setRGBFill(pdf, st.Accent)
			pdf.Rect(x, y+headerH-1.2, w, 1.2, "F")
		}
	}

	// Photo in header for color_signal ("Lime-Kopf, Porträt im Balken")
	signalHeaderPhoto := hasPhoto && c.TemplateID == "color_signal" && headerH > 0
	// Small portrait above title for bw_type ("Großer Titel, kleines Porträt darüber")
	typeTopPhoto := hasPhoto && c.TemplateID == "bw_type"

	// Bottom sizes for QR & photo
	qrSize := 26.0
	if isBiz {
		qrSize = 18.0
	} else if c.PrintSize == "a5" && w > 120 {
		qrSize = 31.0
	}
	ph := 22.0
	if isBiz {
		ph = 15.5
	} else if c.PrintSize == "a5" && w > 120 {
		ph = 27.0
	}

	textTop := y + pad
	headerTextW := w - 2*pad

	if signalHeaderPhoto {
		phSig := headerH - 4.5
		if phSig < 10 {
			phSig = 10
		}
		px := x + w - pad - phSig
		py := y + (headerH-phSig)/2
		setRGBDraw(pdf, st.BG)
		pdf.SetLineWidth(0.5)
		pdf.Rect(px-0.4, py-0.4, phSig+0.8, phSig+0.8, "D")
		placePhoto(pdf, c.PhotoPath, px, py, phSig, phSig, false)
		headerTextW = w - 2*pad - phSig - 3.5
	}

	if typeTopPhoto {
		phTop := 14.0
		if isBiz {
			phTop = 9.5
		}
		placeRoundPhoto(pdf, c.PhotoPath, x+pad+phTop/2, textTop+phTop/2, phTop/2, true, nil, 0, nil, 0, &st.Accent)
		textTop += phTop + 2.5
	}

	if headerH > 0 {
		setRGBText(pdf, st.HeaderTitle)
		topY := y + 3.5
		fontSz := 11.0
		lineH := 4.5
		degSz := 7.4
		degH := 3.2
		if isBiz {
			topY = y + 2.4
			fontSz = 9.5
			lineH = 3.9
			degSz = 6.6
			degH = 2.9
		}
		pdf.SetXY(x+pad, topY)
		pdf.SetFont("Helvetica", "B", fontSz)
		pdf.MultiCell(headerTextW, lineH, pdfText(c.Name), "", "L", false)
		if c.Degree != "" {
			pdf.SetXY(x+pad, pdf.GetY()+0.3)
			pdf.SetFont("Helvetica", "", degSz)
			pdf.MultiCell(headerTextW, degH, pdfText(c.Degree), "", "L", false)
		}
		textTop = y + headerH + 2.5
	} else {
		setRGBText(pdf, st.Title)
		pdf.SetXY(x+pad, textTop)
		titleSize := 12.0
		lineH := 4.8
		if c.TemplateID == "bw_type" || c.TemplateID == "bw_ink" {
			titleSize = 14.5
		}
		if isBiz {
			titleSize -= 2.0
			lineH = 4.1
		}
		pdf.SetFont("Helvetica", "B", titleSize)
		pdf.MultiCell(w-2*pad, lineH, pdfText(c.Name), "", "L", false)
		textTop = pdf.GetY() + 0.3
		if c.Degree != "" {
			setRGBText(pdf, st.Muted)
			degSz := 7.3
			degH := 3.2
			if isBiz {
				degSz = 6.6
				degH = 2.9
			}
			pdf.SetXY(x+pad, textTop)
			pdf.SetFont("Helvetica", "", degSz)
			pdf.MultiCell(w-2*pad, degH, pdfText(c.Degree), "", "L", false)
			textTop = pdf.GetY() + 1.2
		}
	}

	if st.Frame == "horizon" {
		setRGBDraw(pdf, st.Accent)
		pdf.SetLineWidth(0.45)
		hy := textTop + 0.4
		pdf.Line(x+pad, hy, x+w-pad, hy)
		textTop = hy + 2.2
	}

	if st.Frame == "accent_rule" {
		setRGBFill(pdf, st.Accent)
		pdf.Rect(x+pad, textTop, 14, 1.0, "F")
		textTop += 2.2
	}

	// Reserve bottom zone for QR (right) and optional bottom-left photo
	bottomOccupiedH := qrSize
	if hasPhoto && !signalHeaderPhoto && !typeTopPhoto && ph > bottomOccupiedH {
		bottomOccupiedH = ph
	}
	bottomLimit := y + h - pad - bottomOccupiedH - 2.5

	contentW := w - 2*pad
	if c.Headline != "" && textTop < bottomLimit-3 {
		setRGBText(pdf, st.Sub)
		pdf.SetXY(x+pad, textTop)
		pdf.SetFont("Helvetica", "B", 8.2)
		pdf.MultiCell(contentW, 3.6, pdfText(c.Headline), "", "L", false)
		textTop = pdf.GetY() + 1.2
	}
	if !isBiz && c.MiniBio != "" && textTop < bottomLimit-6 {
		setRGBText(pdf, st.Body)
		pdf.SetXY(x+pad, textTop)
		pdf.SetFont("Helvetica", "", 7.3)
		pdf.MultiCell(contentW, 3.3, pdfText(trimRunes(c.MiniBio, 240)), "", "L", false)
		textTop = pdf.GetY() + 1.5
	}
	for _, f := range c.Facts {
		if textTop >= bottomLimit-2.5 {
			break
		}
		setRGBText(pdf, st.Body)
		pdf.SetXY(x+pad, textTop)
		pdf.SetFont("Helvetica", "", 6.9)
		pdf.MultiCell(contentW, 3.1, pdfText("• "+f), "", "L", false)
		textTop = pdf.GetY() + 0.3
	}

	qx := x + w - pad - qrSize
	qy := y + h - pad - qrSize
	placeSquareQR(pdf, c.QRPNGPath, qx, qy, qrSize, st.Dark)

	if hasPhoto && !signalHeaderPhoto && !typeTopPhoto {
		px := x + pad
		if c.TemplateID == "bw_rule" {
			px = x + 3.2
		}
		py := y + h - pad - ph

		switch c.TemplateID {
		case "bw_minimal":
			placeRoundPhoto(pdf, c.PhotoPath, px+ph/2, py+ph/2, ph/2, true, nil, 0, nil, 0, &st.Accent)
		case "color_editorial":
			ring := st.Accent
			gap := st.BG
			placeRoundPhoto(pdf, c.PhotoPath, px+ph/2, py+ph/2, ph/2-0.8, false, &ring, 1.1, &gap, 0.45, nil)
		case "color_studio":
			// Polaroid card look
			setRGBFill(pdf, rgb{255, 255, 255})
			setRGBDraw(pdf, rgb{200, 196, 188})
			pdf.SetLineWidth(0.25)
			pdf.Rect(px-1.0, py-1.0, ph+2.0, ph+3.6, "FD")
			placePhoto(pdf, c.PhotoPath, px, py, ph, ph, false)
		default:
			needPhotoFrame := c.TemplateID == "bw_frame" || c.TemplateID == "bw_grid" ||
				c.TemplateID == "color_slate" || c.TemplateID == "color_moss" ||
				(strings.HasPrefix(c.TemplateID, "color_") && c.TemplateID != "color_editorial")
			if needPhotoFrame {
				setRGBDraw(pdf, st.Accent)
				pdf.SetLineWidth(0.6)
				pdf.Rect(px-0.6, py-0.6, ph+1.2, ph+1.2, "D")
			}
			placePhoto(pdf, c.PhotoPath, px, py, ph, ph, isBW)
		}
	}

	// Subtle template marker placed safely between photo and QR (or bottom-left if no bottom photo)
	labelX := x + pad
	if hasPhoto && !signalHeaderPhoto && !typeTopPhoto {
		labelX = x + pad + ph + 3.0
	}
	labelW := qx - labelX - 2.0
	if labelW >= 14 {
		setRGBText(pdf, st.Muted)
		pdf.SetFont("Helvetica", "", 4.8)
		pdf.SetXY(labelX, y+h-pad-2.6)
		pdf.Cell(labelW, 2.6, pdfText(TemplateLabel(c.TemplateID)))
	}
}

func trimRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}
