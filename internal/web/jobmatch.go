package web

import (
	"sort"
	"strings"
	"unicode"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

var matchStopWords = map[string]bool{
	"der": true, "die": true, "das": true, "und": true, "oder": true, "für": true,
	"mit": true, "von": true, "bei": true, "auf": true, "eine": true, "einer": true,
	"einen": true, "als": true, "ist": true, "sind": true, "the": true, "and": true,
	"your": true, "you": true, "with": true, "for": true,
}

func matchWords(values ...string) map[string]bool {
	out := make(map[string]bool)
	for _, value := range values {
		var b strings.Builder
		for _, r := range strings.ToLower(value) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			} else {
				b.WriteByte(' ')
			}
		}
		for _, word := range strings.Fields(b.String()) {
			if len([]rune(word)) >= 3 && !matchStopWords[word] {
				out[word] = true
			}
		}
	}
	return out
}

// MatchProfileToJob compares profile vocabulary with a job text. It is
// intentionally explainable: the result contains the exact overlapping terms.
func MatchProfileToJob(p *models.Profile, careers []models.CareerEntry, jobText string) models.JobMatch {
	if p == nil {
		return models.JobMatch{}
	}
	var profileValues []string
	profileValues = append(profileValues, parseSkills(p.SkillsJSON)...)
	profileValues = append(profileValues, p.Headline, p.ShortBio)
	for _, career := range careers {
		profileValues = append(profileValues, career.Title, career.Org, career.Description)
	}
	profileWords := matchWords(profileValues...)
	jobWords := matchWords(jobText)
	var matches []string
	for word := range profileWords {
		if jobWords[word] {
			matches = append(matches, word)
		}
	}
	sort.Strings(matches)
	base := len(profileWords)
	if base > 10 {
		base = 10
	}
	score := 0
	if base > 0 {
		score = len(matches) * 100 / base
		if score > 100 {
			score = 100
		}
	}
	return models.JobMatch{Score: score, Matches: matches}
}
