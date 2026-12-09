package web

import (
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestMatchProfileToJobIsExplainable(t *testing.T) {
	p := &models.Profile{Headline: "Projektmanager", SkillsJSON: `["Eventmanagement","Budgetplanung"]`}
	got := MatchProfileToJob(p, nil, "Gesucht: Projektmanager mit Erfahrung in Eventmanagement")
	if got.Score == 0 || len(got.Matches) < 2 {
		t.Fatalf("expected matching terms, got %#v", got)
	}
}
