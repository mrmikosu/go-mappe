package mappe

import (
	"encoding/json"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

var SectionIDs = []string{"header", "photo", "bio", "skills", "career", "references", "video", "documents", "contact"}

var SectionLabels = map[string]string{
	"header": "Kopf", "photo": "Foto", "bio": "Profil", "skills": "Kompetenzen",
	"career": "Werdegang", "references": "Referenzen", "video": "Video",
	"documents": "Dokumente", "contact": "Kontakt",
}

var TemplateLabels = map[string]string{
	"classic": "Editorial", "modern": "Studio", "dark": "Signal",
	"folio": "Folio", "stage": "Stage", "nord": "Nord", "mono": "Mono",
}

var TemplateHints = map[string]string{
	"classic": "Editorial-Papier mit Ink-Hero, Zeitleiste & Lime-Akzent",
	"modern":  "Kompetenz-Karten auf Sandton im klaren 2-Spalten-Raster",
	"dark":    "Dunkles Portfolio mit Signal-Akzenten",
	"folio":   "Split-Layout: sticky Sidebar + scrollbarer Inhalt",
	"stage":   "Warm-dunkel mit Orange-Spotlight & nummerierten Stationen",
	"nord":    "Hell, Navy, ruhiges skandinavisches Raster",
	"mono":    "Tech/Brutalist, Monospace, Lime auf Schwarz",
}

var TemplateOrder = []string{"classic", "modern", "dark", "folio", "stage", "nord", "mono"}

func ParseSections(raw string) []models.PublishSection {
	if raw == "" {
		raw = models.DefaultSectionsJSON
	}
	var parsed []models.PublishSection
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil || len(parsed) == 0 {
		_ = json.Unmarshal([]byte(models.DefaultSectionsJSON), &parsed)
	}
	seen := map[string]bool{}
	var out []models.PublishSection
	for _, s := range parsed {
		if SectionLabels[s.ID] == "" || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		out = append(out, s)
	}
	for _, id := range SectionIDs {
		if !seen[id] {
			out = append(out, models.PublishSection{ID: id, Enabled: true})
		}
	}
	return out
}

func SectionsJSON(secs []models.PublishSection) string {
	b, _ := json.Marshal(secs)
	return string(b)
}

func On(secs []models.PublishSection, id string) bool {
	for _, s := range secs {
		if s.ID == id {
			return s.Enabled
		}
	}
	return false
}

func EnabledOrder(secs []models.PublishSection) []string {
	var out []string
	for _, s := range secs {
		if s.Enabled {
			out = append(out, s.ID)
		}
	}
	return out
}
