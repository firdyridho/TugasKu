package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const archiveCourse = `-- name: ArchiveCourse :one
UPDATE courses
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at
`

type ArchiveCourseParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveCourse(ctx context.Context, arg ArchiveCourseParams) (Course, error) {
	row := q.db.QueryRow(ctx, archiveCourse, arg.ID, arg.UserID, arg.Archived)
	var i Course
	err := row.Scan(
		&i.ID, &i.UserID, &i.Title, &i.Lecturer, &i.DayOfWeek, &i.StartTime, &i.EndTime,
		&i.Room, &i.ClassCode, &i.Notes, &i.ColorHex, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const archiveOrganisation = `-- name: ArchiveOrganisation :one
UPDATE organisations
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at
`

type ArchiveOrganisationParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveOrganisation(ctx context.Context, arg ArchiveOrganisationParams) (Organisation, error) {
	row := q.db.QueryRow(ctx, archiveOrganisation, arg.ID, arg.UserID, arg.Archived)
	var i Organisation
	err := row.Scan(&i.ID, &i.UserID, &i.Name, &i.Description, &i.OrgType, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const countStudyQuestionsByUser = `-- name: CountStudyQuestionsByUser :one
SELECT COUNT(*)::BIGINT
FROM study_questions sq
LEFT JOIN course_exams ce ON ce.id = sq.exam_id AND ce.deleted_at IS NULL
WHERE sq.user_id = $1
  AND sq.deleted_at IS NULL
  AND ($2::UUID IS NULL OR sq.course_id = $2)
  AND ($3::UUID IS NULL OR sq.org_id = $3)
  AND ($4::UUID IS NULL OR sq.task_id = $4)
  AND ($5::UUID IS NULL OR sq.exam_id = $5)
  AND (
      $6::TEXT IS NULL OR $6 = 'all'
      OR ($6 = 'task_linked' AND sq.task_id IS NOT NULL)
      OR ($6 = 'self_practice' AND sq.task_id IS NULL)
      OR ($6 = 'uts' AND ce.exam_type = 'uts')
      OR ($6 = 'uas' AND ce.exam_type = 'uas')
  )
  AND ($7::TEXT IS NULL OR sq.difficulty = $7)
  AND (
      $8::TEXT IS NULL
      OR sq.title ILIKE '%' || $8::TEXT || '%'
      OR COALESCE(sq.question_text, '') ILIKE '%' || $8::TEXT || '%'
      OR COALESCE(sq.source_ref, '') ILIKE '%' || $8::TEXT || '%'
  )
`

type CountStudyQuestionsByUserParams struct {
	UserID           uuid.UUID     `json:"user_id"`
	CourseID         uuid.NullUUID `json:"course_id"`
	OrgID            uuid.NullUUID `json:"org_id"`
	TaskID           uuid.NullUUID `json:"task_id"`
	ExamID           uuid.NullUUID `json:"exam_id"`
	ScopeFilter      *string       `json:"scope_filter"`
	DifficultyFilter *string       `json:"difficulty_filter"`
	SearchQuery      *string       `json:"search_query"`
}

func (q *Queries) CountStudyQuestionsByUser(ctx context.Context, arg CountStudyQuestionsByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countStudyQuestionsByUser,
		arg.UserID, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.ScopeFilter, arg.DifficultyFilter, arg.SearchQuery,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countUploadsByUser = `-- name: CountUploadsByUser :one
SELECT COUNT(*)::BIGINT
FROM uploads u
LEFT JOIN course_exams ce ON ce.id = u.exam_id AND ce.deleted_at IS NULL
WHERE u.user_id = $1
  AND u.deleted_at IS NULL
  AND ($2::UUID IS NULL OR u.course_id = $2)
  AND ($3::UUID IS NULL OR u.org_id = $3)
  AND ($4::UUID IS NULL OR u.task_id = $4)
  AND ($5::UUID IS NULL OR u.exam_id = $5)
  AND (
      $6::TEXT IS NULL OR $6 = 'all'
      OR ($6 = 'task_linked' AND u.task_id IS NOT NULL)
      OR ($6 = 'general' AND u.task_id IS NULL)
      OR ($6 = 'uts' AND ce.exam_type = 'uts')
      OR ($6 = 'uas' AND ce.exam_type = 'uas')
  )
  AND (
      $7::TEXT IS NULL
      OR u.title ILIKE '%' || $7::TEXT || '%'
      OR COALESCE(u.original_filename, '') ILIKE '%' || $7::TEXT || '%'
  )
`

type CountUploadsByUserParams struct {
	UserID      uuid.UUID     `json:"user_id"`
	CourseID    uuid.NullUUID `json:"course_id"`
	OrgID       uuid.NullUUID `json:"org_id"`
	TaskID      uuid.NullUUID `json:"task_id"`
	ExamID      uuid.NullUUID `json:"exam_id"`
	ScopeFilter *string       `json:"scope_filter"`
	SearchQuery *string       `json:"search_query"`
}

func (q *Queries) CountUploadsByUser(ctx context.Context, arg CountUploadsByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countUploadsByUser,
		arg.UserID, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.ScopeFilter, arg.SearchQuery,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const createCourse = `-- name: CreateCourse :one
INSERT INTO courses (
    id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at
`

type CreateCourseParams struct {
	ID        uuid.UUID   `json:"id"`
	UserID    uuid.UUID   `json:"user_id"`
	Title     string      `json:"title"`
	Lecturer  *string     `json:"lecturer"`
	DayOfWeek string      `json:"day_of_week"`
	StartTime pgtype.Time `json:"start_time"`
	EndTime   pgtype.Time `json:"end_time"`
	Room      *string     `json:"room"`
	ClassCode *string     `json:"class_code"`
	Notes     *string     `json:"notes"`
	ColorHex  *string     `json:"color_hex"`
}

func (q *Queries) CreateCourse(ctx context.Context, arg CreateCourseParams) (Course, error) {
	row := q.db.QueryRow(ctx, createCourse,
		arg.ID, arg.UserID, arg.Title, arg.Lecturer, arg.DayOfWeek, arg.StartTime, arg.EndTime, arg.Room, arg.ClassCode, arg.Notes, arg.ColorHex,
	)
	var i Course
	err := row.Scan(
		&i.ID, &i.UserID, &i.Title, &i.Lecturer, &i.DayOfWeek, &i.StartTime, &i.EndTime,
		&i.Room, &i.ClassCode, &i.Notes, &i.ColorHex, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createCourseExam = `-- name: CreateCourseExam :one
INSERT INTO course_exams (id, course_id, user_id, exam_type, title, exam_at, description)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
`

type CreateCourseExamParams struct {
	ID          uuid.UUID  `json:"id"`
	CourseID    uuid.UUID  `json:"course_id"`
	UserID      uuid.UUID  `json:"user_id"`
	ExamType    string     `json:"exam_type"`
	Title       string     `json:"title"`
	ExamAt      *time.Time `json:"exam_at"`
	Description *string    `json:"description"`
}

func (q *Queries) CreateCourseExam(ctx context.Context, arg CreateCourseExamParams) (CourseExam, error) {
	row := q.db.QueryRow(ctx, createCourseExam, arg.ID, arg.CourseID, arg.UserID, arg.ExamType, arg.Title, arg.ExamAt, arg.Description)
	var i CourseExam
	err := row.Scan(&i.ID, &i.CourseID, &i.UserID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const createOrgAgenda = `-- name: CreateOrgAgenda :one
INSERT INTO org_agendas (id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
`

type CreateOrgAgendaParams struct {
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
}

func (q *Queries) CreateOrgAgenda(ctx context.Context, arg CreateOrgAgendaParams) (OrgAgenda, error) {
	row := q.db.QueryRow(ctx, createOrgAgenda,
		arg.ID, arg.OrgID, arg.UserID, arg.Title, arg.Description, arg.AgendaDate, arg.StartTime, arg.EndTime, arg.Location, arg.AgendaType, arg.Status,
	)
	var i OrgAgenda
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.Title, &i.Description, &i.AgendaDate, &i.StartTime, &i.EndTime,
		&i.Location, &i.AgendaType, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createOrgMaterial = `-- name: CreateOrgMaterial :one
INSERT INTO org_materials (id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at
`

type CreateOrgMaterialParams struct {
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
}

func (q *Queries) CreateOrgMaterial(ctx context.Context, arg CreateOrgMaterialParams) (OrgMaterial, error) {
	row := q.db.QueryRow(ctx, createOrgMaterial,
		arg.ID, arg.OrgID, arg.UserID, arg.TaskID, arg.UploadID, arg.Title, arg.MaterialType, arg.MaterialDate, arg.Content, arg.LinkUrl,
	)
	var i OrgMaterial
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.TaskID, &i.UploadID, &i.Title, &i.MaterialType,
		&i.MaterialDate, &i.Content, &i.LinkUrl, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createOrganisation = `-- name: CreateOrganisation :one
INSERT INTO organisations (id, user_id, name, description, org_type)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at
`

type CreateOrganisationParams struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	OrgType     string    `json:"org_type"`
}

func (q *Queries) CreateOrganisation(ctx context.Context, arg CreateOrganisationParams) (Organisation, error) {
	row := q.db.QueryRow(ctx, createOrganisation, arg.ID, arg.UserID, arg.Name, arg.Description, arg.OrgType)
	var i Organisation
	err := row.Scan(&i.ID, &i.UserID, &i.Name, &i.Description, &i.OrgType, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const createStudyQuestion = `-- name: CreateStudyQuestion :one
INSERT INTO study_questions (
    id, user_id, course_id, org_id, task_id, exam_id, title,
    question_text, question_file_path, question_file_name, question_link,
    answer_text, answer_file_path, answer_file_name, answer_link,
    notes, source_ref, difficulty
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
)
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at
`

type CreateStudyQuestionParams struct {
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
}

func (q *Queries) CreateStudyQuestion(ctx context.Context, arg CreateStudyQuestionParams) (StudyQuestion, error) {
	row := q.db.QueryRow(ctx, createStudyQuestion,
		arg.ID, arg.UserID, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.Title,
		arg.QuestionText, arg.QuestionFilePath, arg.QuestionFileName, arg.QuestionLink,
		arg.AnswerText, arg.AnswerFilePath, arg.AnswerFileName, arg.AnswerLink,
		arg.Notes, arg.SourceRef, arg.Difficulty,
	)
	var i StudyQuestion
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.Title,
		&i.QuestionText, &i.QuestionFilePath, &i.QuestionFileName, &i.QuestionLink,
		&i.AnswerText, &i.AnswerFilePath, &i.AnswerFileName, &i.AnswerLink,
		&i.Notes, &i.SourceRef, &i.Difficulty, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createUpload = `-- name: CreateUpload :one
INSERT INTO uploads (
    id, user_id, course_id, org_id, task_id, exam_id, upload_type, title,
    original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at
`

type CreateUploadParams struct {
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
}

func (q *Queries) CreateUpload(ctx context.Context, arg CreateUploadParams) (Upload, error) {
	row := q.db.QueryRow(ctx, createUpload,
		arg.ID, arg.UserID, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.UploadType, arg.Title,
		arg.OriginalFilename, arg.StoragePath, arg.LinkUrl, arg.Notes, arg.ExtraLinks, arg.FileSize, arg.MimeType,
	)
	var i Upload
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.UploadType, &i.Title,
		&i.OriginalFilename, &i.StoragePath, &i.LinkUrl, &i.Notes, &i.ExtraLinks, &i.FileSize, &i.MimeType,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const getCourseByID = `-- name: GetCourseByID :one
SELECT
    c.id,
    c.user_id,
    c.title,
    c.lecturer,
    c.day_of_week,
    c.start_time,
    c.end_time,
    c.room,
    c.class_code,
    c.notes,
    c.color_hex,
    c.archived_at,
    c.created_at,
    c.updated_at,
    c.deleted_at,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.course_id = c.id AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS active_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM uploads u WHERE u.course_id = c.id AND u.deleted_at IS NULL) AS upload_count,
    (SELECT COUNT(*)::BIGINT FROM study_questions sq WHERE sq.course_id = c.id AND sq.deleted_at IS NULL) AS question_count
FROM courses c
WHERE c.id = $1 AND c.user_id = $2 AND c.deleted_at IS NULL
LIMIT 1
`

type GetCourseByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetCourseByIDRow struct {
	ID               uuid.UUID   `json:"id"`
	UserID           uuid.UUID   `json:"user_id"`
	Title            string      `json:"title"`
	Lecturer         *string     `json:"lecturer"`
	DayOfWeek        string      `json:"day_of_week"`
	StartTime        pgtype.Time `json:"start_time"`
	EndTime          pgtype.Time `json:"end_time"`
	Room             *string     `json:"room"`
	ClassCode        *string     `json:"class_code"`
	Notes            *string     `json:"notes"`
	ColorHex         *string     `json:"color_hex"`
	ArchivedAt       *time.Time  `json:"archived_at"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
	DeletedAt        *time.Time  `json:"deleted_at"`
	ActiveTasksCount int64       `json:"active_tasks_count"`
	UploadCount      int64       `json:"upload_count"`
	QuestionCount    int64       `json:"question_count"`
}

func (q *Queries) GetCourseByID(ctx context.Context, arg GetCourseByIDParams) (GetCourseByIDRow, error) {
	row := q.db.QueryRow(ctx, getCourseByID, arg.ID, arg.UserID)
	var i GetCourseByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.Title, &i.Lecturer, &i.DayOfWeek, &i.StartTime, &i.EndTime,
		&i.Room, &i.ClassCode, &i.Notes, &i.ColorHex, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.ActiveTasksCount, &i.UploadCount, &i.QuestionCount,
	)
	return i, err
}

const getExamByCourseAndType = `-- name: GetExamByCourseAndType :one
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE course_id = $1 AND user_id = $2 AND exam_type = $3 AND deleted_at IS NULL
LIMIT 1
`

type GetExamByCourseAndTypeParams struct {
	CourseID uuid.UUID `json:"course_id"`
	UserID   uuid.UUID `json:"user_id"`
	ExamType string    `json:"exam_type"`
}

func (q *Queries) GetExamByCourseAndType(ctx context.Context, arg GetExamByCourseAndTypeParams) (CourseExam, error) {
	row := q.db.QueryRow(ctx, getExamByCourseAndType, arg.CourseID, arg.UserID, arg.ExamType)
	var i CourseExam
	err := row.Scan(&i.ID, &i.CourseID, &i.UserID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const getExamByID = `-- name: GetExamByID :one
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1
`

type GetExamByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetExamByID(ctx context.Context, arg GetExamByIDParams) (CourseExam, error) {
	row := q.db.QueryRow(ctx, getExamByID, arg.ID, arg.UserID)
	var i CourseExam
	err := row.Scan(&i.ID, &i.CourseID, &i.UserID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const getOrgAgendaByID = `-- name: GetOrgAgendaByID :one
SELECT id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
FROM org_agendas
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1
`

type GetOrgAgendaByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetOrgAgendaByID(ctx context.Context, arg GetOrgAgendaByIDParams) (OrgAgenda, error) {
	row := q.db.QueryRow(ctx, getOrgAgendaByID, arg.ID, arg.UserID)
	var i OrgAgenda
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.Title, &i.Description, &i.AgendaDate, &i.StartTime, &i.EndTime,
		&i.Location, &i.AgendaType, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const getOrgMaterialByID = `-- name: GetOrgMaterialByID :one
SELECT id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at
FROM org_materials
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1
`

type GetOrgMaterialByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetOrgMaterialByID(ctx context.Context, arg GetOrgMaterialByIDParams) (OrgMaterial, error) {
	row := q.db.QueryRow(ctx, getOrgMaterialByID, arg.ID, arg.UserID)
	var i OrgMaterial
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.TaskID, &i.UploadID, &i.Title, &i.MaterialType,
		&i.MaterialDate, &i.Content, &i.LinkUrl, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const getOrganisationByID = `-- name: GetOrganisationByID :one
SELECT
    o.id,
    o.user_id,
    o.name,
    o.description,
    o.org_type,
    o.archived_at,
    o.created_at,
    o.updated_at,
    o.deleted_at,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.org_id = o.id AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS active_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM org_agendas oa WHERE oa.org_id = o.id AND oa.deleted_at IS NULL AND oa.status = 'planned') AS planned_agendas_count,
    (SELECT COUNT(*)::BIGINT FROM org_materials om WHERE om.org_id = o.id AND om.deleted_at IS NULL) AS materials_count
FROM organisations o
WHERE o.id = $1 AND o.user_id = $2 AND o.deleted_at IS NULL
LIMIT 1
`

type GetOrganisationByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetOrganisationByIDRow struct {
	ID                  uuid.UUID  `json:"id"`
	UserID              uuid.UUID  `json:"user_id"`
	Name                string     `json:"name"`
	Description         *string    `json:"description"`
	OrgType             string     `json:"org_type"`
	ArchivedAt          *time.Time `json:"archived_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at"`
	ActiveTasksCount    int64      `json:"active_tasks_count"`
	PlannedAgendasCount int64      `json:"planned_agendas_count"`
	MaterialsCount      int64      `json:"materials_count"`
}

func (q *Queries) GetOrganisationByID(ctx context.Context, arg GetOrganisationByIDParams) (GetOrganisationByIDRow, error) {
	row := q.db.QueryRow(ctx, getOrganisationByID, arg.ID, arg.UserID)
	var i GetOrganisationByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.Name, &i.Description, &i.OrgType, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.ActiveTasksCount, &i.PlannedAgendasCount, &i.MaterialsCount,
	)
	return i, err
}

const getStudyQuestionByID = `-- name: GetStudyQuestionByID :one
SELECT
    sq.id,
    sq.user_id,
    sq.course_id,
    sq.org_id,
    sq.task_id,
    sq.exam_id,
    sq.title,
    sq.question_text,
    sq.question_file_path,
    sq.question_file_name,
    sq.question_link,
    sq.answer_text,
    sq.answer_file_path,
    sq.answer_file_name,
    sq.answer_link,
    sq.notes,
    sq.source_ref,
    sq.difficulty,
    sq.created_at,
    sq.updated_at,
    sq.deleted_at,
    c.title AS course_title,
    o.name AS org_name,
    t.title AS task_title,
    ce.exam_type AS exam_type,
    ce.title AS exam_title
FROM study_questions sq
LEFT JOIN courses c ON c.id = sq.course_id AND c.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = sq.org_id AND o.deleted_at IS NULL
LEFT JOIN tasks t ON t.id = sq.task_id AND t.deleted_at IS NULL
LEFT JOIN course_exams ce ON ce.id = sq.exam_id AND ce.deleted_at IS NULL
WHERE sq.id = $1 AND sq.user_id = $2 AND sq.deleted_at IS NULL
LIMIT 1
`

type GetStudyQuestionByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetStudyQuestionByIDRow struct {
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
	CourseTitle      *string       `json:"course_title"`
	OrgName          *string       `json:"org_name"`
	TaskTitle        *string       `json:"task_title"`
	ExamType         *string       `json:"exam_type"`
	ExamTitle        *string       `json:"exam_title"`
}

func (q *Queries) GetStudyQuestionByID(ctx context.Context, arg GetStudyQuestionByIDParams) (GetStudyQuestionByIDRow, error) {
	row := q.db.QueryRow(ctx, getStudyQuestionByID, arg.ID, arg.UserID)
	var i GetStudyQuestionByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.Title,
		&i.QuestionText, &i.QuestionFilePath, &i.QuestionFileName, &i.QuestionLink,
		&i.AnswerText, &i.AnswerFilePath, &i.AnswerFileName, &i.AnswerLink,
		&i.Notes, &i.SourceRef, &i.Difficulty, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.CourseTitle, &i.OrgName, &i.TaskTitle, &i.ExamType, &i.ExamTitle,
	)
	return i, err
}

const getUploadByID = `-- name: GetUploadByID :one
SELECT
    u.id,
    u.user_id,
    u.course_id,
    u.org_id,
    u.task_id,
    u.exam_id,
    u.upload_type,
    u.title,
    u.original_filename,
    u.storage_path,
    u.link_url,
    u.notes,
    u.extra_links,
    u.file_size,
    u.mime_type,
    u.created_at,
    u.updated_at,
    u.deleted_at,
    c.title AS course_title,
    o.name AS org_name,
    t.title AS task_title,
    ce.exam_type AS exam_type,
    ce.title AS exam_title
FROM uploads u
LEFT JOIN courses c ON c.id = u.course_id AND c.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = u.org_id AND o.deleted_at IS NULL
LEFT JOIN tasks t ON t.id = u.task_id AND t.deleted_at IS NULL
LEFT JOIN course_exams ce ON ce.id = u.exam_id AND ce.deleted_at IS NULL
WHERE u.id = $1 AND u.user_id = $2 AND u.deleted_at IS NULL
LIMIT 1
`

type GetUploadByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetUploadByIDRow struct {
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
	CourseTitle      *string       `json:"course_title"`
	OrgName          *string       `json:"org_name"`
	TaskTitle        *string       `json:"task_title"`
	ExamType         *string       `json:"exam_type"`
	ExamTitle        *string       `json:"exam_title"`
}

func (q *Queries) GetUploadByID(ctx context.Context, arg GetUploadByIDParams) (GetUploadByIDRow, error) {
	row := q.db.QueryRow(ctx, getUploadByID, arg.ID, arg.UserID)
	var i GetUploadByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.UploadType, &i.Title,
		&i.OriginalFilename, &i.StoragePath, &i.LinkUrl, &i.Notes, &i.ExtraLinks, &i.FileSize, &i.MimeType,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.CourseTitle, &i.OrgName, &i.TaskTitle, &i.ExamType, &i.ExamTitle,
	)
	return i, err
}

const linkQuestionToTask = `-- name: LinkQuestionToTask :one
UPDATE study_questions
SET task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at
`

type LinkQuestionToTaskParams struct {
	ID     uuid.UUID     `json:"id"`
	UserID uuid.UUID     `json:"user_id"`
	TaskID uuid.NullUUID `json:"task_id"`
}

func (q *Queries) LinkQuestionToTask(ctx context.Context, arg LinkQuestionToTaskParams) (StudyQuestion, error) {
	row := q.db.QueryRow(ctx, linkQuestionToTask, arg.ID, arg.UserID, arg.TaskID)
	var i StudyQuestion
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.Title,
		&i.QuestionText, &i.QuestionFilePath, &i.QuestionFileName, &i.QuestionLink,
		&i.AnswerText, &i.AnswerFilePath, &i.AnswerFileName, &i.AnswerLink,
		&i.Notes, &i.SourceRef, &i.Difficulty, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const linkQuestionsToExam = `-- name: LinkQuestionsToExam :exec
UPDATE study_questions
SET exam_id = $2,
    updated_at = NOW()
WHERE user_id = $1 AND deleted_at IS NULL AND id = ANY($3::uuid[])
`

type LinkQuestionsToExamParams struct {
	UserID uuid.UUID     `json:"user_id"`
	ExamID uuid.NullUUID `json:"exam_id"`
	Ids    []uuid.UUID   `json:"ids"`
}

func (q *Queries) LinkQuestionsToExam(ctx context.Context, arg LinkQuestionsToExamParams) error {
	_, err := q.db.Exec(ctx, linkQuestionsToExam, arg.UserID, arg.ExamID, arg.Ids)
	return err
}

const linkUploadToTask = `-- name: LinkUploadToTask :one
UPDATE uploads
SET task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at
`

type LinkUploadToTaskParams struct {
	ID     uuid.UUID     `json:"id"`
	UserID uuid.UUID     `json:"user_id"`
	TaskID uuid.NullUUID `json:"task_id"`
}

func (q *Queries) LinkUploadToTask(ctx context.Context, arg LinkUploadToTaskParams) (Upload, error) {
	row := q.db.QueryRow(ctx, linkUploadToTask, arg.ID, arg.UserID, arg.TaskID)
	var i Upload
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.UploadType, &i.Title,
		&i.OriginalFilename, &i.StoragePath, &i.LinkUrl, &i.Notes, &i.ExtraLinks, &i.FileSize, &i.MimeType,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const linkUploadsToExam = `-- name: LinkUploadsToExam :exec
UPDATE uploads
SET exam_id = $2,
    updated_at = NOW()
WHERE user_id = $1 AND deleted_at IS NULL AND id = ANY($3::uuid[])
`

type LinkUploadsToExamParams struct {
	UserID uuid.UUID     `json:"user_id"`
	ExamID uuid.NullUUID `json:"exam_id"`
	Ids    []uuid.UUID   `json:"ids"`
}

func (q *Queries) LinkUploadsToExam(ctx context.Context, arg LinkUploadsToExamParams) error {
	_, err := q.db.Exec(ctx, linkUploadsToExam, arg.UserID, arg.ExamID, arg.Ids)
	return err
}

const listCoursesByUser = `-- name: ListCoursesByUser :many
SELECT
    c.id,
    c.user_id,
    c.title,
    c.lecturer,
    c.day_of_week,
    c.start_time,
    c.end_time,
    c.room,
    c.class_code,
    c.notes,
    c.color_hex,
    c.archived_at,
    c.created_at,
    c.updated_at,
    c.deleted_at,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.course_id = c.id AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS active_tasks_count,
    (SELECT ce.exam_at FROM course_exams ce WHERE ce.course_id = c.id AND ce.exam_type = 'uts' AND ce.deleted_at IS NULL LIMIT 1) AS uts_exam_at,
    (SELECT ce.exam_at FROM course_exams ce WHERE ce.course_id = c.id AND ce.exam_type = 'uas' AND ce.deleted_at IS NULL LIMIT 1) AS uas_exam_at
FROM courses c
WHERE c.user_id = $1
  AND c.deleted_at IS NULL
  AND ($2::BOOLEAN IS TRUE OR c.archived_at IS NULL)
  AND (
      $3::TEXT IS NULL
      OR c.title ILIKE '%' || $3::TEXT || '%'
      OR COALESCE(c.lecturer, '') ILIKE '%' || $3::TEXT || '%'
      OR COALESCE(c.room, '') ILIKE '%' || $3::TEXT || '%'
      OR COALESCE(c.class_code, '') ILIKE '%' || $3::TEXT || '%'
  )
ORDER BY
  CASE c.day_of_week
    WHEN 'monday' THEN 1
    WHEN 'tuesday' THEN 2
    WHEN 'wednesday' THEN 3
    WHEN 'thursday' THEN 4
    WHEN 'friday' THEN 5
    WHEN 'saturday' THEN 6
    WHEN 'sunday' THEN 7
    ELSE 8
  END,
  c.start_time ASC,
  c.title ASC
`

type ListCoursesByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived *bool     `json:"include_archived"`
	SearchQuery     *string   `json:"search_query"`
}

type ListCoursesByUserRow struct {
	ID               uuid.UUID   `json:"id"`
	UserID           uuid.UUID   `json:"user_id"`
	Title            string      `json:"title"`
	Lecturer         *string     `json:"lecturer"`
	DayOfWeek        string      `json:"day_of_week"`
	StartTime        pgtype.Time `json:"start_time"`
	EndTime          pgtype.Time `json:"end_time"`
	Room             *string     `json:"room"`
	ClassCode        *string     `json:"class_code"`
	Notes            *string     `json:"notes"`
	ColorHex         *string     `json:"color_hex"`
	ArchivedAt       *time.Time  `json:"archived_at"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
	DeletedAt        *time.Time  `json:"deleted_at"`
	ActiveTasksCount int64       `json:"active_tasks_count"`
	UtsExamAt        *time.Time  `json:"uts_exam_at"`
	UasExamAt        *time.Time  `json:"uas_exam_at"`
}

func (q *Queries) ListCoursesByUser(ctx context.Context, arg ListCoursesByUserParams) ([]ListCoursesByUserRow, error) {
	rows, err := q.db.Query(ctx, listCoursesByUser, arg.UserID, arg.IncludeArchived, arg.SearchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCoursesByUserRow{}
	for rows.Next() {
		var i ListCoursesByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.Title, &i.Lecturer, &i.DayOfWeek, &i.StartTime, &i.EndTime,
			&i.Room, &i.ClassCode, &i.Notes, &i.ColorHex, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.ActiveTasksCount, &i.UtsExamAt, &i.UasExamAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listExamsByCourse = `-- name: ListExamsByCourse :many
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE course_id = $1 AND user_id = $2 AND deleted_at IS NULL
ORDER BY exam_type ASC
`

type ListExamsByCourseParams struct {
	CourseID uuid.UUID `json:"course_id"`
	UserID   uuid.UUID `json:"user_id"`
}

func (q *Queries) ListExamsByCourse(ctx context.Context, arg ListExamsByCourseParams) ([]CourseExam, error) {
	rows, err := q.db.Query(ctx, listExamsByCourse, arg.CourseID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []CourseExam{}
	for rows.Next() {
		var i CourseExam
		if err := rows.Scan(&i.ID, &i.CourseID, &i.UserID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listOrgAgendasByOrg = `-- name: ListOrgAgendasByOrg :many
SELECT id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
FROM org_agendas
WHERE org_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
  AND ($3::TEXT IS NULL OR agenda_type = $3)
  AND ($4::TEXT IS NULL OR status = $4)
ORDER BY agenda_date ASC, start_time ASC NULLS LAST, created_at DESC
`

type ListOrgAgendasByOrgParams struct {
	OrgID        uuid.UUID `json:"org_id"`
	UserID       uuid.UUID `json:"user_id"`
	AgendaType   *string   `json:"agenda_type"`
	StatusFilter *string   `json:"status_filter"`
}

func (q *Queries) ListOrgAgendasByOrg(ctx context.Context, arg ListOrgAgendasByOrgParams) ([]OrgAgenda, error) {
	rows, err := q.db.Query(ctx, listOrgAgendasByOrg, arg.OrgID, arg.UserID, arg.AgendaType, arg.StatusFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OrgAgenda{}
	for rows.Next() {
		var i OrgAgenda
		if err := rows.Scan(
			&i.ID, &i.OrgID, &i.UserID, &i.Title, &i.Description, &i.AgendaDate, &i.StartTime, &i.EndTime,
			&i.Location, &i.AgendaType, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listOrgMaterialsByOrg = `-- name: ListOrgMaterialsByOrg :many
SELECT
    om.id,
    om.org_id,
    om.user_id,
    om.task_id,
    om.upload_id,
    om.title,
    om.material_type,
    om.material_date,
    om.content,
    om.link_url,
    om.created_at,
    om.updated_at,
    om.deleted_at,
    t.title AS task_title,
    u.original_filename AS upload_filename,
    u.mime_type AS upload_mime_type,
    u.file_size AS upload_file_size
FROM org_materials om
LEFT JOIN tasks t ON t.id = om.task_id AND t.deleted_at IS NULL
LEFT JOIN uploads u ON u.id = om.upload_id AND u.deleted_at IS NULL
WHERE om.org_id = $1
  AND om.user_id = $2
  AND om.deleted_at IS NULL
  AND ($3::TEXT IS NULL OR om.material_type = $3)
  AND (
      $4::TEXT IS NULL
      OR om.title ILIKE '%' || $4::TEXT || '%'
      OR COALESCE(om.content, '') ILIKE '%' || $4::TEXT || '%'
  )
ORDER BY COALESCE(om.material_date, om.created_at::DATE) DESC, om.created_at DESC
`

type ListOrgMaterialsByOrgParams struct {
	OrgID        uuid.UUID `json:"org_id"`
	UserID       uuid.UUID `json:"user_id"`
	MaterialType *string   `json:"material_type"`
	SearchQuery  *string   `json:"search_query"`
}

type ListOrgMaterialsByOrgRow struct {
	ID             uuid.UUID     `json:"id"`
	OrgID          uuid.UUID     `json:"org_id"`
	UserID         uuid.UUID     `json:"user_id"`
	TaskID         uuid.NullUUID `json:"task_id"`
	UploadID       uuid.NullUUID `json:"upload_id"`
	Title          string        `json:"title"`
	MaterialType   string        `json:"material_type"`
	MaterialDate   pgtype.Date   `json:"material_date"`
	Content        *string       `json:"content"`
	LinkUrl        *string       `json:"link_url"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	DeletedAt      *time.Time    `json:"deleted_at"`
	TaskTitle      *string       `json:"task_title"`
	UploadFilename *string       `json:"upload_filename"`
	UploadMimeType *string       `json:"upload_mime_type"`
	UploadFileSize *int64        `json:"upload_file_size"`
}

func (q *Queries) ListOrgMaterialsByOrg(ctx context.Context, arg ListOrgMaterialsByOrgParams) ([]ListOrgMaterialsByOrgRow, error) {
	rows, err := q.db.Query(ctx, listOrgMaterialsByOrg, arg.OrgID, arg.UserID, arg.MaterialType, arg.SearchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListOrgMaterialsByOrgRow{}
	for rows.Next() {
		var i ListOrgMaterialsByOrgRow
		if err := rows.Scan(
			&i.ID, &i.OrgID, &i.UserID, &i.TaskID, &i.UploadID, &i.Title, &i.MaterialType,
			&i.MaterialDate, &i.Content, &i.LinkUrl, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.TaskTitle, &i.UploadFilename, &i.UploadMimeType, &i.UploadFileSize,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listOrganisationsByUser = `-- name: ListOrganisationsByUser :many
SELECT
    o.id,
    o.user_id,
    o.name,
    o.description,
    o.org_type,
    o.archived_at,
    o.created_at,
    o.updated_at,
    o.deleted_at,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.org_id = o.id AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS active_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM org_agendas oa WHERE oa.org_id = o.id AND oa.deleted_at IS NULL AND oa.status = 'planned' AND oa.agenda_date >= CURRENT_DATE) AS upcoming_agendas_count,
    (SELECT oa.title FROM org_agendas oa WHERE oa.org_id = o.id AND oa.deleted_at IS NULL AND oa.status = 'planned' AND oa.agenda_date >= CURRENT_DATE ORDER BY oa.agenda_date ASC, oa.start_time ASC NULLS LAST LIMIT 1) AS next_agenda_title,
    (SELECT oa.agenda_date FROM org_agendas oa WHERE oa.org_id = o.id AND oa.deleted_at IS NULL AND oa.status = 'planned' AND oa.agenda_date >= CURRENT_DATE ORDER BY oa.agenda_date ASC, oa.start_time ASC NULLS LAST LIMIT 1) AS next_agenda_date
FROM organisations o
WHERE o.user_id = $1
  AND o.deleted_at IS NULL
  AND ($2::BOOLEAN IS TRUE OR o.archived_at IS NULL)
  AND (
      $3::TEXT IS NULL
      OR o.name ILIKE '%' || $3::TEXT || '%'
      OR COALESCE(o.description, '') ILIKE '%' || $3::TEXT || '%'
  )
ORDER BY o.created_at DESC
`

type ListOrganisationsByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived *bool     `json:"include_archived"`
	SearchQuery     *string   `json:"search_query"`
}

type ListOrganisationsByUserRow struct {
	ID                   uuid.UUID   `json:"id"`
	UserID               uuid.UUID   `json:"user_id"`
	Name                 string      `json:"name"`
	Description          *string     `json:"description"`
	OrgType              string      `json:"org_type"`
	ArchivedAt           *time.Time  `json:"archived_at"`
	CreatedAt            time.Time   `json:"created_at"`
	UpdatedAt            time.Time   `json:"updated_at"`
	DeletedAt            *time.Time  `json:"deleted_at"`
	ActiveTasksCount     int64       `json:"active_tasks_count"`
	UpcomingAgendasCount int64       `json:"upcoming_agendas_count"`
	NextAgendaTitle      *string     `json:"next_agenda_title"`
	NextAgendaDate       pgtype.Date `json:"next_agenda_date"`
}

func (q *Queries) ListOrganisationsByUser(ctx context.Context, arg ListOrganisationsByUserParams) ([]ListOrganisationsByUserRow, error) {
	rows, err := q.db.Query(ctx, listOrganisationsByUser, arg.UserID, arg.IncludeArchived, arg.SearchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListOrganisationsByUserRow{}
	for rows.Next() {
		var i ListOrganisationsByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.Name, &i.Description, &i.OrgType, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.ActiveTasksCount, &i.UpcomingAgendasCount, &i.NextAgendaTitle, &i.NextAgendaDate,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listStudyQuestionsByUser = `-- name: ListStudyQuestionsByUser :many
SELECT
    sq.id,
    sq.user_id,
    sq.course_id,
    sq.org_id,
    sq.task_id,
    sq.exam_id,
    sq.title,
    sq.question_text,
    sq.question_file_path,
    sq.question_file_name,
    sq.question_link,
    sq.answer_text,
    sq.answer_file_path,
    sq.answer_file_name,
    sq.answer_link,
    sq.notes,
    sq.source_ref,
    sq.difficulty,
    sq.created_at,
    sq.updated_at,
    sq.deleted_at,
    c.title AS course_title,
    o.name AS org_name,
    t.title AS task_title,
    ce.exam_type AS exam_type,
    ce.title AS exam_title
FROM study_questions sq
LEFT JOIN courses c ON c.id = sq.course_id AND c.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = sq.org_id AND o.deleted_at IS NULL
LEFT JOIN tasks t ON t.id = sq.task_id AND t.deleted_at IS NULL
LEFT JOIN course_exams ce ON ce.id = sq.exam_id AND ce.deleted_at IS NULL
WHERE sq.user_id = $1
  AND sq.deleted_at IS NULL
  AND ($4::UUID IS NULL OR sq.course_id = $4)
  AND ($5::UUID IS NULL OR sq.org_id = $5)
  AND ($6::UUID IS NULL OR sq.task_id = $6)
  AND ($7::UUID IS NULL OR sq.exam_id = $7)
  AND (
      $8::TEXT IS NULL OR $8 = 'all'
      OR ($8 = 'task_linked' AND sq.task_id IS NOT NULL)
      OR ($8 = 'self_practice' AND sq.task_id IS NULL)
      OR ($8 = 'uts' AND ce.exam_type = 'uts')
      OR ($8 = 'uas' AND ce.exam_type = 'uas')
  )
  AND ($9::TEXT IS NULL OR sq.difficulty = $9)
  AND (
      $10::TEXT IS NULL
      OR sq.title ILIKE '%' || $10::TEXT || '%'
      OR COALESCE(sq.question_text, '') ILIKE '%' || $10::TEXT || '%'
      OR COALESCE(sq.source_ref, '') ILIKE '%' || $10::TEXT || '%'
  )
ORDER BY sq.created_at DESC
LIMIT $2 OFFSET $3
`

type ListStudyQuestionsByUserParams struct {
	UserID           uuid.UUID     `json:"user_id"`
	Limit            int32         `json:"limit"`
	Offset           int32         `json:"offset"`
	CourseID         uuid.NullUUID `json:"course_id"`
	OrgID            uuid.NullUUID `json:"org_id"`
	TaskID           uuid.NullUUID `json:"task_id"`
	ExamID           uuid.NullUUID `json:"exam_id"`
	ScopeFilter      *string       `json:"scope_filter"`
	DifficultyFilter *string       `json:"difficulty_filter"`
	SearchQuery      *string       `json:"search_query"`
}

type ListStudyQuestionsByUserRow = GetStudyQuestionByIDRow

func (q *Queries) ListStudyQuestionsByUser(ctx context.Context, arg ListStudyQuestionsByUserParams) ([]ListStudyQuestionsByUserRow, error) {
	rows, err := q.db.Query(ctx, listStudyQuestionsByUser,
		arg.UserID, arg.Limit, arg.Offset, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.ScopeFilter, arg.DifficultyFilter, arg.SearchQuery,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListStudyQuestionsByUserRow{}
	for rows.Next() {
		var i ListStudyQuestionsByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.Title,
			&i.QuestionText, &i.QuestionFilePath, &i.QuestionFileName, &i.QuestionLink,
			&i.AnswerText, &i.AnswerFilePath, &i.AnswerFileName, &i.AnswerLink,
			&i.Notes, &i.SourceRef, &i.Difficulty, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.CourseTitle, &i.OrgName, &i.TaskTitle, &i.ExamType, &i.ExamTitle,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listUploadsByUser = `-- name: ListUploadsByUser :many
SELECT
    u.id,
    u.user_id,
    u.course_id,
    u.org_id,
    u.task_id,
    u.exam_id,
    u.upload_type,
    u.title,
    u.original_filename,
    u.storage_path,
    u.link_url,
    u.notes,
    u.extra_links,
    u.file_size,
    u.mime_type,
    u.created_at,
    u.updated_at,
    u.deleted_at,
    c.title AS course_title,
    o.name AS org_name,
    t.title AS task_title,
    ce.exam_type AS exam_type,
    ce.title AS exam_title
FROM uploads u
LEFT JOIN courses c ON c.id = u.course_id AND c.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = u.org_id AND o.deleted_at IS NULL
LEFT JOIN tasks t ON t.id = u.task_id AND t.deleted_at IS NULL
LEFT JOIN course_exams ce ON ce.id = u.exam_id AND ce.deleted_at IS NULL
WHERE u.user_id = $1
  AND u.deleted_at IS NULL
  AND ($4::UUID IS NULL OR u.course_id = $4)
  AND ($5::UUID IS NULL OR u.org_id = $5)
  AND ($6::UUID IS NULL OR u.task_id = $6)
  AND ($7::UUID IS NULL OR u.exam_id = $7)
  AND (
      $8::TEXT IS NULL OR $8 = 'all'
      OR ($8 = 'task_linked' AND u.task_id IS NOT NULL)
      OR ($8 = 'general' AND u.task_id IS NULL)
      OR ($8 = 'uts' AND ce.exam_type = 'uts')
      OR ($8 = 'uas' AND ce.exam_type = 'uas')
  )
  AND (
      $9::TEXT IS NULL
      OR u.title ILIKE '%' || $9::TEXT || '%'
      OR COALESCE(u.original_filename, '') ILIKE '%' || $9::TEXT || '%'
  )
ORDER BY u.created_at DESC
LIMIT $2 OFFSET $3
`

type ListUploadsByUserParams struct {
	UserID      uuid.UUID     `json:"user_id"`
	Limit       int32         `json:"limit"`
	Offset      int32         `json:"offset"`
	CourseID    uuid.NullUUID `json:"course_id"`
	OrgID       uuid.NullUUID `json:"org_id"`
	TaskID      uuid.NullUUID `json:"task_id"`
	ExamID      uuid.NullUUID `json:"exam_id"`
	ScopeFilter *string       `json:"scope_filter"`
	SearchQuery *string       `json:"search_query"`
}

type ListUploadsByUserRow = GetUploadByIDRow

func (q *Queries) ListUploadsByUser(ctx context.Context, arg ListUploadsByUserParams) ([]ListUploadsByUserRow, error) {
	rows, err := q.db.Query(ctx, listUploadsByUser,
		arg.UserID, arg.Limit, arg.Offset, arg.CourseID, arg.OrgID, arg.TaskID, arg.ExamID, arg.ScopeFilter, arg.SearchQuery,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListUploadsByUserRow{}
	for rows.Next() {
		var i ListUploadsByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.UploadType, &i.Title,
			&i.OriginalFilename, &i.StoragePath, &i.LinkUrl, &i.Notes, &i.ExtraLinks, &i.FileSize, &i.MimeType,
			&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.CourseTitle, &i.OrgName, &i.TaskTitle, &i.ExamType, &i.ExamTitle,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const softDeleteCourse = `-- name: SoftDeleteCourse :execrows
UPDATE courses SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteCourseParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteCourse(ctx context.Context, arg SoftDeleteCourseParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteCourse, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteOrgAgenda = `-- name: SoftDeleteOrgAgenda :execrows
UPDATE org_agendas SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteOrgAgendaParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteOrgAgenda(ctx context.Context, arg SoftDeleteOrgAgendaParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteOrgAgenda, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteOrgMaterial = `-- name: SoftDeleteOrgMaterial :execrows
UPDATE org_materials SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteOrgMaterialParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteOrgMaterial(ctx context.Context, arg SoftDeleteOrgMaterialParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteOrgMaterial, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteOrganisation = `-- name: SoftDeleteOrganisation :execrows
UPDATE organisations SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteOrganisationParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteOrganisation(ctx context.Context, arg SoftDeleteOrganisationParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteOrganisation, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteStudyQuestion = `-- name: SoftDeleteStudyQuestion :execrows
UPDATE study_questions SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteStudyQuestionParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteStudyQuestion(ctx context.Context, arg SoftDeleteStudyQuestionParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteStudyQuestion, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteUpload = `-- name: SoftDeleteUpload :execrows
UPDATE uploads SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteUploadParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteUpload(ctx context.Context, arg SoftDeleteUploadParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteUpload, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const unlinkQuestionsFromExam = `-- name: UnlinkQuestionsFromExam :exec
UPDATE study_questions
SET exam_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND exam_id = $2 AND deleted_at IS NULL AND id = ANY($3::uuid[])
`

type UnlinkQuestionsFromExamParams struct {
	UserID uuid.UUID     `json:"user_id"`
	ExamID uuid.NullUUID `json:"exam_id"`
	Ids    []uuid.UUID   `json:"ids"`
}

func (q *Queries) UnlinkQuestionsFromExam(ctx context.Context, arg UnlinkQuestionsFromExamParams) error {
	_, err := q.db.Exec(ctx, unlinkQuestionsFromExam, arg.UserID, arg.ExamID, arg.Ids)
	return err
}

const unlinkUploadsFromExam = `-- name: UnlinkUploadsFromExam :exec
UPDATE uploads
SET exam_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND exam_id = $2 AND deleted_at IS NULL AND id = ANY($3::uuid[])
`

type UnlinkUploadsFromExamParams struct {
	UserID uuid.UUID     `json:"user_id"`
	ExamID uuid.NullUUID `json:"exam_id"`
	Ids    []uuid.UUID   `json:"ids"`
}

func (q *Queries) UnlinkUploadsFromExam(ctx context.Context, arg UnlinkUploadsFromExamParams) error {
	_, err := q.db.Exec(ctx, unlinkUploadsFromExam, arg.UserID, arg.ExamID, arg.Ids)
	return err
}

const updateCourse = `-- name: UpdateCourse :one
UPDATE courses
SET title = $3,
    lecturer = $4,
    day_of_week = $5,
    start_time = $6,
    end_time = $7,
    room = $8,
    class_code = $9,
    notes = $10,
    color_hex = $11,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at
`

type UpdateCourseParams struct {
	ID        uuid.UUID   `json:"id"`
	UserID    uuid.UUID   `json:"user_id"`
	Title     string      `json:"title"`
	Lecturer  *string     `json:"lecturer"`
	DayOfWeek string      `json:"day_of_week"`
	StartTime pgtype.Time `json:"start_time"`
	EndTime   pgtype.Time `json:"end_time"`
	Room      *string     `json:"room"`
	ClassCode *string     `json:"class_code"`
	Notes     *string     `json:"notes"`
	ColorHex  *string     `json:"color_hex"`
}

func (q *Queries) UpdateCourse(ctx context.Context, arg UpdateCourseParams) (Course, error) {
	row := q.db.QueryRow(ctx, updateCourse,
		arg.ID, arg.UserID, arg.Title, arg.Lecturer, arg.DayOfWeek, arg.StartTime, arg.EndTime, arg.Room, arg.ClassCode, arg.Notes, arg.ColorHex,
	)
	var i Course
	err := row.Scan(
		&i.ID, &i.UserID, &i.Title, &i.Lecturer, &i.DayOfWeek, &i.StartTime, &i.EndTime,
		&i.Room, &i.ClassCode, &i.Notes, &i.ColorHex, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateCourseExam = `-- name: UpdateCourseExam :one
UPDATE course_exams
SET title = $3,
    exam_at = $4,
    description = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
`

type UpdateCourseExamParams struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Title       string     `json:"title"`
	ExamAt      *time.Time `json:"exam_at"`
	Description *string    `json:"description"`
}

func (q *Queries) UpdateCourseExam(ctx context.Context, arg UpdateCourseExamParams) (CourseExam, error) {
	row := q.db.QueryRow(ctx, updateCourseExam, arg.ID, arg.UserID, arg.Title, arg.ExamAt, arg.Description)
	var i CourseExam
	err := row.Scan(&i.ID, &i.CourseID, &i.UserID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const updateOrgAgenda = `-- name: UpdateOrgAgenda :one
UPDATE org_agendas
SET title = $3,
    description = $4,
    agenda_date = $5,
    start_time = $6,
    end_time = $7,
    location = $8,
    agenda_type = $9,
    status = $10,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
`

type UpdateOrgAgendaParams struct {
	ID          uuid.UUID   `json:"id"`
	UserID      uuid.UUID   `json:"user_id"`
	Title       string      `json:"title"`
	Description *string     `json:"description"`
	AgendaDate  pgtype.Date `json:"agenda_date"`
	StartTime   pgtype.Time `json:"start_time"`
	EndTime     pgtype.Time `json:"end_time"`
	Location    *string     `json:"location"`
	AgendaType  string      `json:"agenda_type"`
	Status      string      `json:"status"`
}

func (q *Queries) UpdateOrgAgenda(ctx context.Context, arg UpdateOrgAgendaParams) (OrgAgenda, error) {
	row := q.db.QueryRow(ctx, updateOrgAgenda,
		arg.ID, arg.UserID, arg.Title, arg.Description, arg.AgendaDate, arg.StartTime, arg.EndTime, arg.Location, arg.AgendaType, arg.Status,
	)
	var i OrgAgenda
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.Title, &i.Description, &i.AgendaDate, &i.StartTime, &i.EndTime,
		&i.Location, &i.AgendaType, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateOrgMaterial = `-- name: UpdateOrgMaterial :one
UPDATE org_materials
SET task_id = $3,
    upload_id = $4,
    title = $5,
    material_type = $6,
    material_date = $7,
    content = $8,
    link_url = $9,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at
`

type UpdateOrgMaterialParams struct {
	ID           uuid.UUID     `json:"id"`
	UserID       uuid.UUID     `json:"user_id"`
	TaskID       uuid.NullUUID `json:"task_id"`
	UploadID     uuid.NullUUID `json:"upload_id"`
	Title        string        `json:"title"`
	MaterialType string        `json:"material_type"`
	MaterialDate pgtype.Date   `json:"material_date"`
	Content      *string       `json:"content"`
	LinkUrl      *string       `json:"link_url"`
}

func (q *Queries) UpdateOrgMaterial(ctx context.Context, arg UpdateOrgMaterialParams) (OrgMaterial, error) {
	row := q.db.QueryRow(ctx, updateOrgMaterial,
		arg.ID, arg.UserID, arg.TaskID, arg.UploadID, arg.Title, arg.MaterialType, arg.MaterialDate, arg.Content, arg.LinkUrl,
	)
	var i OrgMaterial
	err := row.Scan(
		&i.ID, &i.OrgID, &i.UserID, &i.TaskID, &i.UploadID, &i.Title, &i.MaterialType,
		&i.MaterialDate, &i.Content, &i.LinkUrl, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateOrganisation = `-- name: UpdateOrganisation :one
UPDATE organisations
SET name = $3,
    description = $4,
    org_type = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at
`

type UpdateOrganisationParams struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	OrgType     string    `json:"org_type"`
}

func (q *Queries) UpdateOrganisation(ctx context.Context, arg UpdateOrganisationParams) (Organisation, error) {
	row := q.db.QueryRow(ctx, updateOrganisation, arg.ID, arg.UserID, arg.Name, arg.Description, arg.OrgType)
	var i Organisation
	err := row.Scan(&i.ID, &i.UserID, &i.Name, &i.Description, &i.OrgType, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const updateStudyQuestion = `-- name: UpdateStudyQuestion :one
UPDATE study_questions
SET title = $3,
    question_text = $4,
    question_file_path = $5,
    question_file_name = $6,
    question_link = $7,
    answer_text = $8,
    answer_file_path = $9,
    answer_file_name = $10,
    answer_link = $11,
    notes = $12,
    source_ref = $13,
    difficulty = $14,
    task_id = $15,
    exam_id = $16,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at
`

type UpdateStudyQuestionParams struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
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
	TaskID           uuid.NullUUID `json:"task_id"`
	ExamID           uuid.NullUUID `json:"exam_id"`
}

func (q *Queries) UpdateStudyQuestion(ctx context.Context, arg UpdateStudyQuestionParams) (StudyQuestion, error) {
	row := q.db.QueryRow(ctx, updateStudyQuestion,
		arg.ID, arg.UserID, arg.Title,
		arg.QuestionText, arg.QuestionFilePath, arg.QuestionFileName, arg.QuestionLink,
		arg.AnswerText, arg.AnswerFilePath, arg.AnswerFileName, arg.AnswerLink,
		arg.Notes, arg.SourceRef, arg.Difficulty, arg.TaskID, arg.ExamID,
	)
	var i StudyQuestion
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.Title,
		&i.QuestionText, &i.QuestionFilePath, &i.QuestionFileName, &i.QuestionLink,
		&i.AnswerText, &i.AnswerFilePath, &i.AnswerFileName, &i.AnswerLink,
		&i.Notes, &i.SourceRef, &i.Difficulty, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateUpload = `-- name: UpdateUpload :one
UPDATE uploads
SET title = $3,
    upload_type = $4,
    link_url = $5,
    notes = $6,
    extra_links = $7,
    task_id = $8,
    exam_id = $9,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at
`

type UpdateUploadParams struct {
	ID         uuid.UUID     `json:"id"`
	UserID     uuid.UUID     `json:"user_id"`
	Title      string        `json:"title"`
	UploadType string        `json:"upload_type"`
	LinkUrl    *string       `json:"link_url"`
	Notes      *string       `json:"notes"`
	ExtraLinks []byte        `json:"extra_links"`
	TaskID     uuid.NullUUID `json:"task_id"`
	ExamID     uuid.NullUUID `json:"exam_id"`
}

func (q *Queries) UpdateUpload(ctx context.Context, arg UpdateUploadParams) (Upload, error) {
	row := q.db.QueryRow(ctx, updateUpload,
		arg.ID, arg.UserID, arg.Title, arg.UploadType, arg.LinkUrl, arg.Notes, arg.ExtraLinks, arg.TaskID, arg.ExamID,
	)
	var i Upload
	err := row.Scan(
		&i.ID, &i.UserID, &i.CourseID, &i.OrgID, &i.TaskID, &i.ExamID, &i.UploadType, &i.Title,
		&i.OriginalFilename, &i.StoragePath, &i.LinkUrl, &i.Notes, &i.ExtraLinks, &i.FileSize, &i.MimeType,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}
