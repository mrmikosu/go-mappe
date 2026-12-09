package pdf

import (
	"bytes"
	"io"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/phpdave11/gofpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type CoverLetter struct {
	SenderName    string
	SenderAddress string
	SenderContact string
	Recipient     string
	Date          string
	Subject       string
	Body          string
}

func RenderCoverLetter(letter CoverLetter) ([]byte, error) {
	doc := gofpdf.New("P", "mm", "A4", "")
	doc.SetMargins(25, 23, 25)
	doc.SetAutoPageBreak(true, 23)
	doc.SetTitle(letter.Subject, true)
	doc.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	doc.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
	doc.AddPage()

	write := func(style string, size, height float64, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		doc.SetFont("Go", style, size)
		value = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(value)
		doc.MultiCell(0, height, value, "", "L", false)
	}

	doc.SetTextColor(25, 35, 48)
	write("B", 15, 7, letter.SenderName)
	write("", 10, 5, letter.SenderAddress)
	write("", 10, 5, letter.SenderContact)
	doc.Ln(8)
	doc.SetDrawColor(177, 185, 196)
	doc.Line(25, doc.GetY(), 185, doc.GetY())
	doc.Ln(8)
	write("", 11, 5.5, letter.Recipient)
	doc.SetFont("Go", "", 10)
	doc.CellFormat(0, 7, letter.Date, "", 1, "R", false, 0, "")
	doc.Ln(4)
	write("B", 13, 6.5, letter.Subject)
	doc.Ln(5)
	write("", 11, 5.8, letter.Body)

	var out bytes.Buffer
	err := doc.Output(&out)
	return out.Bytes(), err
}

func init() {
	// Use built-in settings so PDF generation needs no host configuration.
	api.DisableConfigDir()
}

func MergeApplicationPDFs(files []io.ReadSeeker, out io.Writer) error {
	config := model.NewDefaultConfiguration()
	config.Offline = true
	return api.MergeRaw(files, out, false, config)
}
