package web

import (
	"net/url"
	"regexp"
	"strings"
)

// ImportedJob is the normalized result of the deterministic job-ad parser.
// The original text is retained so the user can verify every extracted field.
type ImportedJob struct {
	Company  string
	Position string
	Location string
	Salary   string
	Deadline string
	URL      string
	Text     string
}

var jobLabels = map[string]*regexp.Regexp{
	"company":  regexp.MustCompile(`(?i)^(?:arbeitgeber|firma|unternehmen|company)\s*[:\-]\s*(.+)$`),
	"position": regexp.MustCompile(`(?i)^(?:position|stelle|jobtitel|job title|rolle|role)\s*[:\-]\s*(.+)$`),
	"location": regexp.MustCompile(`(?i)^(?:ort|standort|arbeitsort|location)\s*[:\-]\s*(.+)$`),
	"salary":   regexp.MustCompile(`(?i)^(?:gehalt|vergütung|salary|pay)\s*[:\-]\s*(.+)$`),
	"deadline": regexp.MustCompile(`(?i)^(?:frist|bewerbungsfrist|deadline|apply before)\s*[:\-]\s*(.+)$`),
}

// ParseJobText extracts common labeled fields without network access or AI.
// Unknown lines remain part of Text and are never silently discarded.
func ParseJobText(raw, rawURL string) ImportedJob {
	job := ImportedJob{URL: strings.TrimSpace(rawURL), Text: strings.TrimSpace(raw)}
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var fallback []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		matched := false
		for key, pattern := range jobLabels {
			if m := pattern.FindStringSubmatch(line); len(m) == 2 {
				matched = true
				switch key {
				case "company":
					job.Company = strings.TrimSpace(m[1])
				case "position":
					job.Position = strings.TrimSpace(m[1])
				case "location":
					job.Location = strings.TrimSpace(m[1])
				case "salary":
					job.Salary = strings.TrimSpace(m[1])
				case "deadline":
					job.Deadline = strings.TrimSpace(m[1])
				}
				break
			}
		}
		if !matched {
			fallback = append(fallback, line)
		}
	}
	if job.Company == "" && len(fallback) > 0 {
		job.Company = fallback[0]
	}
	if job.Position == "" && len(fallback) > 1 {
		job.Position = fallback[1]
	}
	if job.URL != "" {
		if parsed, err := url.Parse(job.URL); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			job.URL = ""
		}
	}
	return job
}
