package calendar

import (
	"time"

	"github.com/firdyridho/pleriva/backend/internal/modules/recurrence"
	"github.com/google/uuid"
)

type CalendarFilters struct {
	CategoryIDs   []string `json:"category_ids,omitempty"`
	SourceTypes   []string `json:"source_types,omitempty"`
	ActivityTypes []string `json:"activity_types,omitempty"`
	Statuses      []string `json:"statuses,omitempty"`
}

type CalendarItemDTO struct {
	ID           string     `json:"id"`
	SourceID     uuid.UUID  `json:"source_id"`
	SourceType   string     `json:"source_type"`
	ActivityType string     `json:"activity_type"`
	Title        string     `json:"title"`
	Subtitle     *string    `json:"subtitle,omitempty"`
	Description  *string    `json:"description,omitempty"`
	Location     *string    `json:"location,omitempty"`
	Date         string     `json:"date"`
	StartAt      *time.Time `json:"start_at,omitempty"`
	EndAt        *time.Time `json:"end_at,omitempty"`
	StartTime    *string    `json:"start_time,omitempty"`
	EndTime      *string    `json:"end_time,omitempty"`
	IsAllDay     bool       `json:"is_all_day"`
	Status       string     `json:"status"`
	CategoryID   *uuid.UUID `json:"category_id,omitempty"`
	CategoryName     *string    `json:"category_name,omitempty"`
	ColorHex         string     `json:"color_hex"`
	Href             string     `json:"href"`
	IsRecurring      bool       `json:"is_recurring,omitempty"`
	RecurrenceRuleID *uuid.UUID `json:"recurrence_rule_id,omitempty"`
	OccurrenceDate   *string    `json:"occurrence_date,omitempty"`
}

type CalendarPreferencesDTO struct {
	DefaultViewMobile  string          `json:"default_view_mobile"`
	DefaultViewDesktop string          `json:"default_view_desktop"`
	SavedFilters       CalendarFilters `json:"saved_filters"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type UpdateCalendarPreferencesRequest struct {
	DefaultViewMobile  *string          `json:"default_view_mobile"`
	DefaultViewDesktop *string          `json:"default_view_desktop"`
	SavedFilters       *CalendarFilters `json:"saved_filters"`
}

type PersonalEventDTO struct {
	ID               uuid.UUID  `json:"id"`
	CategoryID       *uuid.UUID `json:"category_id"`
	CategoryName     *string    `json:"category_name"`
	CategoryColorHex *string    `json:"category_color_hex"`
	Title            string     `json:"title"`
	Description      *string    `json:"description"`
	Location         *string    `json:"location"`
	IsAllDay         bool       `json:"is_all_day"`
	EventDate        *string    `json:"event_date"`
	StartAt          *time.Time          `json:"start_at"`
	EndAt            *time.Time          `json:"end_at"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
	RecurrenceRule   *recurrence.RuleDTO `json:"recurrence_rule,omitempty"`
}

type CreatePersonalEventRequest struct {
	Title       string                `json:"title"`
	CategoryID  *uuid.UUID            `json:"category_id"`
	Description *string               `json:"description"`
	Location    *string               `json:"location"`
	IsAllDay    bool                  `json:"is_all_day"`
	EventDate   *string               `json:"event_date"`
	StartAt     *string               `json:"start_at"`
	EndAt       *string               `json:"end_at"`
	Recurrence  *recurrence.RuleInput `json:"recurrence"`
}

type UpdatePersonalEventRequest struct {
	Title      *string                              `json:"title"`
	CategoryID *uuid.UUID                           `json:"category_id"`
	ClearCat   bool                                 `json:"clear_category"`
	Description *string                             `json:"description"`
	Location   *string                              `json:"location"`
	IsAllDay   *bool                                `json:"is_all_day"`
	EventDate  *string                              `json:"event_date"`
	StartAt    *string                              `json:"start_at"`
	EndAt      *string                              `json:"end_at"`
	Recurrence recurrence.Optional[recurrence.RuleInput] `json:"recurrence"`
}
