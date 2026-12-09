package web

import "testing"

func TestParseJobTextExtractsLabeledFields(t *testing.T) {
	job := ParseJobText("Arbeitgeber: Muster GmbH\nPosition: Projektmanager\nOrt: Berlin\nGehalt: 55.000 €\nFrist: 31.12.2026\nAufgaben...", "https://example.test/jobs/1")
	if job.Company != "Muster GmbH" || job.Position != "Projektmanager" || job.Location != "Berlin" || job.Salary == "" || job.Deadline != "31.12.2026" {
		t.Fatalf("unexpected parsed job: %#v", job)
	}
	if job.URL == "" || job.Text == "" {
		t.Fatalf("source data was not retained: %#v", job)
	}
}

func TestParseJobTextUsesFallbackAndRejectsInvalidURL(t *testing.T) {
	job := ParseJobText("Muster AG\nAssistenz der Leitung\nWeitere Angaben", "not-a-url")
	if job.Company != "Muster AG" || job.Position != "Assistenz der Leitung" || job.URL != "" {
		t.Fatalf("unexpected fallback parse: %#v", job)
	}
}
