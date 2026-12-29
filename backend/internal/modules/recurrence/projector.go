package recurrence

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

const maxProjectionIterations int64 = 50000

type RuleSpec struct {
	ID             uuid.UUID
	Frequency      string
	IntervalCount  int64
	Weekdays       []string
	DayOfMonth     *int16
	EndType        string
	UntilDate      *time.Time
	MaxOccurrences *int64
}

type ProjectedOccurrence struct {
	OccurrenceDate  string
	EffectiveDate   string
	ExceptionType   string
	OverrideTitle   *string
	OverrideStartAt *time.Time
	OverrideEndAt   *time.Time
	OverrideStatus  *string
	Notes           *string
}

func RuleSpecFromModel(r sqlc.RecurrenceRule, loc *time.Location) RuleSpec {
	var weekdays []string
	if len(r.Weekdays) > 0 {
		_ = json.Unmarshal(r.Weekdays, &weekdays)
	}
	var until *time.Time
	if r.UntilDate.Valid {
		t := time.Date(r.UntilDate.Time.Year(), r.UntilDate.Time.Month(), r.UntilDate.Time.Day(), 0, 0, 0, 0, loc)
		until = &t
	}
	var maxOcc *int64
	if r.MaxOccurrences != nil {
		v := int64(*r.MaxOccurrences)
		maxOcc = &v
	}
	interval := int64(r.IntervalCount)
	if interval < 1 {
		interval = 1
	}
	return RuleSpec{
		ID:             r.ID,
		Frequency:      r.Frequency,
		IntervalCount:  interval,
		Weekdays:       weekdays,
		DayOfMonth:     r.DayOfMonth,
		EndType:        r.EndType,
		UntilDate:      until,
		MaxOccurrences: maxOcc,
	}
}

func dateOnly(t time.Time, loc *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func utcDayNumber(t time.Time) int64 {
	u := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return u.Unix() / 86400
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func weekdayNameLower(t time.Time) string {
	switch t.Weekday() {
	case time.Monday:
		return "monday"
	case time.Tuesday:
		return "tuesday"
	case time.Wednesday:
		return "wednesday"
	case time.Thursday:
		return "thursday"
	case time.Friday:
		return "friday"
	case time.Saturday:
		return "saturday"
	default:
		return "sunday"
	}
}

func weekdayOffsetMonday(t time.Time) int {
	return (int(t.Weekday()) + 6) % 7 // Monday=0 .. Sunday=6
}

// ProjectOccurrences expands a recurrence rule into [windowStart, windowEnd] using explicit int64 and time.Time math.
func ProjectOccurrences(
	anchorRaw time.Time,
	windowStartRaw time.Time,
	windowEndRaw time.Time,
	rule RuleSpec,
	exceptions []sqlc.RecurrenceException,
	loc *time.Location,
) []ProjectedOccurrence {
	anchor := dateOnly(anchorRaw, loc)
	wStart := dateOnly(windowStartRaw, loc)
	wEnd := dateOnly(windowEndRaw, loc)

	if wEnd.Before(anchor) {
		return nil
	}

	interval := rule.IntervalCount
	if interval < 1 {
		interval = 1
	}

	var untilBound *time.Time
	if rule.EndType == "until_date" && rule.UntilDate != nil {
		u := dateOnly(*rule.UntilDate, loc)
		untilBound = &u
		if u.Before(anchor) || u.Before(wStart) {
			return nil
		}
	}

	excByDate := make(map[string]sqlc.RecurrenceException, len(exceptions))
	for _, ex := range exceptions {
		if ex.OccurrenceDate.Valid {
			excByDate[ex.OccurrenceDate.Time.Format("2006-01-02")] = ex
		}
	}

	out := make([]ProjectedOccurrence, 0, 16)
	seenEffective := make(map[string]struct{}, 16)

	emitCandidate := func(candidate time.Time) {
		occStr := candidate.Format("2006-01-02")
		effDate := candidate
		var exType string
		var ovTitle, ovStatus, ovNotes *string
		var ovStart, ovEnd *time.Time

		if ex, hasEx := excByDate[occStr]; hasEx {
			if ex.ExceptionType == "skipped" {
				return
			}
			exType = ex.ExceptionType
			ovTitle = ex.OverrideTitle
			ovStatus = ex.OverrideStatus
			ovNotes = ex.Notes
			ovStart = ex.OverrideStartAt
			ovEnd = ex.OverrideEndAt
			if ex.OverrideDate.Valid {
				effDate = dateOnly(ex.OverrideDate.Time, loc)
			} else if ex.OverrideStartAt != nil {
				effDate = dateOnly(ex.OverrideStartAt.In(loc), loc)
			}
		}

		if effDate.Before(wStart) || effDate.After(wEnd) {
			return
		}
		effStr := effDate.Format("2006-01-02")
		seenEffective[occStr] = struct{}{}
		out = append(out, ProjectedOccurrence{
			OccurrenceDate:  occStr,
			EffectiveDate:   effStr,
			ExceptionType:   exType,
			OverrideTitle:   ovTitle,
			OverrideStartAt: ovStart,
			OverrideEndAt:   ovEnd,
			OverrideStatus:  ovStatus,
			Notes:           ovNotes,
		})
	}

	hasCountLimit := rule.EndType == "count" && rule.MaxOccurrences != nil
	var maxOcc int64
	if hasCountLimit {
		maxOcc = *rule.MaxOccurrences
		if maxOcc <= 0 {
			return nil
		}
	}

	switch rule.Frequency {
	case "daily":
		var k int64
		if !hasCountLimit && wStart.After(anchor) {
			diff := utcDayNumber(wStart) - utcDayNumber(anchor)
			if diff > interval {
				k = (diff / interval) - 1
			}
		}
		var steps int64
		for steps < maxProjectionIterations {
			steps++
			occNum := k + 1
			if hasCountLimit && occNum > maxOcc {
				break
			}
			candidate := anchor.AddDate(0, 0, int(k*interval))
			if untilBound != nil && candidate.After(*untilBound) {
				break
			}
			if candidate.After(wEnd) {
				break
			}
			emitCandidate(candidate)
			k++
		}

	case "weekly":
		wdSet := make(map[string]bool, len(rule.Weekdays))
		for _, w := range rule.Weekdays {
			clean := strings.ToLower(strings.TrimSpace(w))
			if clean != "" {
				wdSet[clean] = true
			}
		}
		if len(wdSet) == 0 {
			wdSet[weekdayNameLower(anchor)] = true
		}

		anchorWeekMon := anchor.AddDate(0, 0, -weekdayOffsetMonday(anchor))
		var weekIdx int64
		if !hasCountLimit && wStart.After(anchorWeekMon) {
			wStartMon := wStart.AddDate(0, 0, -weekdayOffsetMonday(wStart))
			weekDiff := (utcDayNumber(wStartMon) - utcDayNumber(anchorWeekMon)) / 7
			if weekDiff > interval {
				weekIdx = (weekDiff / interval) * interval
				if weekIdx > interval {
					weekIdx -= interval
				}
			}
		}

		var occNum int64
		var steps int64
		for steps < maxProjectionIterations {
			weekMonday := anchorWeekMon.AddDate(0, 0, int(weekIdx*7))
			if untilBound != nil && weekMonday.After(*untilBound) {
				break
			}
			if weekMonday.After(wEnd) {
				break
			}
			if weekIdx%interval == 0 {
				for dayOff := 0; dayOff < 7; dayOff++ {
					steps++
					candidate := weekMonday.AddDate(0, 0, dayOff)
					if candidate.Before(anchor) {
						continue
					}
					if !wdSet[weekdayNameLower(candidate)] {
						continue
					}
					if untilBound != nil && candidate.After(*untilBound) {
						weekIdx = maxProjectionIterations
						break
					}
					occNum++
					if hasCountLimit && occNum > maxOcc {
						weekIdx = maxProjectionIterations
						break
					}
					if candidate.After(wEnd) {
						weekIdx = maxProjectionIterations
						break
					}
					emitCandidate(candidate)
				}
			}
			weekIdx += interval
		}

	case "monthly":
		targetDay := anchor.Day()
		if rule.DayOfMonth != nil && *rule.DayOfMonth >= 1 && *rule.DayOfMonth <= 31 {
			targetDay = int(*rule.DayOfMonth)
		}

		anchorTotalMonths := int64(anchor.Year())*12 + int64(anchor.Month()-1)
		var mStep int64
		if !hasCountLimit && wStart.After(anchor) {
			wStartMonths := int64(wStart.Year())*12 + int64(wStart.Month()-1)
			mDiff := wStartMonths - anchorTotalMonths
			if mDiff > interval {
				mStep = (mDiff / interval) - 1
			}
		}

		var occNum int64
		var steps int64
		for steps < maxProjectionIterations {
			steps++
			totalM := anchorTotalMonths + mStep*interval
			yr := int(totalM / 12)
			mo := time.Month(totalM%12 + 1)
			dim := daysInMonth(yr, mo)
			day := targetDay
			if day > dim {
				day = dim
			}
			candidate := time.Date(yr, mo, day, 0, 0, 0, 0, loc)
			mStep++
			if candidate.Before(anchor) {
				continue
			}
			if untilBound != nil && candidate.After(*untilBound) {
				break
			}
			occNum++
			if hasCountLimit && occNum > maxOcc {
				break
			}
			if candidate.After(wEnd) {
				break
			}
			emitCandidate(candidate)
		}
	}

	// Include any modified occurrence whose original slot fell slightly outside [wStart, wEnd]
	// but whose override_date moved inside [wStart, wEnd].
	for occStr, ex := range excByDate {
		if ex.ExceptionType == "skipped" {
			continue
		}
		if _, already := seenEffective[occStr]; already {
			continue
		}
		var effDate time.Time
		if ex.OverrideDate.Valid {
			effDate = dateOnly(ex.OverrideDate.Time, loc)
		} else if ex.OverrideStartAt != nil {
			effDate = dateOnly(ex.OverrideStartAt.In(loc), loc)
		} else {
			continue
		}
		if effDate.Before(wStart) || effDate.After(wEnd) {
			continue
		}
		if ex.OccurrenceDate.Valid && dateOnly(ex.OccurrenceDate.Time, loc).Before(anchor) {
			continue
		}
		out = append(out, ProjectedOccurrence{
			OccurrenceDate:  occStr,
			EffectiveDate:   effDate.Format("2006-01-02"),
			ExceptionType:   ex.ExceptionType,
			OverrideTitle:   ex.OverrideTitle,
			OverrideStartAt: ex.OverrideStartAt,
			OverrideEndAt:   ex.OverrideEndAt,
			OverrideStatus:  ex.OverrideStatus,
			Notes:           ex.Notes,
		})
	}

	return out
}
