package routines

import "testing"

func TestValidateRoutineFields(t *testing.T) {
	t.Run("accepts minimal Hard Required routine fields with defaults", func(t *testing.T) {
		day, start, end, rType, hex, errs := ValidateRoutineFields(
			"Lari Pagi", "saturday", "06:00", "07:00", "", "",
		)
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if day != "saturday" || FormatPGTime(start) != "06:00" || FormatPGTime(end) != "07:00" || rType != "personal" || hex != "#5B2633" {
			t.Fatalf("unexpected defaults: day=%s type=%s hex=%s", day, rType, hex)
		}
	})

	t.Run("rejects end_time <= start_time and non-hex color", func(t *testing.T) {
		_, _, _, _, _, errs := ValidateRoutineFields(
			"Gym", "monday", "19:00", "18:00", "activity", "blue",
		)
		if len(errs) < 2 {
			t.Fatalf("expected 2 errors, got %+v", errs)
		}
	})
}
