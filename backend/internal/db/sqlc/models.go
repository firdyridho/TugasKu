package sqlc

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	ID           uuid.UUID  `json:"id"`
	FullName     string     `json:"full_name"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"password_hash"`
	StudentID    *string    `json:"student_id"`
	Major        *string    `json:"major"`
	CohortYear   *int16     `json:"cohort_year"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

type UserPreference struct {
	UserID            uuid.UUID `json:"user_id"`
	Timezone          string    `json:"timezone"`
	Theme             string    `json:"theme"`
	WeekStart         string    `json:"week_start"`
	ShowAcademicSpace bool      `json:"show_academic_space"`
	ShowOrgSpace      bool      `json:"show_org_space"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type UserSession struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	TokenHash    string    `json:"token_hash"`
	IsRememberMe bool      `json:"is_remember_me"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type Category struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	Slug       *string    `json:"slug"`
	ColorHex   string     `json:"color_hex"`
	IsDefault  bool       `json:"is_default"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}

type Task struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	CourseID           uuid.NullUUID `json:"course_id"`
	OrgID              uuid.NullUUID `json:"org_id"`
	GoalID             uuid.NullUUID `json:"goal_id"`
	MilestoneID        uuid.NullUUID `json:"milestone_id"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	CompletedAt        *time.Time    `json:"completed_at"`
	ArchivedAt         *time.Time    `json:"archived_at"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	DeletedAt          *time.Time    `json:"deleted_at"`
}

type TaskWorkSession struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	UserID    uuid.UUID `json:"user_id"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Status    string    `json:"status"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TaskChecklistItem struct {
	ID          uuid.UUID `json:"id"`
	TaskID      uuid.UUID `json:"task_id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	Position    int32     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Course struct {
	ID         uuid.UUID   `json:"id"`
	UserID     uuid.UUID   `json:"user_id"`
	Title      string      `json:"title"`
	Lecturer   *string     `json:"lecturer"`
	DayOfWeek  string      `json:"day_of_week"`
	StartTime  pgtype.Time `json:"start_time"`
	EndTime    pgtype.Time `json:"end_time"`
	Room       *string     `json:"room"`
	ClassCode  *string     `json:"class_code"`
	Notes      *string     `json:"notes"`
	ColorHex   *string     `json:"color_hex"`
	ArchivedAt *time.Time  `json:"archived_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
	DeletedAt  *time.Time  `json:"deleted_at"`
}

type CourseExam struct {
	ID          uuid.UUID  `json:"id"`
	CourseID    uuid.UUID  `json:"course_id"`
	UserID      uuid.UUID  `json:"user_id"`
	ExamType    string     `json:"exam_type"`
	Title       string     `json:"title"`
	ExamAt      *time.Time `json:"exam_at"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

type Organisation struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	OrgType     string     `json:"org_type"`
	ArchivedAt  *time.Time `json:"archived_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

type OrgAgenda struct {
	ID          uuid.UUID   `json:"id"`
	OrgID       uuid.UUID   `json:"org_id"`
	UserID      uuid.UUID   `json:"user_id"`
	Title       string      `json:"title"`
	Description *string     `json:"description"`
	AgendaDate  pgtype.Date `json:"agenda_date"`
	StartTime   pgtype.Time `json:"start_time"`
	EndTime     pgtype.Time `json:"end_time"`
	Location    *string     `json:"location"`
	AgendaType  string      `json:"agenda_type"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	DeletedAt   *time.Time  `json:"deleted_at"`
}

type Upload struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CourseID         uuid.NullUUID `json:"course_id"`
	OrgID            uuid.NullUUID `json:"org_id"`
	TaskID           uuid.NullUUID `json:"task_id"`
	ExamID           uuid.NullUUID `json:"exam_id"`
	UploadType       string        `json:"upload_type"`
	Title            string        `json:"title"`
	OriginalFilename *string       `json:"original_filename"`
	StoragePath      *string       `json:"storage_path"`
	LinkUrl          *string       `json:"link_url"`
	Notes            *string       `json:"notes"`
	ExtraLinks       []byte        `json:"extra_links"`
	FileSize         int64         `json:"file_size"`
	MimeType         *string       `json:"mime_type"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
}

type OrgMaterial struct {
	ID           uuid.UUID     `json:"id"`
	OrgID        uuid.UUID     `json:"org_id"`
	UserID       uuid.UUID     `json:"user_id"`
	TaskID       uuid.NullUUID `json:"task_id"`
	UploadID     uuid.NullUUID `json:"upload_id"`
	Title        string        `json:"title"`
	MaterialType string        `json:"material_type"`
	MaterialDate pgtype.Date   `json:"material_date"`
	Content      *string       `json:"content"`
	LinkUrl      *string       `json:"link_url"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	DeletedAt    *time.Time    `json:"deleted_at"`
}

type StudyQuestion struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CourseID         uuid.NullUUID `json:"course_id"`
	OrgID            uuid.NullUUID `json:"org_id"`
	TaskID           uuid.NullUUID `json:"task_id"`
	ExamID           uuid.NullUUID `json:"exam_id"`
	Title            string        `json:"title"`
	QuestionText     *string       `json:"question_text"`
	QuestionFilePath *string       `json:"question_file_path"`
	QuestionFileName *string       `json:"question_file_name"`
	QuestionLink     *string       `json:"question_link"`
	AnswerText       *string       `json:"answer_text"`
	AnswerFilePath   *string       `json:"answer_file_path"`
	AnswerFileName   *string       `json:"answer_file_name"`
	AnswerLink       *string       `json:"answer_link"`
	Notes            *string       `json:"notes"`
	SourceRef        *string       `json:"source_ref"`
	Difficulty       string        `json:"difficulty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
}

type Habit struct {
	ID           uuid.UUID     `json:"id"`
	UserID       uuid.UUID     `json:"user_id"`
	CategoryID   uuid.NullUUID `json:"category_id"`
	Title        string        `json:"title"`
	HabitType    string        `json:"habit_type"`
	ScheduleType string        `json:"schedule_type"`
	TargetValue  *float64      `json:"target_value"`
	Unit         *string       `json:"unit"`
	WeeklyQuota  *int32        `json:"weekly_quota"`
	StartTime    pgtype.Time   `json:"start_time"`
	EndTime      pgtype.Time   `json:"end_time"`
	Notes        *string       `json:"notes"`
	ArchivedAt   *time.Time    `json:"archived_at"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	DeletedAt    *time.Time    `json:"deleted_at"`
}

type HabitDailyState struct {
	HabitID   uuid.UUID   `json:"habit_id"`
	UserID    uuid.UUID   `json:"user_id"`
	StateDate pgtype.Date `json:"state_date"`
	Status    string      `json:"status"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type HabitScheduleDay struct {
	HabitID   uuid.UUID `json:"habit_id"`
	DayOfWeek string    `json:"day_of_week"`
	IsRestDay bool      `json:"is_rest_day"`
}

type HabitScheduleException struct {
	ID            uuid.UUID   `json:"id"`
	HabitID       uuid.UUID   `json:"habit_id"`
	ExceptionDate pgtype.Date `json:"exception_date"`
	ExceptionType string      `json:"exception_type"`
	Notes         *string     `json:"notes"`
}

type HabitLog struct {
	ID        uuid.UUID   `json:"id"`
	HabitID   uuid.UUID   `json:"habit_id"`
	UserID    uuid.UUID   `json:"user_id"`
	LogDate   pgtype.Date `json:"log_date"`
	Value     float64     `json:"value"`
	Notes     *string     `json:"notes"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type WeeklyRoutine struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	DayOfWeek   string        `json:"day_of_week"`
	StartTime   pgtype.Time   `json:"start_time"`
	EndTime     pgtype.Time   `json:"end_time"`
	Location    *string       `json:"location"`
	RoutineType string        `json:"routine_type"`
	ColorHex    string        `json:"color_hex"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at"`
}

type Goal struct {
	ID             uuid.UUID     `json:"id"`
	UserID         uuid.UUID     `json:"user_id"`
	ParentGoalID   uuid.NullUUID `json:"parent_goal_id"`
	CategoryID     uuid.NullUUID `json:"category_id"`
	Title          string        `json:"title"`
	Description    *string       `json:"description"`
	GoalType       string        `json:"goal_type"`
	StartDate      pgtype.Date   `json:"start_date"`
	TargetDate     pgtype.Date   `json:"target_date"`
	Status         string        `json:"status"`
	ProgressMode   string        `json:"progress_mode"`
	CurrentValue   float64       `json:"current_value"`
	TargetValue    *float64      `json:"target_value"`
	ManualProgress int16         `json:"manual_progress"`
	ArchivedAt     *time.Time    `json:"archived_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	DeletedAt      *time.Time    `json:"deleted_at"`
}

type GoalMilestone struct {
	ID         uuid.UUID   `json:"id"`
	GoalID     uuid.UUID   `json:"goal_id"`
	UserID     uuid.UUID   `json:"user_id"`
	Title      string      `json:"title"`
	TargetDate pgtype.Date `json:"target_date"`
	Status     string      `json:"status"`
	Position   int32       `json:"position"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

type MonthlyPlan struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Year      int16      `json:"year"`
	Month     int16      `json:"month"`
	MainFocus *string    `json:"main_focus"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type MonthlyPlanSection struct {
	ID            uuid.UUID `json:"id"`
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	Title         string    `json:"title"`
	Position      int32     `json:"position"`
}

type MonthlyGoal struct {
	ID                  uuid.UUID     `json:"id"`
	MonthlyPlanID       uuid.UUID     `json:"monthly_plan_id"`
	SectionID           uuid.NullUUID `json:"section_id"`
	UserID              uuid.UUID     `json:"user_id"`
	GlobalGoalID        uuid.NullUUID `json:"global_goal_id"`
	OriginMonthlyGoalID uuid.NullUUID `json:"origin_monthly_goal_id"`
	Title               string        `json:"title"`
	Notes               *string       `json:"notes"`
	TargetDate          pgtype.Date   `json:"target_date"`
	Status              string        `json:"status"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
	DeletedAt           *time.Time    `json:"deleted_at"`
}

type MonthlyChecklistItem struct {
	ID             uuid.UUID     `json:"id"`
	MonthlyGoalID  uuid.UUID     `json:"monthly_goal_id"`
	UserID         uuid.UUID     `json:"user_id"`
	LinkedTaskID   uuid.NullUUID `json:"linked_task_id"`
	Title          string        `json:"title"`
	Status         string        `json:"status"`
	UnlinkedReason *string       `json:"unlinked_reason"`
	Position       int32         `json:"position"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type PersonalEvent struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	Location    *string       `json:"location"`
	IsAllDay    bool          `json:"is_all_day"`
	EventDate   pgtype.Date   `json:"event_date"`
	StartAt     *time.Time    `json:"start_at"`
	EndAt       *time.Time    `json:"end_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at"`
}

type UserCalendarPreference struct {
	UserID             uuid.UUID `json:"user_id"`
	DefaultViewMobile  string    `json:"default_view_mobile"`
	DefaultViewDesktop string    `json:"default_view_desktop"`
	SavedFilters       []byte    `json:"saved_filters"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type ReflectionTemplate struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.NullUUID `json:"user_id"`
	Title       string        `json:"title"`
	Slug        *string       `json:"slug"`
	Description *string       `json:"description"`
	Prompts     []byte        `json:"prompts"`
	IsSystem    bool          `json:"is_system"`
	ArchivedAt  *time.Time    `json:"archived_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at"`
}

type ReflectionEntry struct {
	ID         uuid.UUID     `json:"id"`
	UserID     uuid.UUID     `json:"user_id"`
	TemplateID uuid.NullUUID `json:"template_id"`
	Title      string        `json:"title"`
	EntryDate  pgtype.Date   `json:"entry_date"`
	PeriodType string        `json:"period_type"`
	Responses  []byte        `json:"responses"`
	IsDraft    bool          `json:"is_draft"`
	ArchivedAt *time.Time    `json:"archived_at"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
	DeletedAt  *time.Time    `json:"deleted_at"`
}

type PersonalNote struct {
	ID            uuid.UUID     `json:"id"`
	UserID        uuid.UUID     `json:"user_id"`
	CategoryID    uuid.NullUUID `json:"category_id"`
	Title         string        `json:"title"`
	ContentBlocks []byte        `json:"content_blocks"`
	IsPinned      bool          `json:"is_pinned"`
	ArchivedAt    *time.Time    `json:"archived_at"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	DeletedAt     *time.Time    `json:"deleted_at"`
}

type RecurrenceRule struct {
	ID              uuid.UUID     `json:"id"`
	UserID          uuid.UUID     `json:"user_id"`
	TaskID          uuid.NullUUID `json:"task_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	Frequency       string        `json:"frequency"`
	IntervalCount   int32         `json:"interval_count"`
	Weekdays        []byte        `json:"weekdays"`
	DayOfMonth      *int16        `json:"day_of_month"`
	EndType         string        `json:"end_type"`
	UntilDate       pgtype.Date   `json:"until_date"`
	MaxOccurrences  *int32        `json:"max_occurrences"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
	DeletedAt       *time.Time    `json:"deleted_at"`
}

type RecurrenceException struct {
	ID              uuid.UUID   `json:"id"`
	RuleID          uuid.UUID   `json:"rule_id"`
	UserID          uuid.UUID   `json:"user_id"`
	OccurrenceDate  pgtype.Date `json:"occurrence_date"`
	ExceptionType   string      `json:"exception_type"`
	OverrideTitle   *string     `json:"override_title"`
	OverrideDate    pgtype.Date `json:"override_date"`
	OverrideStartAt *time.Time  `json:"override_start_at"`
	OverrideEndAt   *time.Time  `json:"override_end_at"`
	OverrideStatus  *string     `json:"override_status"`
	Notes           *string     `json:"notes"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type Reminder struct {
	ID              uuid.UUID     `json:"id"`
	UserID          uuid.UUID     `json:"user_id"`
	TaskID          uuid.NullUUID `json:"task_id"`
	ExamID          uuid.NullUUID `json:"exam_id"`
	OrgAgendaID     uuid.NullUUID `json:"org_agenda_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	Title           string        `json:"title"`
	Message         *string       `json:"message"`
	RemindAt        time.Time     `json:"remind_at"`
	OffsetMinutes   *int32        `json:"offset_minutes"`
	Status          string        `json:"status"`
	AsynqTaskID     *string       `json:"asynq_task_id"`
	SentAt          *time.Time    `json:"sent_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
	DeletedAt       *time.Time    `json:"deleted_at"`
}

type Notification struct {
	ID         uuid.UUID     `json:"id"`
	UserID     uuid.UUID     `json:"user_id"`
	ReminderID uuid.NullUUID `json:"reminder_id"`
	SourceType string        `json:"source_type"`
	SourceID   uuid.NullUUID `json:"source_id"`
	Title      string        `json:"title"`
	Body       string        `json:"body"`
	ActionURL  *string       `json:"action_url"`
	IsRead     bool          `json:"is_read"`
	ReadAt     *time.Time    `json:"read_at"`
	CreatedAt  time.Time     `json:"created_at"`
	DeletedAt  *time.Time    `json:"deleted_at"`
}

type UserReminderPreference struct {
	UserID               uuid.UUID `json:"user_id"`
	InAppEnabled         bool      `json:"in_app_enabled"`
	DefaultOffsetMinutes int32     `json:"default_offset_minutes"`
	RemindTasks          bool      `json:"remind_tasks"`
	RemindExams          bool      `json:"remind_exams"`
	RemindOrgAgendas     bool      `json:"remind_org_agendas"`
	RemindPersonalEvents bool      `json:"remind_personal_events"`
	UpdatedAt            time.Time `json:"updated_at"`
}
