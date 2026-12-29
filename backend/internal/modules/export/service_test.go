package export

import (
	"bytes"
	"strings"
	"testing"
)

func TestValidScopesExactEight(t *testing.T) {
	expected := []string{
		"all",
		"tasks",
		"courses",
		"course_tasks",
		"org_tasks",
		"org_agendas",
		"weekly_routines",
		"habits",
	}
	if len(ValidScopes) != 8 {
		t.Fatalf("expected 8 valid scopes, got %d", len(ValidScopes))
	}
	for _, s := range expected {
		if !IsValidScope(s) {
			t.Fatalf("expected scope %q to be valid", s)
		}
	}
	if IsValidScope("unknown_scope") {
		t.Fatalf("expected unknown scope to be rejected")
	}
}

func TestRenderCSVHasUTF8BOMAndEightColumns(t *testing.T) {
	data, err := RenderCSV([]CSVRow{
		{
			Kategori:     "Kuliah",
			Judul:        "Makalah Basis Data",
			Sumber:       "Kuliah: Basis Data Lanjut",
			HariDeadline: "2026-12-30",
			Jam:          "23:59",
			TempatRuang:  "https://spada.kampus.ac.id",
			Status:       "todo",
			Keterangan:   "Prioritas: high",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error rendering CSV: %v", err)
	}

	bom := []byte{0xEF, 0xBB, 0xBF}
	if !bytes.HasPrefix(data, bom) {
		t.Fatalf("expected CSV output to start with UTF-8 BOM EF BB BF")
	}

	withoutBOM := string(bytes.TrimPrefix(data, bom))
	lines := strings.Split(strings.TrimSpace(withoutBOM), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 CSV lines (header + 1 row), got %d", len(lines))
	}

	expectedHeader := "Kategori,Judul,Sumber,Hari / Deadline,Jam,Tempat / Ruang,Status,Keterangan"
	if strings.TrimSpace(lines[0]) != expectedHeader {
		t.Fatalf("expected header %q, got %q", expectedHeader, lines[0])
	}
}
