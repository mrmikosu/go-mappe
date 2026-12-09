package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/qrstyle"
)

type seriesDesign struct {
	Style    qrstyle.Style
	Logo     string
	LogoPath string
}

func (s *Server) loadSeriesDesign(p *models.Profile, card *models.ShortCard) seriesDesign {
	if card != nil {
		var d seriesDesign
		if json.Unmarshal([]byte(card.ContentJSON), &d) == nil && d.Logo != "" {
			raw, _ := json.Marshal(d.Style)
			d.Style = qrstyle.Parse(string(raw))
			return d
		}
		logo := "none"
		if p.QRLogoPath != "" {
			logo = "upload"
		}
		return seriesDesign{qrstyle.Parse(p.QRStyleJSON), logo, p.QRLogoPath}
	}
	return seriesDesign{Style: qrstyle.Parse(""), Logo: "none"}
}

func (d seriesDesign) render(p *models.Profile, bw bool, abs func(string) string) (qrstyle.Style, string) {
	style := d.Style
	if bw {
		style.Foreground = "#000000"
		style.Background = "#ffffff"
		style.Gradient = ""
	}
	var rel string
	switch d.Logo {
	case "photo":
		rel = p.PhotoPath
		if profileLogoNeedsPNG(p) && d.LogoPath != "" {
			rel = d.LogoPath
		}
	case "upload":
		rel = d.LogoPath
	}
	if rel != "" {
		return style, abs(rel)
	}
	return style, ""
}

func (s *Server) readSeriesDesign(r *http.Request, p *models.Profile, d seriesDesign, dir string, preview bool) (seriesDesign, error) {
	if r.FormValue("series_design") != "1" {
		return d, nil
	}
	if r.FormValue("reset_design") == "1" {
		return seriesDesign{Style: qrstyle.Parse(""), Logo: "none"}, nil
	}
	gradient := ""
	if r.FormValue("qr_gradient") == "1" {
		gradient = r.FormValue("qr_gradient_end")
	}
	raw, _ := json.Marshal(qrstyle.Style{Foreground: r.FormValue("qr_fg"), Background: r.FormValue("qr_bg"), Gradient: gradient, Module: r.FormValue("qr_module"), Frame: r.FormValue("qr_frame"), Center: r.FormValue("qr_center")})
	d.Style = qrstyle.Parse(string(raw))
	prior := d.Logo
	d.Logo = r.FormValue("qr_logo_mode")
	field := "qr_logo"
	switch d.Logo {
	case "photo":
		if p.PhotoPath == "" {
			return d, fmt.Errorf("Bitte zuerst ein Profilfoto hochladen.")
		}
		if !profileLogoNeedsPNG(p) {
			d.LogoPath = ""
			return d, nil
		}
		field = "qr_profile_photo"
	case "upload":
	default:
		d.Logo = "none"
		d.LogoPath = ""
		return d, nil
	}
	if d.Logo != prior {
		d.LogoPath = ""
	}
	file, _, err := r.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		if d.LogoPath != "" || (preview && d.Logo == "upload") {
			return d, nil
		}
		return d, fmt.Errorf("Bitte eine Logo-Datei auswählen oder das Profilfoto neu laden.")
	}
	if err != nil {
		return d, err
	}
	defer file.Close()
	img, err := qrstyle.DecodeLogo(file)
	if err != nil {
		return d, fmt.Errorf("Logo als gültiges PNG-, JPG- oder GIF-Bild mit maximal 12 Megapixeln wählen.")
	}
	target := filepath.Join(dir, "logo.png")
	out, err := os.Create(target)
	if err != nil {
		return d, err
	}
	if err = errors.Join(png.Encode(out, qrstyle.LogoThumbnail(img)), out.Close()); err != nil {
		return d, err
	}
	d.LogoPath, err = s.Store.RelPath(target)
	return d, err
}

func profileLogoNeedsPNG(p *models.Profile) bool {
	return strings.EqualFold(filepath.Ext(p.PhotoPath), ".webp")
}
