package web

import (
	"encoding/csv"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteAnalyticsCSVEscapesFieldsAndFormulas(t *testing.T) {
	rr := httptest.NewRecorder()
	writeAnalyticsCSV(rr, "test.csv", [][]string{
		{"name", "note"},
		{"Muster; GmbH", "Zeile 1\nZeile 2"},
		{"=SUM(A1:A2)", "@mention"},
	})

	body := strings.TrimPrefix(rr.Body.String(), "\xEF\xBB\xBF")
	reader := csv.NewReader(strings.NewReader(body))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(rows) != 3 || rows[1][0] != "Muster; GmbH" || rows[1][1] != "Zeile 1\nZeile 2" {
		t.Fatalf("unexpected CSV rows: %#v", rows)
	}
	if rows[2][0] != "'=SUM(A1:A2)" || rows[2][1] != "'@mention" {
		t.Fatalf("formula cells were not neutralized: %#v", rows[2])
	}
	if _, err := reader.Read(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}
