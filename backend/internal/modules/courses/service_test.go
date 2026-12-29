package courses

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestValidateCreateCourse(t *testing.T) {
	t.Run("accepts valid course with minimal Hard Required fields", func(t *testing.T) {
		start, end, _, errs := ValidateCreateCourse(CreateCourseRequest{
			Title:     "Algoritma & Struktur Data",
			DayOfWeek: "monday",
			StartTime: "08:00",
			EndTime:   "10:30",
		})
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if FormatPGTime(start) != "08:00" || FormatPGTime(end) != "10:30" {
			t.Fatalf("unexpected formatted times: %s - %s", FormatPGTime(start), FormatPGTime(end))
		}
	})

	t.Run("rejects end_time <= start_time and invalid day", func(t *testing.T) {
		_, _, _, errs := ValidateCreateCourse(CreateCourseRequest{
			Title:     "Basis Data",
			DayOfWeek: "funday",
			StartTime: "10:00",
			EndTime:   "09:00",
		})
		if len(errs) < 2 {
			t.Fatalf("expected at least 2 validation errors, got %+v", errs)
		}
	})

	t.Run("rejects invalid hex color", func(t *testing.T) {
		bad := "merah"
		_, _, _, errs := ValidateCreateCourse(CreateCourseRequest{
			Title:     "Jaringan Komputer",
			DayOfWeek: "tuesday",
			StartTime: "13:00",
			EndTime:   "15:00",
			ColorHex:  &bad,
		})
		if len(errs) == 0 {
			t.Fatalf("expected validation error for non-hex color")
		}
	})

	t.Run("FormatPGTime handles invalid time safely", func(t *testing.T) {
		if got := FormatPGTime(pgtype.Time{Valid: false}); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})
}
