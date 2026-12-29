package calendar

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidatePersonalEventTiming(t *testing.T) {
	t.Run("all-day requires event_date and clears start/end timestamps", func(t *testing.T) {
		dateStr := "2026-12-29"
		pgDate, startAt, endAt, errs := ValidatePersonalEventTiming(true, &dateStr, nil, nil)
		if len(errs) != 0 {
			t.Fatalf("expected no validation errors, got %+v", errs)
		}
		if !pgDate.Valid || pgDate.Time.Format("2006-01-02") != "2026-12-29" {
			t.Fatalf("expected valid pgDate 2026-12-29, got %+v", pgDate)
		}
		if startAt != nil || endAt != nil {
			t.Fatalf("expected nil startAt/endAt for all-day event")
		}
	})

	t.Run("timed requires end_at strictly after start_at", func(t *testing.T) {
		s := "2026-12-29T10:00:00+07:00"
		e := "2026-12-29T09:00:00+07:00"
		_, _, _, errs := ValidatePersonalEventTiming(false, nil, &s, &e)
		if len(errs) == 0 {
			t.Fatalf("expected validation error when end_at <= start_at")
		}
	})
}

func TestFilterCalendarItemsORWithinGroupANDAcrossGroups(t *testing.T) {
	catKuliah := uuid.New()
	catPersonal := uuid.New()

	items := []CalendarItemDTO{
		{ID: "1", SourceType: "task", ActivityType: "work_session", Status: "planned", CategoryID: &catKuliah},
		{ID: "2", SourceType: "task", ActivityType: "deadline_marker", Status: "todo", CategoryID: &catPersonal},
		{ID: "3", SourceType: "academic", ActivityType: "class_session", Status: "planned", CategoryID: &catKuliah},
		{ID: "4", SourceType: "personal_event", ActivityType: "personal_event", Status: "planned", CategoryID: nil},
	}

	// Filter: category in [catKuliah, uncategorized] (OR) AND source_type in [task, personal_event] (OR)
	filtered := FilterCalendarItems(items, CalendarFilters{
		CategoryIDs: []string{catKuliah.String(), "uncategorized"},
		SourceTypes: []string{"task", "personal_event"},
	})

	if len(filtered) != 2 {
		t.Fatalf("expected 2 items matching (catKuliah|uncategorized) AND (task|personal_event), got %d (%+v)", len(filtered), filtered)
	}
	if filtered[0].ID != "1" || filtered[1].ID != "4" {
		t.Fatalf("unexpected item IDs: %s, %s", filtered[0].ID, filtered[1].ID)
	}
}
