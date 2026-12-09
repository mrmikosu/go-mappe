package mappe_test

import (
	"os"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/mappe"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestRenderAllTemplates(t *testing.T) {
	snap := models.MappeSnapshot{
		Template: "classic",
		FirstName: "Michael", LastName: "Wollgramm",
		Headline: "Produkt & Betrieb", ClaimQuote: "Klarheit schafft Tempo.",
		ShortBio: "Erste Zeile Lead.\n\nZweiter Absatz Body.",
		Email: "m@example.com", Phone: "+49 170 000", City: "Berlin",
		Street: "Musterstr. 1", PostalCode: "10115", Country: "DE",
		Skills: []string{"Produkt", "Betrieb", "Events"},
		HasPhoto: true, HasVideo: true, VideoCRT: true,
		Sections: mappe.ParseSections(models.DefaultSectionsJSON),
		Careers: []models.CareerEntry{
			{Kind: "job", Title: "Geschäftsführer", Org: "Wollgramm & Wild", StartDate: "2020-01", EndDate: "", Description: "Aufbau.", Featured: true},
			{Kind: "education", Title: "B.A.", Org: "Uni", StartDate: "2012-10", EndDate: "2016-07", IsHighestDegree: true},
		},
		References: []models.RefSnap{{ID: 1, Name: "Ada", Role: "CEO", URL: "https://example.com", HasLogo: true}},
		Documents:  []models.DocSnap{{ID: 1, Title: "Lebenslauf"}, {ID: 2, Title: "Zeugnis"}},
	}
	checks := map[string][]string{
		"classic": {"class=\"hero\"", "Editorial", "timeline-list"},
		"modern":  {"Studio", "skill-card", "cards"},
		"dark":    {"Signal", "section-no", "orb"},
		"folio":   {"class=\"shell\"", "Folio", "class=\"side\""},
		"stage":   {"Stage", "class=\"spot\"", "class=\"act "},
		"nord":    {"Nord", "grid-sec"},
		"mono":    {"Mono", "class=\"log\""},
	}
	for _, tmpl := range mappe.TemplateOrder {
		snap.Template = tmpl
		html, err := mappe.RenderWithOptions(snap, "tok123", "http://127.0.0.1:8080", false)
		if err != nil {
			t.Fatalf("%s: %v", tmpl, err)
		}
		for _, needle := range checks[tmpl] {
			if !strings.Contains(html, needle) {
				t.Errorf("%s missing %q", tmpl, needle)
			}
		}
		for _, crtNeedle := range []string{"data-crt-stage", "data-crt-ch", "crt-controls", "crt-standby"} {
			if !strings.Contains(html, crtNeedle) {
				t.Errorf("%s missing CRT element %q", tmpl, crtNeedle)
			}
		}
		_ = os.WriteFile("/tmp/mappe-"+tmpl+".html", []byte(html), 0o644)
		t.Logf("%s: %d bytes", tmpl, len(html))
	}

	prev := mappe.Render(snap, "preview", "http://127.0.0.1:8080")
	if !strings.Contains(prev, `src="/app/media/video"`) {
		t.Errorf("preview did not inject /app/media/video")
	}

	snap.VideoCRT = false
	plain, err := mappe.RenderWithOptions(snap, "tok123", "http://127.0.0.1:8080", false)
	if err != nil {
		t.Fatalf("plain video render: %v", err)
	}
	if strings.Contains(plain, "data-crt-stage") || !strings.Contains(plain, "<video controls") {
		t.Errorf("expected plain video tag when VideoCRT=false")
	}
}
