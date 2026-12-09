package pdf

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/qrstyle"
)

func createTestPortrait(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(40 + (x*180)/w),
				G: uint8(80 + (y*120)/h),
				B: 160,
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateAllTemplates(t *testing.T) {
	dir := t.TempDir()
	photo := filepath.Join(dir, "portrait.jpg")
	qr := filepath.Join(dir, "qr.png")
	createTestPortrait(t, photo, 320, 480) // Non-square portrait to test center-crop
	if err := qrstyle.WritePNG(qr, "https://bewerbung.example.de/q/abc1234567", 256); err != nil {
		t.Fatal(err)
	}

	for _, tmpl := range KurzinfoTemplates {
		for _, size := range []string{"a6", "business"} {
			out := filepath.Join(dir, tmpl.ID+"_"+size+".pdf")
			err := GenerateSeries(SeriesInput{
				Title:       "Test · " + tmpl.Label,
				OutPath:     out,
				PrintLayout: "single",
				Cards: []CardInput{{
					Name:       "Michael Wollgramm",
					Headline:   "Event- & Projektmanager | Organisation & Führung",
					Degree:     "Diplom-Betriebswirt (FH)",
					MiniBio:    "Event- und Projektmanager mit 20 Jahren Praxis: Konzeption, Budget und Durchführung – von Großformaten bis zum Betrieb.",
					Facts:      []string{"Geschäftsführer · Wollgramm & Wild GbR", "Diplom-Betriebswirt (FH)", "Eventmanagement", "Projektsteuerung"},
					Claim:      "Strategie entfaltet ihren Wert in der Umsetzung.",
					QRPNGPath:  qr,
					PhotoPath:  photo,
					CopyLabel:  "Test · Exemplar 1",
					PrintSize:  size,
					ShowPhoto:  true,
					Mode:       tmpl.Mode,
					TemplateID: tmpl.ID,
				}},
			})
			if err != nil {
				t.Fatalf("template %s (%s) failed: %v", tmpl.ID, size, err)
			}
			st, err := os.Stat(out)
			if err != nil || st.Size() < 500 {
				t.Fatalf("template %s (%s) produced invalid PDF: err=%v", tmpl.ID, size, err)
			}
		}
	}
	// Verify default Degree ("Dipl.Betriebswirt (FH)") renders cleanly across all templates when Degree is omitted.
	for _, tmpl := range KurzinfoTemplates {
		out := filepath.Join(dir, tmpl.ID+"_default_deg.pdf")
		err := GenerateSeries(SeriesInput{
			Title:       "Default Degree · " + tmpl.Label,
			OutPath:     out,
			PrintLayout: "single",
			Cards: []CardInput{{
				Name:       "Michael Wollgramm",
				Headline:   "Event- & Projektmanager",
				MiniBio:    "Event- und Projektmanager mit 20 Jahren Praxis.",
				Facts:      []string{"Geschäftsführer · Wollgramm & Wild GbR", "Eventmanagement"},
				QRPNGPath:  qr,
				PhotoPath:  photo,
				PrintSize:  "a6",
				ShowPhoto:  true,
				Mode:       tmpl.Mode,
				TemplateID: tmpl.ID,
			}},
		})
		if err != nil {
			t.Fatalf("default degree template %s failed: %v", tmpl.ID, err)
		}
	}
	// Verify A4 sheet multi-card layouts for business (10-up) and a5 (2-up).
	for _, tc := range []struct {
		size  string
		count int
	}{
		{"business", 11},
		{"a5", 3},
	} {
		cards := make([]CardInput, tc.count)
		for i := range cards {
			cards[i] = CardInput{
				Name: "Michael Wollgramm", Headline: "Event- & Projektmanager",
				MiniBio: "20 Jahre Praxis.", Facts: []string{"Eventmanagement"},
				QRPNGPath: qr, PhotoPath: photo, PrintSize: tc.size, ShowPhoto: true,
				Mode: "color", TemplateID: "color_editorial",
			}
		}
		out := filepath.Join(dir, "sheet_"+tc.size+".pdf")
		if err := GenerateSeries(SeriesInput{
			Title: "Sheet " + tc.size, OutPath: out, PrintLayout: "a4_sheet", Cards: cards,
		}); err != nil {
			t.Fatalf("a4_sheet %s failed: %v", tc.size, err)
		}
	}
}

func TestToCP1252(t *testing.T) {
	got := toCP1252("Führung · Großformat – • € → ✓")
	if got == "" || got[0] != 'F' {
		t.Fatalf("unexpected output: %q", got)
	}
	// Check UTF-8 'ü' (0xC3 0xBC) became single CP1252 byte 0xFC
	if got[1] != 0xFC {
		t.Fatalf("expected CP1252 ü (0xFC), got 0x%x", got[1])
	}
	if !strings.Contains(got, "->") || !strings.Contains(got, "+") {
		t.Fatalf("expected clean replacements for arrow/check, got %q", got)
	}
}
