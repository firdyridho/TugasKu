# PLERIVA — ENTITY RELATIONSHIP DIAGRAM (ERD) & SKEMA POSTGRESQL

**Versi:** 1.0 (Sinkron dengan `docs/Pleriva_PRD_v1.0.md`)  
**Database:** PostgreSQL 16+ (`pgx/v5` + SQLC + Goose)  
**Konvensi:** 100% Bahasa Inggris `snake_case`, Primary Key `UUID` (UUIDv7 di Go / `gen_random_uuid()`), `VARCHAR + CHECK` (tanpa native `ENUM`), `archived_at` + soft delete `deleted_at`, serta *Partial Unique Index* `WHERE deleted_at IS NULL`.

---

## 1. Diagram Relasi Utama (Mermaid ERD)

```mermaid
erDiagram
    users ||--o{ user_sessions : "has"
    users ||--|| user_preferences : "has"
    users ||--|| user_calendar_preferences : "has"
    users ||--o{ categories : "owns"
    users ||--o{ tasks : "owns"
    users ||--o{ courses : "owns"
    users ||--o{ organisations : "owns"
    users ||--o{ uploads : "owns"
    users ||--o{ study_questions : "owns"
    users ||--o{ habits : "owns"
    users ||--o{ weekly_routines : "owns"
    users ||--o{ goals : "owns"
    users ||--o{ monthly_plans : "owns"
    users ||--o{ personal_events : "owns"

    categories ||--o{ tasks : "categorizes"
    categories ||--o{ habits : "categorizes"
    categories ||--o{ weekly_routines : "categorizes"
    categories ||--o{ goals : "categorizes"
    categories ||--o{ personal_events : "categorizes"

    tasks ||--o{ task_work_sessions : "scheduled_in"
    tasks ||--o{ task_checklist_items : "has_subtasks"
    tasks ||--o{ uploads : "attachments"
    tasks ||--o{ study_questions : "linked_questions"

    courses ||--o{ tasks : "has_course_tasks"
    courses ||--o{ course_exams : "has_uts_uas"
    courses ||--o{ uploads : "has_materials"
    courses ||--o{ study_questions : "has_question_bank"
    course_exams ||--o{ uploads : "exam_materials"
    course_exams ||--o{ study_questions : "exam_questions"

    organisations ||--o{ tasks : "has_org_tasks"
    organisations ||--o{ org_agendas : "has_agendas"
    organisations ||--o{ org_materials : "has_materials"
    organisations ||--o{ uploads : "has_files"
    organisations ||--o{ study_questions : "has_questions"
    uploads ||--o{ org_materials : "attached_to"
    tasks ||--o{ org_materials : "referenced_by"

    habits ||--o{ habit_schedule_days : "schedule"
    habits ||--o{ habit_schedule_exceptions : "rest_or_skip"
    habits ||--o{ habit_logs : "logs"

    goals ||--o{ goals : "parent_child_max_2"
    goals ||--o{ goal_milestones : "has_milestones"
    goals ||--o{ tasks : "linked_tasks"
    goal_milestones ||--o{ tasks : "linked_tasks"
    goals ||--o{ monthly_goals : "linked_monthly"

    monthly_plans ||--o{ monthly_plan_sections : "has_sections"
    monthly_plans ||--o{ monthly_goals : "has_goals"
    monthly_plan_sections ||--o{ monthly_goals : "groups"
    monthly_goals ||--o{ monthly_goals : "carry_forward_origin"
    monthly_goals ||--o{ monthly_checklist_items : "has_checklists"
    tasks ||--o{ monthly_checklist_items : "linked_source_task"
```

---

## 2. Daftar 5 File Migrasi Goose (`backend/migrations/`)

Urutan file migrasi wajib dijaga agar seluruh *Foreign Key* terbentuk tanpa error:

| Urutan | File Migrasi | Tabel yang Dibuat |
|---|---|---|
| 1 | `001_auth_users.sql` | `users`, `user_sessions`, `user_preferences` |
| 2 | `002_categories_tasks.sql` | `categories`, `tasks`, `task_work_sessions`, `task_checklist_items` |
| 3 | `003_courses_orgs_uploads.sql` | `courses`, `course_exams`, `organisations`, `org_agendas`, `uploads`, `org_materials`, `study_questions` + FK `tasks.course_id`, `tasks.org_id` |
| 4 | `004_habits_goals_monthly.sql` | `habits`, `habit_schedule_days`, `habit_schedule_exceptions`, `habit_logs`, `weekly_routines`, `goals`, `goal_milestones`, `monthly_plans`, `monthly_plan_sections`, `monthly_goals`, `monthly_checklist_items` + FK `tasks.goal_id`, `tasks.milestone_id` |
| 5 | `005_calendar_preferences.sql` | `personal_events`, `user_calendar_preferences` + indeks komposit kalender |

---

## 3. Constraint Kritis & Aturan Integritas PostgreSQL

1. **Isolasi Kepemilikan:** Seluruh tabel utama wajib memiliki `user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE` dan seluruh query SQLC wajib menyertakan `WHERE user_id = $1`.
2. **Tasks (`002_categories_tasks.sql`):**
   * `CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))` — satu tugas tidak boleh sekaligus milik Mata Kuliah dan Organisasi.
   * `CHECK (NOT (due_date IS NOT NULL AND due_at IS NOT NULL))` — deadline tanggal saja (`DATE`) dan tanggal+jam (`TIMESTAMPTZ`) saling eksklusif.
   * `task_work_sessions`: `CHECK (end_at > start_at)`.
3. **Courses, Exams, Uploads & Questions (`003_courses_orgs_uploads.sql`):**
   * `courses`: `CHECK (end_time > start_time)`.
   * `course_exams`: `CREATE UNIQUE INDEX idx_course_exams_unique ON course_exams (course_id, exam_type) WHERE deleted_at IS NULL;` (maksimal 1 UTS & 1 UAS aktif per MK).
   * **Urutan wajib:** `uploads` harus dibuat **sebelum** `org_materials` agar `org_materials.upload_id REFERENCES uploads(id) ON DELETE SET NULL` valid.
   * `study_questions`: `CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))`.
4. **Habits, Weekly Routines, Goals & Monthly (`004_habits_goals_monthly.sql`):**
   * `weekly_routines`: `CHECK (end_time > start_time)`.
   * `monthly_plans`: `CREATE UNIQUE INDEX idx_monthly_plans_unique ON monthly_plans (user_id, year, month) WHERE deleted_at IS NULL;`.
   * `goals`: `manual_progress SMALLINT CHECK (manual_progress BETWEEN 0 AND 100) DEFAULT 0`. Kedalaman *nesting* maksimal 2 tingkat (`parent_goal_id` tidak boleh menunjuk ke goal yang juga punya `parent_goal_id`) divalidasi di Go service layer.
5. **Personal Events (`005_calendar_preferences.sql`):**
   * `CHECK ((is_all_day = TRUE AND event_date IS NOT NULL AND start_at IS NULL AND end_at IS NULL) OR (is_all_day = FALSE AND start_at IS NOT NULL AND end_at IS NOT NULL AND end_at > start_at))`.

---

## 4. Indeks Utama yang Wajib Dibuat

* `users`: `CREATE UNIQUE INDEX idx_users_email_active ON users (email) WHERE deleted_at IS NULL;`
* `tasks`: `(user_id, status) WHERE deleted_at IS NULL`, `(user_id, due_date) WHERE deleted_at IS NULL`, `(user_id, due_at) WHERE deleted_at IS NULL`, `(course_id) WHERE deleted_at IS NULL`, `(org_id) WHERE deleted_at IS NULL`.
* `task_work_sessions`: `(user_id, start_at, end_at)`.
* `org_agendas`: `(user_id, agenda_date) WHERE deleted_at IS NULL`.
* `habit_logs`: `(habit_id, log_date)`.
* `personal_events`: `(user_id, event_date) WHERE deleted_at IS NULL`, `(user_id, start_at, end_at) WHERE deleted_at IS NULL`.

---

## 5. Operasi Wajib Transaksi (`pgx.Tx`)

Operasi berikut **wajib** dibungkus dalam satu transaksi PostgreSQL:
1. **Register user baru:** `INSERT users` + `INSERT user_preferences` + `INSERT user_calendar_preferences` + seed 4 kategori starter (`Kuliah`, `Organisasi`, `Personal`, `Self-Dev`).
2. **Complete task (`POST /api/v1/tasks/:id/complete`):** Update `tasks.status = 'completed'`, `completed_at = NOW()`, lalu update seluruh `task_work_sessions` masa depan (`status = 'planned'` dan `start_at > NOW()`) menjadi `cancelled`.
3. **Convert Inbox to Goal (`POST /api/v1/tasks/:id/convert-to-goal`):** `INSERT goals` + set `archived_at`/`deleted_at` pada task inbox asal.
4. **Monthly Checklist Convert to Task:** `INSERT tasks` + update `monthly_checklist_items.linked_task_id`.
5. **Monthly Goal Carry Forward:** Pastikan `monthly_plans` bulan tujuan ada (lazy create) + kloning `monthly_goals` baru (`origin_monthly_goal_id`) + kloning `monthly_checklist_items` terpilih (tanpa menyalin `linked_task_id`).