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
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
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
