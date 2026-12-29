-- ============================================================================
-- COURSES & EXAMS
-- ============================================================================

-- name: ListCoursesByUser :many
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
  c.title ASC;

-- name: GetCourseByID :one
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
LIMIT 1;

-- name: CreateCourse :one
INSERT INTO courses (
    id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateCourse :one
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
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveCourse :one
UPDATE courses
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, title, lecturer, day_of_week, start_time, end_time, room, class_code, notes, color_hex, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteCourse :execrows
UPDATE courses
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListExamsByCourse :many
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE course_id = $1 AND user_id = $2 AND deleted_at IS NULL
ORDER BY exam_type ASC;

-- name: GetExamByID :one
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: GetExamByCourseAndType :one
SELECT id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at
FROM course_exams
WHERE course_id = $1 AND user_id = $2 AND exam_type = $3 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateCourseExam :one
INSERT INTO course_exams (id, course_id, user_id, exam_type, title, exam_at, description)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at;

-- name: UpdateCourseExam :one
UPDATE course_exams
SET title = $3,
    exam_at = $4,
    description = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, course_id, user_id, exam_type, title, exam_at, description, created_at, updated_at, deleted_at;

-- name: LinkUploadsToExam :exec
UPDATE uploads
SET exam_id = $2,
    updated_at = NOW()
WHERE user_id = $1 AND deleted_at IS NULL AND id = ANY($3::uuid[]);

-- name: UnlinkUploadsFromExam :exec
UPDATE uploads
SET exam_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND exam_id = $2 AND deleted_at IS NULL AND id = ANY($3::uuid[]);

-- name: LinkQuestionsToExam :exec
UPDATE study_questions
SET exam_id = $2,
    updated_at = NOW()
WHERE user_id = $1 AND deleted_at IS NULL AND id = ANY($3::uuid[]);

-- name: UnlinkQuestionsFromExam :exec
UPDATE study_questions
SET exam_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND exam_id = $2 AND deleted_at IS NULL AND id = ANY($3::uuid[]);

-- ============================================================================
-- ORGANISATIONS, AGENDAS & MATERIALS
-- ============================================================================

-- name: ListOrganisationsByUser :many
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
ORDER BY o.created_at DESC;

-- name: GetOrganisationByID :one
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
LIMIT 1;

-- name: CreateOrganisation :one
INSERT INTO organisations (id, user_id, name, description, org_type)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateOrganisation :one
UPDATE organisations
SET name = $3,
    description = $4,
    org_type = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveOrganisation :one
UPDATE organisations
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, description, org_type, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteOrganisation :execrows
UPDATE organisations
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListOrgAgendasByOrg :many
SELECT id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
FROM org_agendas
WHERE org_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
  AND ($3::TEXT IS NULL OR agenda_type = $3)
  AND ($4::TEXT IS NULL OR status = $4)
ORDER BY agenda_date ASC, start_time ASC NULLS LAST, created_at DESC;

-- name: GetOrgAgendaByID :one
SELECT id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at
FROM org_agendas
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateOrgAgenda :one
INSERT INTO org_agendas (id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at;

-- name: UpdateOrgAgenda :one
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
RETURNING id, org_id, user_id, title, description, agenda_date, start_time, end_time, location, agenda_type, status, created_at, updated_at, deleted_at;

-- name: SoftDeleteOrgAgenda :execrows
UPDATE org_agendas
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListOrgMaterialsByOrg :many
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
ORDER BY COALESCE(om.material_date, om.created_at::DATE) DESC, om.created_at DESC;

-- name: GetOrgMaterialByID :one
SELECT id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at
FROM org_materials
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateOrgMaterial :one
INSERT INTO org_materials (id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at;

-- name: UpdateOrgMaterial :one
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
RETURNING id, org_id, user_id, task_id, upload_id, title, material_type, material_date, content, link_url, created_at, updated_at, deleted_at;

-- name: SoftDeleteOrgMaterial :execrows
UPDATE org_materials
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- ============================================================================
-- UPLOADS & STUDY QUESTIONS
-- ============================================================================

-- name: ListUploadsByUser :many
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
LIMIT $2 OFFSET $3;

-- name: CountUploadsByUser :one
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
  );

-- name: GetUploadByID :one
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
LIMIT 1;

-- name: CreateUpload :one
INSERT INTO uploads (
    id, user_id, course_id, org_id, task_id, exam_id, upload_type, title,
    original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at;

-- name: UpdateUpload :one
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
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at;

-- name: LinkUploadToTask :one
UPDATE uploads
SET task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, upload_type, title, original_filename, storage_path, link_url, notes, extra_links, file_size, mime_type, created_at, updated_at, deleted_at;

-- name: SoftDeleteUpload :execrows
UPDATE uploads
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListStudyQuestionsByUser :many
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
LIMIT $2 OFFSET $3;

-- name: CountStudyQuestionsByUser :one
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
  );

-- name: GetStudyQuestionByID :one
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
LIMIT 1;

-- name: CreateStudyQuestion :one
INSERT INTO study_questions (
    id, user_id, course_id, org_id, task_id, exam_id, title,
    question_text, question_file_path, question_file_name, question_link,
    answer_text, answer_file_path, answer_file_name, answer_link,
    notes, source_ref, difficulty
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
)
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at;

-- name: UpdateStudyQuestion :one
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
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at;

-- name: LinkQuestionToTask :one
UPDATE study_questions
SET task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, course_id, org_id, task_id, exam_id, title, question_text, question_file_path, question_file_name, question_link, answer_text, answer_file_path, answer_file_name, answer_link, notes, source_ref, difficulty, created_at, updated_at, deleted_at;

-- name: SoftDeleteStudyQuestion :execrows
UPDATE study_questions
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;
