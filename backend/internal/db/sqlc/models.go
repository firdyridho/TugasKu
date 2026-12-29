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
