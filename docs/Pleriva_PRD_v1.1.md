# PLERIVA — PRODUCT REQUIREMENTS DOCUMENT (PRD)

**Dokumen:** Final PRD / Blueprint Implementasi (*Antigravity AI-Ready — Single Source of Truth*)  
**Versi:** 1.1 (Updated — Native Non-Docker & Phase 2 Sprint Plan — Bahasa Indonesia)  
**Status:** `LOCKED FOR MVP v1.0 & PHASE 2 IMPLEMENTATION — 0 OPEN BLOCKERS`  
**Nama Produk:** Pleriva *(nama & merek dagang sementara)*  
**Platform Utama:** Aplikasi web responsif *mobile-first*  
**Audiens Utama:** Mahasiswa (Ruang Kuliah & Organisasi aktif default, dapat disembunyikan di Pengaturan)  
**Audiens Sekunder:** Individu yang membutuhkan *personal planner* untuk tugas, habit, rutinitas, kalender, dan target  
**Bahasa UI Default:** Bahasa Indonesia *(Bahasa Sistem/Kode/DB/API: 100% Bahasa Inggris `snake_case`)*

---

## 0. Aturan Baca untuk AI Coding Agent (WAJIB)

Dokumen ini adalah **Single Source of Truth** final untuk implementasi **MVP v1.0 (Sprint 1–6)** dan **Phase 2 (Sprint 7–10)** yang menggabungkan fondasi Pleriva (v0.5–v0.9), **adopsi penuh 100% fitur TugasKu**, serta **Kontrak Teknis v1.0–v1.1** secara native di atas tech stack **React + TypeScript + Go + PostgreSQL + Redis 7.0 (Phase 2)**.

### 0.1 Label Keputusan
* **`AGREED`** — Disetujui secara eksplisit. Wajib diimplementasikan sesuai fase rilisnya.
* **`DEFERRED`** — Ditunda ke Phase 2 atau Phase 3 (jangan dibangun di MVP v1.0 kecuali fondasi skemanya).
* **`OUT OF SCOPE`** — Tidak masuk ruang lingkup produk.

### 0.2 Guardrails Keras untuk Antigravity AI Agent
1. **Ikuti Urutan Sprint 1–10 (Bagian 10):** Bangun secara bertahap per sprint (Sprint 1–6 untuk MVP v1.0, lalu Sprint 7–10 untuk Phase 2). Jangan men-generate seluruh modul sekaligus dalam satu langkah.
2. **Backend memegang logika bisnis & otorisasi:** Validasi frontend hanya untuk UX. Setiap query PostgreSQL wajib memfilter kepemilikan `user_id` di backend Go.
3. **Standar Bahasa Sistem vs UI (`AGREED`):** Seluruh nama tabel PostgreSQL, kolom, nilai `CHECK`/enum, struct Go, route API, dan JSON key **wajib Bahasa Inggris (`snake_case`)**. Seluruh teks tampilan UI (label, tombol, pesan error/toast) default **Bahasa Indonesia**.
4. **PostgreSQL adalah satu-satunya *Source of Truth* persisten:** Redis + Asynq baru diaktifkan di Phase 2 (Sprint 10).
5. **Dilarang mutasi diam-diam:** Jangan pernah menggeser deadline otomatis, menjadwal ulang *work session* otomatis, atau *rollover* *monthly goal* otomatis tanpa persetujuan eksplisit pengguna.
6. **Arsitektur Modular Monolith (Go):** Dilarang memperkenalkan microservices, Docker, Kubernetes, Kafka, GraphQL, PHP, MySQL, atau `.htaccess`.
7. **Kredensial & Keamanan:** Seluruh kredensial database, Redis, dan API key LLM wajib dari *environment variables* (dilarang *hardcoded*).
8. **Aturan Git Branching (`main` & `staging` — `BARU v1.1`):** Repository produksi telah aktif menggunakan branch `main`. Setiap perubahan yang selesai dan lolos verifikasi build/test **wajib di-push ke `main` dan `staging`** agar kedua branch selalu sinkron.
9. **Guardrail Infrastruktur Native Non-Docker (`BARU v1.1`):** Deployment berjalan native di **Debian 12 Bookworm 32-bit (`i386` / `GOARCH=386`, Intel Atom 2 thread, RAM 2.0 GiB + ZRAM 50%, Redis 7.0 64 MB)**. Dilarang membuat `Dockerfile` atau `docker-compose.yml`. Seluruh kalkulasi timestamp, ukuran berkas, dan proyeksi jadwal di Go wajib menggunakan `int64` / `time.Time` eksplisit agar aman di 32-bit, serta konfigurasi Redis + Asynq wajib hemat memori (`Concurrency: 2`, payload tipis hanya ID, retensi task selesai singkat).

---

## 1. Visi Produk, Filosofi & Pilar

* **Tagline:** *Organize Today, Build Your Tomorrow.*
* **Filosofi Inti:** *"Your future is worth working for, but your well-being matters too."* (*"Masa depanmu layak diperjuangkan, tetapi dirimu juga layak mendapatkan waktu untuk beristirahat."*)
* **Standar Nada Bahasa:** Suportif, tenang, non-punitif. Dilarang memakai bahasa yang menghakimi, menimbulkan rasa bersalah, atau memberikan diagnosis medis/burnout.
* **Lima Pilar Produk (`AGREED`):**
  1. **Quick Capture** — Catat cepat dalam hitungan detik; rapikan belakangan.
  2. **Realistic Planning** — Bagi pekerjaan ke blok waktu nyata (*Work Sessions*).
  3. **Sustainable Habits** — Konsistensi tanpa hukuman moral saat terlewat.
  4. **Connected Goals** — Hubungkan aktivitas harian & milestone ke target besar.
  5. **Personal Reflection** — Tinjau progres dan berefleksi secara privat.

---

## 2. Glosarium Domain (Penamaan Wajib)

| Istilah | Definisi Resmi | Tidak Boleh Tertukar Dengan |
|---|---|---|
| `task` | Pekerjaan yang ingin diselesaikan (personal, kuliah via `course_id`, organisasi via `org_id`) | `calendar_event` atau `work_session` |
| `inbox` | Item mentah di tabel `tasks` dengan `status = 'inbox'` hasil Quick Capture | Tugas terencana (`todo`) |
| `deadline` | Batas tanggal (`due_date`) atau waktu pasti (`due_at`) penyelesaian (saling eksklusif) | Jadwal `work_session` |
| `work_session` | Blok waktu yang dialokasikan untuk mengerjakan sebuah tugas | `deadline` atau `task` itu sendiri |
| `habit` | Kebiasaan berulang (Binary atau Measurable) dengan pelacakan streak | `weekly_routine` atau `task` |
| `habit_occurrence` | Satu kemunculan terjadwal dari habit harian/hari tertentu | Habit kuota mingguan tanpa hari tetap |
| `weekly_routine` | Jadwal rutin mingguan tetap berjam, berlokasi, & berwarna (adaptasi `schedules` TugasKu) | `habit` (tidak memakai streak) |
| `goal` | Target jangka pendek/panjang (maksimal 2 tingkat: Parent → Child) | `task` |
| `milestone` | Titik pencapaian penting di dalam sebuah `goal` | `goal` utuh |
| `category` | Pengelompokan bidang hidup (*Life Areas*: Kuliah, Organisasi, Personal, Self-Dev, custom) | `source_type` atau `activity_type` |
| `source_type` | Modul pemilik data (`task`, `habit`, `weekly_routine`, `goal`, `academic`, `org_agenda`, `personal_event`) | `category` |
| `activity_type` | Jenis tampilan kalender (`work_session`, `deadline_marker`, `habit_occurrence`, `weekly_routine`, `class_session`, `exam`, `org_agenda`, `milestone`, `personal_event`) | `category` |
| `priority` | Tingkat kepentingan dari pengguna (`low`, `medium`, `high`) | `urgency` (turunan dari deadline) |
| `reflection_entry` | Catatan sesi refleksi privat (termasuk SSCC — Phase 2) | `reflection_template` |
| `personal_note` | Catatan bebas berbasis blok yang privat (Phase 2) | `task` |
| `monthly_plan` | Satu ruang kerja per pengguna per bulan kalender (`YYYY-MM`) | Daftar `goal` global |
| `monthly_goal` | Target di dalam sebuah `monthly_plan` tertentu | Tidak harus turunan `goal` global |
| `carry_forward` | Kloning `monthly_goal` belum selesai ke bulan berikutnya atas persetujuan pengguna | *Rollover* otomatis |

---

## 3. Identitas Visual, Design System, Dark Mode & Global UX Rule — `AGREED`

### 3.1 Arah Visual
* **Fondasi Utama:** **Elegant Editorial** (*whitespace* tenang, hierarki tipografi halus, estetika dewasa).
* **Struktur Tata Letak:** **Modern Productivity OS** (kepadatan informasi jelas, *mobile-first*).
* **Aksen:** **Soft Glassmorphism** selektif hanya untuk *floating surfaces/overlays*. Gunakan gradasi tipis (*subtle tint*) dari `Burgundy`/`Dusty Rose` hanya pada **Welcome Banner Dashboard** dan **tombol tengah `[⊞ Fitur]`** agar tampilan bersih namun tidak membosankan; kartu lain tetap bersih dengan *border* halus dan *whitespace* lega.
* **Aksesibilitas:** Jangan mengandalkan warna saja; target sentuh mobile minimal 44–48px; hormati `prefers-reduced-motion`.

### 3.2 Palet Warna Semantik — Light & Dark Mode (`AGREED — BARU v1.0`)
Mode gelap menggunakan turunan hangat dari `Espresso` dan `Deep Wine` (bukan hitam-abu generik):

| Token Semantik | Light Mode | Dark Mode | Fungsi |
|---|---|---|---|
| `bg-canvas` | `#F7F2EA` (*Cream*) | `#181315` (*Dark Espresso*) | Latar belakang utama halaman |
| `bg-surface` | `#FFFDF9` (*Ivory*) | `#231C1F` (*Warm Charcoal*) | Kartu (*card*), sidebar, bottom nav |
| `bg-elevated` | `#FFFFFF` | `#2D2428` | Modal, *bottom sheet*, dropdown |
| `border-subtle` | `#E8DDD1` (*Sand*) | `#3A2F34` | Garis tepi kartu & pemisah |
| `text-primary` | `#30272A` (*Espresso*) | `#F5EFE8` (*Soft Cream*) | Teks judul & isi utama |
| `text-secondary` | `#6E6166` | `#B8ABA5` (*Warm Taupe*) | Subjudul, tanggal, label metadata |
| `accent-primary` | `#5B2633` (*Burgundy*) | `#A34B60` (*Soft Burgundy*) | CTA utama & tombol aktif *(lolos WCAG AA)* |
| `accent-gold` | `#A9824C` (*Muted Gold*) | `#C9A46C` (*Warm Gold*) | Aksen halus & *Soft Incomplete Badge* |

*Aksen Pendukung:* `Dusty Rose` (`#CBAEAC`), `Sage` (`#A6B1A0`), `Deep Wine` (`#3E1F28`).  
*Warna Semantik:* Success `#577A61`, Warning `#A8752C`, Danger `#AD5656`.

### 3.2.1 Sistem Tipografi (`AGREED — FINAL v1.0`)
Seluruh font dimuat resmi dari **Google Fonts** (`display=swap`) dan dipetakan ke token CSS/Tailwind (`--font-display`, `--font-sans`, `--font-mono`):

| Peran | Font Family | Bobot & Gaya | Token Tailwind | Aturan Pakai Tegas (WAJIB) |
|---|---|---|---|---|
| **Display & Editorial Heading** | **`Instrument Serif`** | Regular (`400`) + *Italic* (`400i`) | `font-display` | Hanya untuk **Logotype `Pleriva.`**, **Hero/Headline Landing Page**, **sapaan Welcome Banner Dashboard** (*"Selamat Pagi, ..."*), dan **Judul Halaman Utama (`H1`)** berukuran `>= 24px`. Gunakan *italic* selektif untuk kata aksen atau tagline. **Dilarang** dipakai pada tombol, input form, navigasi, atau isi daftar tugas. |
| **UI, Body & Navigasi** | **`Plus Jakarta Sans`** | Regular (`400`), Medium (`500`), SemiBold (`600`), Bold (`700`) | `font-sans` *(Default)* | Seluruh antarmuka aplikasi: judul kartu (`H2`/`H3`), navigasi sidebar/footer, label form, tombol CTA, daftar tugas, tabel kalender, notulensi, dan pesan AI chat. |
| **Angka, Jam & Metadata Teknis** | **`JetBrains Mono`** | Regular (`400`), Medium (`500`), SemiBold (`600`) | `font-mono` + `tabular-nums` | Khusus untuk **jam jadwal** (`08:00–10:30`), **countdown ujian/deadline** (`H-3 UTS`), **angka persentase/statistik** (`71%`, `3/5`), **badge tanggal/bulan** (`2026-12-28`), dan **blok kode** di *Pleriva AI*. Wajib sertakan `font-variant-numeric: tabular-nums` agar angka sejajar rapi di tabel & kartu. |

**Skala Ukuran Standar (Mobile → Desktop):**
* **Landing Hero (`font-display`):** `36px / 1.1` (mobile) → `56px / 1.05` (desktop).
* **Page Title / Sapaan Dashboard (`font-display`):** `28px / 1.15` (mobile) → `34px / 1.15` (desktop).
* **Section / Card Title (`font-sans` 600):** `16px–18px / 1.3`.
* **Body & Task Title (`font-sans` 400–500):** `14px–15px / 1.5`.
* **Meta, Badge & Jam (`font-mono` 500):** `11px–13px / 1.3`, *tracking* normal.

### 3.3 Sistem Tema (`AGREED`)
* Mode: **`Light`**, **`Dark`**, dan **`System`** (mengikuti OS; pilihan manual menimpa `System` hingga diubah kembali).

### 3.4 Global UX Rule: *Hard Required* + *Soft Incomplete Badge* (`AGREED — DIPERTAJAM v1.0`)
Berlaku untuk **seluruh form pembuatan item** di Pleriva:
1. **Validasi Blokir (*Hard Required*):** Hanya mewajibkan field paling inti agar pengguna yang buru-buru bisa langsung menyimpan. Tombol *Simpan* tidak aktif sebelum field inti terisi:
   * **Mata Kuliah (`courses`):** `title`, `day_of_week`, `start_time`, `end_time`. *(Opsional: `lecturer`, `room`, `class_code`, `notes`)*.
   * **Organisasi (`organisations`):** `name`. *(Opsional: `org_type`, `description`)*.
   * **Task (`tasks`):** `title`. *(Opsional: `category_id`, `deadline`, `priority`, `description`, `notes`, `submission_location`)*.
   * **Weekly Routine (`weekly_routines`):** `title`, `day_of_week`, `start_time`, `end_time`. *(Opsional: `location`, `description`, `color_hex`)*.
   * **Habit (`habits`):** `title`, `habit_type`, `schedule_type`. *(Opsional: `target_value`, `unit`, `category_id`, `notes`)*.
   * **Goal (`goals`):** `title`, `progress_mode`. *(Opsional: `target_date`, `description`, `parent_goal_id`)*.
2. **Batas Pemicu *Soft Incomplete Badge* (`accent-gold` `#A9824C` / `#C9A46C` — *"Lengkapi detail"*):**
   Agar kartu tidak penuh titik kuning hanya karena kolom catatan bebas (`notes`) kosong, badge hanya muncul jika:
   * **Mata Kuliah:** `lecturer` **atau** `room` kosong.
   * **Organisasi:** `description` kosong.
   * **Task** *(kecuali `status = 'inbox'`)*: `due_date`/`due_at` kosong **dan** `category_id` kosong.
   * **Weekly Routine:** `location` kosong.
   * **Goal:** `target_date` kosong.

### 3.5 Kebijakan Animasi — Polish di Akhir (*Sprint 6*) (`AGREED — BARU v1.0`)
* **Sprint 1–5 (Fokus Fungsi & Stabilitas):** Tidak memasang GSAP/Lenis dulu; cukup gunakan transisi CSS bawaan Tailwind yang ringan (`transition-colors duration-150`, *subtle hover*, state tab aktif).
* **Sprint 6 (Polish Akhir):** Tambahkan animasi selektif di 4 titik:
  1. **Landing Page:** Lenis smooth scroll + GSAP reveal halus per section.
  2. **Micro-interactions:** Efek centang halus (*subtle pop*) saat menyelesaikan Task/Habit dan animasi isi *progress bar* di Dashboard, Goals, & Monthly Plan.
  3. **Permukaan Mengambang:** Transisi halus buka-tutup *bottom sheet* Quick Add, drawer `Pleriva AI`, dan modal *Spotlight Tour*.
  4. **Guardrail:** Wajib menghormati `prefers-reduced-motion` dan **dilarang** memasang animasi berat atau Lenis di dalam daftar tugas panjang maupun grid kalender agar scroll HP tetap instan.

---

## 4. Arsitektur Navigasi, Peta Route React & Dashboard — `AGREED`

### 4.1 Tampilan Mobile (HP)
* **Tanpa Hamburger Sidebar** di mobile.
* **Header Atas (Ringkas):** Maksimal 3 elemen di kanan: tombol **`+` Quick Add**, ikon **Inbox** (dengan badge angka item `status = 'inbox'`), dan **Avatar Profil** (tap menuju Profil/Pengaturan).
* **Footer (*Mobile Bottom Navigation* — 5 Tab dengan Tombol Tengah Menonjol):**
  1. **Home** (`/dashboard`) — Dashboard ringkas.
  2. **Kuliah** (`/courses`) — Daftar Mata Kuliah (*Card* & *Timetable 7-Hari*).
  3. **`[ ⊞ Fitur ]`** (`/hub` — *Elevated Center Button* warna Burgundy `#5B2633`, menonjol setengah keluar dari garis footer) — Membuka halaman **Pusat & Pencarian Fitur (*App Hub*)** berisi: **Quick Toggle Tema (`Light`/`Dark`/`System`)** di bagian atas, kolom cari fitur, kartu akses cepat ke *Organisasi, Habits, Goals, Monthly Plan, Rutinitas Mingguan, Ekspor CSV, Pengaturan Lengkap*, dan tombol *Panduan (Spotlight Tour)*.
  4. **Kalender** (`/calendar`) — Kalender Pleriva (Default Mobile: **`Month` — Compact Dot Grid**, 1 tap tanggal buka Full-Page Daily Detail).
  5. **Planner** (`/planner`) — Ruang kerja terpadu dengan tab cepat ke *Tasks, Habits, Goals, Monthly Plan*.

### 4.2 Tampilan Desktop
* **Persistent Sidebar Kiri:** Dashboard, Organisasi, Kuliah, Planner (*Tasks, Habits, Goals, Monthly Plan, Rutinitas*), Kalender, lalu di bagian bawah: Ekspor Data, Pengaturan, dan Profil + Logout. Footer mobile disembunyikan otomatis.
* **Header Kanan Atas:** Tombol **`+` Quick Add**, ikon **Inbox**, **Quick Toggle Tema** (ikon matahari/bulan), tombol **Panduan**, dan tanggal hari ini.
* **Default Kalender Desktop:** **`Week` (Time-Blocking Grid)**.

### 4.3 Peta Route Frontend React (`AGREED — BARU v1.0`)
* **Publik:** `/`, `/status`, `/changelog`, `/privacy`, `/auth`
* **Aplikasi:** `/dashboard`, `/courses`, `/courses/:id`, `/organisations`, `/organisations/:id`, `/tasks`, `/tasks/:id`, `/materials/:id`, `/planner`, `/goals`, `/goals/:id`, `/monthly/:year/:month`, `/habits`, `/routines`, `/hub`, `/export`, `/settings`
* **Kalender (*Return Context* aman saat refresh):** `/calendar`, `/calendar/category/:categoryId`, dan Full-Page Daily Detail `/calendar/day/:date?from=general|category&category_id=...&view=month|week|day`.

### 4.4 Spesifikasi Dashboard Ringkas & Grafik (`AGREED — BARU v1.0`)
* **Welcome Banner** (sapaan waktu dengan `Instrument Serif` + aksi cepat, dengan *subtle tint* Burgundy/Dusty Rose).
* **4 Kartu Statistik Real-Time:** Organisasi & UKM, Tugas Belum Selesai, Mata Kuliah Aktif, % Tugas Tuntas (angka memakai `JetBrains Mono` + `tabular-nums`).
* **Bar Chart (*Ritme 7 Hari Terakhir*):** Jumlah **Task selesai** (batang `Burgundy`) dan **Habit tercapai** (batang `Sage`) per hari selama 7 hari terakhir.
* **Donut Chart (*Distribusi Tugas Aktif*):** Proporsi tugas aktif (`todo` + `in_progress`) per **Kategori** (`Kuliah`, `Organisasi`, `Personal`, `Self-Dev`, `Uncategorized`) memakai warna masing-masing kategori, dengan angka total tugas aktif di tengah lingkaran.
* **Panel Ringkas:** Jadwal Hari Ini (kelas, sesi, rutinitas, agenda) & maksimal 5 Deadline Terdekat.

---

## 5. Batas Rilis MVP v1.0 vs Phase 2 & 3 — `AGREED`

| Fase Rilis | Modul & Ruang Lingkup |
|---|---|
| **MVP v1.0** | Auth (`HttpOnly` Session + Remember Me 30 hari + Double-Submit CSRF), Profil Mahasiswa, 4 Halaman Publik (`/`, `/status`, `/changelog`, `/privacy`), UX Global (Toast, Confirm Modal, Upload Progress Modal, Top Progress Line, Spotlight Tour 6 langkah), Dashboard Ringkas (Statistik + Bar/Donut Chart + Jadwal Hari Ini + Deadline), Categories (Life Areas + warna default + custom warna), My Inbox (Header) & Tasks Terpadu + 7-Day Week Strip & Progress Bar Harian + Subtask Checklist + Work Sessions + Detail Tugas (`/tasks/:id`), Ruang Kuliah (Card/Timetable, 5 Tab: Tugas, Materi, UTS/UAS, Bank Soal, Riwayat), Ruang Organisasi (3 Tab: Tugas, Notulensi/Materi, Agenda), Upload Berkas 25 MB + Streaming Preview PDF/Gambar/YouTube, Habit Tracker (Binary/Measurable, Rest/Skip Day, Streak, Retroactive 30 hari), Weekly Routines (`+ Jadikan Task Hari Ini`), Goals Workspace (2 tingkat, 3 mode progres), Monthly Planning (Lazy Creation, Sections, Checklist-Task Link, Carry Forward), Kalender Pleriva (Unified + Category, Day/Week/Month, Daily Detail + Return Context), Ekspor CSV (UTF-8 BOM + 8 kolom standar + ringkasan record), dan **Pleriva AI** (Floating widget + PostgreSQL context + arsitektur fallback 4-lapis). |
| **Phase 2** | **Reflection (My Growth — SSCC)** + custom template + auto-save, **Personal Notes (My Growth)** lightweight block editor (`JSONB`), **Recurring Tasks & Calendar Recurrence** (series + exception), **Notifications & Reminders** (aktifkan **Redis + Asynq**), Tampilan Task Kanban & Timeline. |
| **Phase 3** | **Workload Awareness**, **Schedule Recovery**, **Weekly Reset**, **Insights Lanjutan**, Google OAuth, PWA/Offline, Email/Push Reminder. |

---

## 6. Arsitektur Teknis, Struktur Monorepo & Kontrak API — `AGREED`

### 6.1 Core Stack
* **Frontend:** React + TypeScript + Vite + Tailwind CSS + shadcn/ui + Lucide React + TanStack Query + React Hook Form + Zod + Recharts *(GSAP + Lenis dipasang di Sprint 6)*.
* **Backend:** Go (Modular Monolith) + Chi + `pgx/v5` + **SQLC** (`backend/sqlc.yaml`) + **Goose** migrations.
* **Database:** **PostgreSQL** (Single Source of Truth). *(Redis 7.0 + `go-redis` + Asynq aktif di Phase 2)*.
* **Infrastruktur (Native Non-Docker — `DIPERBARUI v1.1`):** Deployment native di Linux (**Debian 12 Bookworm 32-bit `i386`**, Intel Atom 2 thread, RAM 2.0 GiB + ZRAM 50%) — binary Go (`GOOS=linux GOARCH=386`) dijalankan via `systemd`, build statis Vite disajikan oleh **Nginx** (dengan `client_max_body_size 30M;`), PostgreSQL & Redis 7.0 (batas 64 MB) berjalan native, serta Private File Storage lokal di `/srv/apps`.

### 6.2 Struktur Folder Monorepo (`AGREED — DIPERBARUI v1.1`)
```text
pleriva/
├── .github/
│   └── workflows/
│       ├── backend-ci.yml      # Test, vet & build khusus Go (trigger: backend/**)
│       ├── frontend-ci.yml     # Lint, typecheck & build React (trigger: frontend/**)
│       └── deploy.yml          # Pipeline build native (linux/386 + Vite dist) & deploy SSH
├── docs/                       # Dokumentasi produk (Pleriva_PRD_v1.1.md, ERD.md, ADR, dll.)
├── backend/                    # Go Modular Monolith
│   ├── cmd/api/
│   ├── internal/
│   │   ├── modules/
│   │   └── db/sqlc/
│   ├── migrations/             # 001–005 (MVP v1.0) & 006–009 (Phase 2) migrasi Goose PostgreSQL
│   ├── sqlc.yaml               # Konfigurasi YAML khusus SQLC Go
│   └── go.mod
├── frontend/                   # React + Vite + TypeScript
│   ├── src/
│   │   ├── app/
│   │   ├── features/
│   │   ├── components/ui/
│   │   └── lib/api/
│   ├── vite.config.ts          # Dev proxy /api -> http://localhost:8080
│   └── package.json
├── RULES.md                    # Aturan keras AI Coding Agent
└── .env.example                # Template environment variables (DB, Redis, CSRF, LLM API key)
```

### 6.3 Kontrak Respons JSON, Pagination, CSRF & Standar Database (`AGREED — BARU v1.0`)
* **Respons Sukses Seragam:**
  * Objek tunggal: `{ "data": { ... } }`
  * Daftar (*List*) berhalaman: `{ "data": [ ... ], "meta": { "page": 1, "per_page": 20, "total": 45, "total_pages": 3 } }`
  * Aksi tanpa payload (delete/logout): `200 OK` `{ "data": { "status": "ok" } }` atau `204 No Content`.
  * Endpoint daftar (`tasks`, `courses`, `organisations`, `uploads`, `questions`, `habits`) mendukung `?page=1&per_page=20` (maks 100); endpoint rentang waktu (`calendar`) dan agregasi (`dashboard/summary`) mengembalikan `{ "data": ... }` tanpa pagination.
* **Format Error Seragam:** `{ "error": { "code": "VALIDATION_ERROR", "message": "...", "details": [...] } }`.
* **Keamanan CSRF + Vite Proxy:**
  * Pola **Double-Submit Cookie**: `GET /api/v1/auth/csrf` menyetel cookie non-HttpOnly `pleriva_csrf` (`SameSite=Lax`, `Secure` di produksi) dan mengembalikan tokennya; seluruh request mutasi (`POST`, `PUT`, `PATCH`, `DELETE`) dari React wajib mengirim header `X-CSRF-Token`.
  * `frontend/vite.config.ts` mem-proxy `/api` → `http://localhost:8080` agar development lokal berjalan *same-origin*.
* **Standar PostgreSQL:** Primary Key `UUID` (UUIDv7 di Go / `gen_random_uuid()`); enum pakai `VARCHAR(30) NOT NULL CHECK (...)` (bukan native `ENUM`); arsip `archived_at` + soft delete `deleted_at`; seluruh *unique index* wajib **Partial Unique Index** `WHERE deleted_at IS NULL`; tanggal saja `DATE` (`"YYYY-MM-DD"`), waktu presisi `TIMESTAMPTZ` (UTC ISO-8601).

---

## 7. Spesifikasi Aturan Bisnis per Modul (Terkunci 100%)

### 7.1 Autentikasi, Profil Mahasiswa & Pengaturan
* Halaman Login & Register *dual-panel sliding card* (tab selector di mobile), *password visibility toggle*, *4-bar password strength meter*, opsi *"Tetap masuk di perangkat ini"* (**Remember Me 30 hari**, hash SHA-256 di `user_sessions`), `HttpOnly` Cookie (`Secure`, `SameSite=Lax`), dan Double-Submit **CSRF**.
* Validasi password **seragam minimal 8 karakter** saat registrasi & ubah password (wajib verifikasi `old_password`). Logout memakai modal konfirmasi kustom + animasi overlay.
* Profil menyimpan `student_id` (NIM), `major` (Jurusan), `cohort_year` (Angkatan), `email` (*read-only* di pengaturan), `timezone` (default `Asia/Jakarta`), `week_start` (default `monday`), dan toggle sembunyikan Ruang Kuliah & Organisasi.

### 7.2 Tasks, My Inbox, Work Sessions & Halaman Detail Tugas
* **Inbox:** Disimpan di `tasks` dengan `status = 'inbox'`. Mendukung *Convert to Goal* (buat `goals`, lalu arsip/soft-delete item inbox).
* **Satu Tabel Tugas Terpadu:** Mencakup tugas personal, tugas kuliah (`course_id`), dan tugas organisasi (`org_id`) dengan `CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))`. Dilengkapi `notes` dan `submission_location`.
* **Auto-Assign Kategori (`BARU v1.0`):** Membuat Task dari dalam menu **Kuliah** otomatis mengisi `category_id` dengan kategori `Kuliah` milik user; dari menu **Organisasi** otomatis mengisi kategori `Organisasi` (tetap bisa diubah manual).
* **Status, Quick-Cycle & Reopen:** `inbox`, `todo`, `in_progress`, `completed`, `cancelled`. Mendukung **quick-cycle status** (`todo` → `in_progress` → `completed` → `todo`). Reopen mengembalikan status ke `todo`/`in_progress` dan mereset `completed_at = NULL`.
* **Deadline Saling Eksklusif:** `CHECK (NOT (due_date IS NOT NULL AND due_at IS NOT NULL))`.
* **Work Sessions:** Banyak sesi per task (`CHECK (end_at > start_at)`). Overlap menampilkan *warning* non-blocking tapi tetap bisa disimpan. Saat task `completed`, transaksi PostgreSQL otomatis mengubah sesi masa depan `planned` → `cancelled`.
* **Subtask Checklist:** Sederhana (`task_checklist_items`), tidak otomatis menyelesaikan task induk. Tampilan Task v1.0 fokus **Compact List View**.
* **7-Day Week Strip & Progress Bar Harian (Tab *Today* di Planner/Tasks):**
  * Menampilkan **strip 7 hari** (Senin–Minggu) dengan navigasi *Minggu Lalu / Minggu Depan* serta indikator titik status progres harian (belum tuntas vs semua selesai) untuk memilih tanggal cepat.
  * Menampilkan **Progress Bar penyelesaian harian** real-time (dengan *optimistic UI*) saat tugas dicentang selesai.
* **Halaman Detail Tugas (`/tasks/:id`):**
  * Menampilkan breadcrumb & info parent (MK/Organisasi, dosen, kelas), tombol **quick-cycle status**, tombol edit & hapus tugas, deskripsi instruksi, form catatan pribadi pengerjaan (`notes`), checklist subtask, dan penjadwal *Work Sessions*.
  * **Kartu Deadline & Urgensi:** Badge urgensi otomatis (*Terlewat*, *Hari Ini (HH:MM)*, *Besok (HH:MM)*, *N hari lagi*).
  * **Kartu Portal Pengumpulan (`submission_location`):** Deteksi tautan otomatis disertai tombol **Buka Tautan** dan **Salin**.
  * **Panel Bank Soal & Berkas Tertaut:** Menambah soal baru terkait tugas, menautkan/melepas soal latihan mandiri (`link-task`), toggle kunci jawaban, mengunggah berkas baru, atau menautkan materi umum MK yang sudah ada.

### 7.3 Habit Tracker & Weekly Routines
* **Habit:** Binary & Measurable (agregasi banyak log/hari, simpan aktual meski >100%). 3 mode *rest day* (Fixed, Custom weekdays, One-time exception).
* **Edge Case Habit:** Awal minggu default **Senin** (dapat diubah ke Minggu); kuota mingguan dihitung dari **jumlah hari unik**; `Skip Day` memutus streak harian/hari tetap tetapi **tidak memutus `weekly_streak`** selama kuota mingguan tercapai; batas koreksi retroaktif maksimal **30 hari ke belakang** (dilarang log masa depan); kalkulasi ulang streak deterministik dari PostgreSQL.
* **Weekly Routines (`weekly_routines`):** Jadwal rutin mingguan tetap (berjam, berlokasi, berwarna) yang muncul di Kalender & Jadwal Hari Ini, dilengkapi aksi **`+ Jadikan Task Hari Ini`** (`POST /api/v1/weekly-routines/:id/copy-to-task`).

### 7.4 Goals & Monthly Planning
* **Goals:** Maksimal **2 tingkat** (`Parent Goal` → `Child Goal` + `Milestone`). 1 Task → maks 1 Goal (`goal_id`) + opsional 1 Milestone (`milestone_id` milik Goal yang sama). 3 mode progres: `milestone`, `numeric` (`current_value / target_value`), `manual` (0–100%). Mengubah status/arsip/hapus Parent Goal tidak menghapus Child/Task.
* **Monthly Planning:** **Lazy Creation** (`monthly_plans` baru dibuat saat konten pertama ditambahkan). Rumus progres checklist: `Completed Active / Total Active × 100` (`cancelled` & `archived` dikecualikan; tampil **N/A** jika 0 aktif). Pemetaan status Task ↔ Checklist: `inbox`/`todo` → `pending`; `in_progress` → `in_progress`; `completed` → `completed`; `cancelled`/`deleted` → **auto-unlink** (item checklist tetap ada dengan tanda *"Tugas tertaut dibatalkan/dihapus"*). **Carry Forward:** Kloning `monthly_goal` baru (`origin_monthly_goal_id`) + item checklist pilihan pengguna tanpa kloning tautan Task otomatis.

### 7.5 Kalender Pleriva & Kategori
* **Kategori Starter & Warna Default (`DIPERTAJAM v1.0`):**
  * `Kuliah`: `#7773A3` (*Muted Lavender*)
  * `Organisasi`: `#51847C` (*Deep Teal*)
  * `Personal`: `#738C78` (*Sage Green*)
  * `Self-Dev`: `#A9824C` (*Muted Gold*)
  * `Spiritual` *(opsional onboarding)*: `#94576D` (*Muted Berry*)
* Maksimal **1 kategori utama** per item. Arsip kategori tetap menampilkan label di item lama; soft-delete kategori mengubah `category_id` item ke `NULL` (*Uncategorized*).
* **Kalender Unified & Per Kategori:** Agregator tanpa duplikasi data dari Tasks (sesi + deadline), Habits (terjadwal saja), Weekly Routines, Goals (milestone/target date), Kuliah (kelas & UTS/UAS), Agenda Organisasi, dan Personal Events. Masing-masing mendukung **Day, Week, Month** (Mobile default `Month` dot grid; Desktop default `Week`).
* **Full-Page Daily Detail & Filter:** Tap tanggal membuka halaman detail harian penuh dengan tombol kembali yang **mengembalikan konteks kalender asal** (umum vs kategori, view, tanggal, filter). Filter multi-select memakai logika **OR dalam satu grup, AND antargrup**, tersimpan per pengguna di `user_calendar_preferences`.

### 7.6 Ruang Kuliah, Organisasi, Berkas, CSV, Pleriva AI & Halaman Publik (100% Paritas TugasKu)
* **Kuliah:** Card View & Timetable 7-Hari + Live Search. Detail MK 5 Tab:
  1. **Tab Tugas:** Filter status, live search, quick-cycle status, badge jumlah Soal & Berkas, badge urgensi deadline, link portal pengumpulan.
  2. **Tab Materi:** Drag & drop upload 25 MB atau tautan URL + tautkan materi umum ke tugas. Dilengkapi **5 sub-filter**: *Semua*, *Terkait Tugas*, *Materi Umum*, *Paket UTS*, *Paket UAS*.
  3. **Tab UTS & UAS:** Maksimal 1 UTS & 1 UAS per MK, hitung mundur, cakupan ujian, modal *Kelola Isi Paket* (checkbox massal *bulk assign/unlink* materi & soal).
  4. **Tab Bank Soal & Kunci Jawaban:** Tingkat kesulitan (`easy`/`medium`/`hard`), lampiran file/link untuk soal & jawaban, accordion kunci jawaban, tautkan soal mandiri ke tugas, serta **5 sub-filter**: *Semua*, *Terkait Tugas*, *Latihan Mandiri*, *Paket UTS*, *Paket UAS*.
  5. **Tab Riwayat:** Daftar kronologis seluruh unggahan pada MK tersebut.
* **Organisasi:** Daftar Org (`ukm`/`ormawa`/`community`/`other`). Detail Org 3 Tab: **Tugas**, **Materi & Notulensi Rapat** (teks, link, & opsional lampiran file via `uploads`), dan **Agenda & Jadwal** (`meeting`/`event`/`deadline`/`other`, sinkron Kalender).
* **Upload & Detail Materi (`/materials/:id`):**
  * Maks 25 MB, validasi 16 ekstensi (`pdf`, `doc`, `docx`, `ppt`, `pptx`, `xls`, `xlsx`, `jpg`, `jpeg`, `png`, `gif`, `webp`, `mp4`, `mov`, `zip`, `txt`) + real MIME type di Go.
  * **Auto-Label Platform Tautan:** Deteksi otomatis dan beri label untuk *Video YouTube*, *Google Drive*, *Video Loom*, *Google Docs*, *Proyek Canva*, *Desain Figma*, *Repositori GitHub*, atau *Link `<host>`*.
  * YouTube embed 16:9, `extra_links` (`JSONB`), streaming download & preview inline PDF/gambar terotorisasi di Go, serta *Unified Edit Modal*.
* **Ekspor CSV (`GET /api/v1/export/csv` & `/summary`):**
  * UTF-8 BOM (`\xEF\xBB\xBF`), menampilkan **ringkasan jumlah record per kategori** sebelum unduh.
  * **8 Kolom Standar:** `Kategori`, `Judul`, `Sumber`, `Hari / Deadline`, `Jam`, `Tempat / Ruang`, `Status`, `Keterangan`.
  * **Nilai `scope` Valid:** `all`, `tasks`, `courses`, `course_tasks`, `org_tasks`, `org_agendas`, `weekly_routines`, `habits`.
* **Pleriva AI (`POST /api/v1/ai/chat`):**
  * Floating chat widget di kanan bawah, 5 saran cepat (*Jadwal Hari Ini*, *Jadwal Besok*, *Prioritas Deadline*, *Bagi Waktu Organisasi*, *Tanya Apapun / Coding*), menyertakan **6 turn riwayat percakapan**, Markdown renderer (heading, list, blockquote, tabel, code block) + tombol *Salin per blok kode* & *Salin seluruh pesan*.
  * **DB Context Injection:** Mengambil konteks real-time dari PostgreSQL (waktu sistem, profil, jadwal MK, tugas aktif, organisasi & agenda, rutinitas, habit hari ini, goal aktif).
  * **Arsitektur Model & Fallback 4-Lapis (Adaptasi Penuh TugasKu AI):**
    1. **Tier 1 (NVIDIA NIM Primary):** `meta/llama-3.2-11b-vision-instruct` via `https://integrate.api.nvidia.com/v1/chat/completions` (`NVIDIA_API_KEY` dari env variable, `temperature: 0.65`, `top_p: 0.9`, `max_tokens: 1800`, timeout 7 detik).
    2. **Tier 2 (NVIDIA NIM Secondary Fallback):** `openai/gpt-oss-20b` jika Tier 1 gagal (non-200 namun server dapat dijangkau).
    3. **Tier 3A (DB-Aware Rule Engine lokal di Go):** Jika API NVIDIA gagal dan prompt mengandung keyword jadwal/tugas/kuliah/organisasi/hari, backend Go menyusun jawaban terstruktur langsung dari PostgreSQL.
    4. **Tier 3B (Client-Side AI Fallback):** Untuk pertanyaan umum (coding, esai, konsep materi) saat server LLM timeout/tidak terjangkau, backend mengembalikan `need_client_ai: true` beserta `system_prompt` sehingga browser memanggil `https://text.pollinations.ai/` (model `openai`).
  * Post-processing menghapus tag `<think>...</think>` di server & klien.
* **Halaman Publik & UX Global:** Landing Page (Interactive Hero Mockup 4 tab, Bento Grid, Live Uptime & Latency, Scroll Progress Bar, Floating Scroll-to-Top), Status Sistem (`/status` — live `SELECT 1` PostgreSQL + grafik uptime 90 hari + latensi realtime), Changelog (`/changelog` dengan tag kategori), Privacy (`/privacy`), Flash Alert/Toast, Universal Confirm Modal, **Upload Progress Modal** (untuk berkas) + **Top Progress Line** (untuk aksi non-file), & Spotlight Onboarding Tour 6 langkah (`Panduan`).

---

## 8. Spesifikasi Lengkap Tabel PostgreSQL (Siap Goose + SQLC)

Pecah menjadi **5 file migrasi Goose** untuk MVP v1.0 (dilanjutkan `006`–`009` pada Phase 2) di `backend/migrations/`:

### `001_auth_users.sql`
* **`users`**: `id UUID PK`, `full_name VARCHAR(120) NOT NULL`, `email VARCHAR(150) NOT NULL`, `password_hash VARCHAR(255) NOT NULL`, `student_id VARCHAR(30)`, `major VARCHAR(120)`, `cohort_year SMALLINT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Partial unique index `email WHERE deleted_at IS NULL`)*.
* **`user_sessions`**: `id UUID PK`, `user_id UUID FK -> users(id) ON DELETE CASCADE`, `token_hash VARCHAR(64) UNIQUE NOT NULL`, `is_remember_me BOOLEAN DEFAULT FALSE`, `expires_at TIMESTAMPTZ NOT NULL`, `created_at TIMESTAMPTZ`.
* **`user_preferences`**: `user_id UUID PK FK -> users(id) ON DELETE CASCADE`, `timezone VARCHAR(64) DEFAULT 'Asia/Jakarta'`, `theme VARCHAR(10) CHECK (theme IN ('light','dark','system')) DEFAULT 'system'`, `week_start VARCHAR(10) CHECK (week_start IN ('monday','sunday')) DEFAULT 'monday'`, `show_academic_space BOOLEAN DEFAULT TRUE`, `show_org_space BOOLEAN DEFAULT TRUE`, `updated_at TIMESTAMPTZ`.

### `002_categories_tasks.sql`
* **`categories`**: `id UUID PK`, `user_id UUID FK`, `name VARCHAR(80) NOT NULL`, `slug VARCHAR(80)`, `color_hex VARCHAR(7) NOT NULL`, `is_default BOOLEAN DEFAULT FALSE`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`tasks`**: `id UUID PK`, `user_id UUID FK`, `category_id UUID FK -> categories(id) ON DELETE SET NULL`, `course_id UUID NULL`, `org_id UUID NULL`, `goal_id UUID NULL`, `milestone_id UUID NULL`, `title VARCHAR(255) NOT NULL`, `description TEXT`, `notes TEXT`, `submission_location VARCHAR(255)`, `priority VARCHAR(10) CHECK (priority IN ('low','medium','high')) DEFAULT 'medium'`, `status VARCHAR(20) CHECK (status IN ('inbox','todo','in_progress','completed','cancelled')) DEFAULT 'todo'`, `due_date DATE`, `due_at TIMESTAMPTZ`, `completed_at TIMESTAMPTZ`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
  * *Constraints:* `CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))`, `CHECK (NOT (due_date IS NOT NULL AND due_at IS NOT NULL))`.
* **`task_work_sessions`**: `id UUID PK`, `task_id UUID FK -> tasks(id) ON DELETE CASCADE`, `user_id UUID FK`, `start_at TIMESTAMPTZ NOT NULL`, `end_at TIMESTAMPTZ NOT NULL`, `status VARCHAR(20) CHECK (status IN ('planned','completed','cancelled')) DEFAULT 'planned'`, `notes TEXT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`. *(Constraint: `CHECK (end_at > start_at)`)*.
* **`task_checklist_items`**: `id UUID PK`, `task_id UUID FK -> tasks(id) ON DELETE CASCADE`, `title VARCHAR(255) NOT NULL`, `is_completed BOOLEAN DEFAULT FALSE`, `position INT NOT NULL DEFAULT 0`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.

### `003_courses_orgs_uploads.sql` *(Urutan Tabel Diperbaiki v1.0)*
* **`courses`**: `id UUID PK`, `user_id UUID FK`, `title VARCHAR(150) NOT NULL`, `lecturer VARCHAR(120)`, `day_of_week VARCHAR(10) CHECK (day_of_week IN ('monday','tuesday','wednesday','thursday','friday','saturday','sunday')) NOT NULL`, `start_time TIME NOT NULL`, `end_time TIME NOT NULL`, `room VARCHAR(60)`, `class_code VARCHAR(20)`, `notes TEXT`, `color_hex VARCHAR(7)`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Constraint: `CHECK (end_time > start_time)`)*.
* **`course_exams`**: `id UUID PK`, `course_id UUID FK -> courses(id) ON DELETE CASCADE`, `user_id UUID FK`, `exam_type VARCHAR(10) CHECK (exam_type IN ('uts','uas')) NOT NULL`, `title VARCHAR(150) NOT NULL`, `exam_at TIMESTAMPTZ`, `description TEXT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Partial unique index `(course_id, exam_type) WHERE deleted_at IS NULL`)*.
* **`organisations`**: `id UUID PK`, `user_id UUID FK`, `name VARCHAR(150) NOT NULL`, `description TEXT`, `org_type VARCHAR(20) CHECK (org_type IN ('ukm','ormawa','community','other')) DEFAULT 'ukm'`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`org_agendas`**: `id UUID PK`, `org_id UUID FK -> organisations(id) ON DELETE CASCADE`, `user_id UUID FK`, `title VARCHAR(200) NOT NULL`, `description TEXT`, `agenda_date DATE NOT NULL`, `start_time TIME`, `end_time TIME`, `location VARCHAR(200)`, `agenda_type VARCHAR(20) CHECK (agenda_type IN ('meeting','event','deadline','other')) DEFAULT 'event'`, `status VARCHAR(20) CHECK (status IN ('planned','completed')) DEFAULT 'planned'`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`uploads`** *(dibuat sebelum `org_materials`)*: `id UUID PK`, `user_id UUID FK`, `course_id UUID FK -> courses(id) ON DELETE SET NULL`, `org_id UUID FK -> organisations(id) ON DELETE SET NULL`, `task_id UUID FK -> tasks(id) ON DELETE SET NULL`, `exam_id UUID FK -> course_exams(id) ON DELETE SET NULL`, `upload_type VARCHAR(20) CHECK (upload_type IN ('material','question','answer','other')) DEFAULT 'material'`, `title VARCHAR(255) NOT NULL`, `original_filename VARCHAR(255)`, `storage_path VARCHAR(255)`, `link_url TEXT`, `notes TEXT`, `extra_links JSONB DEFAULT '[]'::jsonb`, `file_size BIGINT DEFAULT 0`, `mime_type VARCHAR(120)`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`org_materials`**: `id UUID PK`, `org_id UUID FK -> organisations(id) ON DELETE CASCADE`, `user_id UUID FK`, `task_id UUID FK -> tasks(id) ON DELETE SET NULL`, `upload_id UUID FK -> uploads(id) ON DELETE SET NULL`, `title VARCHAR(255) NOT NULL`, `material_type VARCHAR(20) CHECK (material_type IN ('minutes','material','guide','document','other')) DEFAULT 'minutes'`, `material_date DATE`, `content TEXT`, `link_url TEXT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`study_questions`**: `id UUID PK`, `user_id UUID FK`, `course_id UUID FK -> courses(id) ON DELETE CASCADE`, `org_id UUID FK -> organisations(id) ON DELETE CASCADE`, `task_id UUID FK -> tasks(id) ON DELETE SET NULL`, `exam_id UUID FK -> course_exams(id) ON DELETE SET NULL`, `title VARCHAR(255) NOT NULL`, `question_text TEXT`, `question_file_path VARCHAR(255)`, `question_file_name VARCHAR(255)`, `question_link TEXT`, `answer_text TEXT`, `answer_file_path VARCHAR(255)`, `answer_file_name VARCHAR(255)`, `answer_link TEXT`, `notes TEXT`, `source_ref VARCHAR(255)`, `difficulty VARCHAR(10) CHECK (difficulty IN ('easy','medium','hard')) DEFAULT 'medium'`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Constraint: `CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))`)*.
* **Di akhir `003_courses_orgs_uploads.sql`:** Jalankan `ALTER TABLE tasks` untuk menambahkan Foreign Key `tasks.course_id -> courses(id) ON DELETE CASCADE` dan `tasks.org_id -> organisations(id) ON DELETE CASCADE`.

### `004_habits_goals_monthly.sql`
* **`habits`**: `id UUID PK`, `user_id UUID FK`, `category_id UUID FK -> categories(id) ON DELETE SET NULL`, `title VARCHAR(200) NOT NULL`, `habit_type VARCHAR(20) CHECK (habit_type IN ('binary','measurable')) NOT NULL`, `schedule_type VARCHAR(20) CHECK (schedule_type IN ('daily','selected_days','weekly_quota')) NOT NULL`, `target_value NUMERIC(10,2)`, `unit VARCHAR(40)`, `weekly_quota INT`, `notes TEXT`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`habit_schedule_days`**: `habit_id UUID FK -> habits(id) ON DELETE CASCADE`, `day_of_week VARCHAR(10) NOT NULL`, `is_rest_day BOOLEAN DEFAULT FALSE`, `PRIMARY KEY (habit_id, day_of_week)`.
* **`habit_schedule_exceptions`**: `id UUID PK`, `habit_id UUID FK -> habits(id) ON DELETE CASCADE`, `exception_date DATE NOT NULL`, `exception_type VARCHAR(20) CHECK (exception_type IN ('rest_day','skip_day')) NOT NULL`, `notes TEXT`, `UNIQUE (habit_id, exception_date)`.
* **`habit_logs`**: `id UUID PK`, `habit_id UUID FK -> habits(id) ON DELETE CASCADE`, `user_id UUID FK`, `log_date DATE NOT NULL`, `value NUMERIC(10,2) DEFAULT 1`, `notes TEXT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.
* **`weekly_routines`**: `id UUID PK`, `user_id UUID FK`, `category_id UUID FK -> categories(id) ON DELETE SET NULL`, `title VARCHAR(200) NOT NULL`, `description TEXT`, `day_of_week VARCHAR(10) NOT NULL`, `start_time TIME NOT NULL`, `end_time TIME NOT NULL`, `location VARCHAR(200)`, `routine_type VARCHAR(20) CHECK (routine_type IN ('personal','activity','other')) DEFAULT 'personal'`, `color_hex VARCHAR(7) DEFAULT '#5B2633'`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Constraint: `CHECK (end_time > start_time)`)*.
* **`goals`**: `id UUID PK`, `user_id UUID FK`, `parent_goal_id UUID FK -> goals(id) ON DELETE SET NULL`, `category_id UUID FK -> categories(id) ON DELETE SET NULL`, `title VARCHAR(200) NOT NULL`, `description TEXT`, `goal_type VARCHAR(20) CHECK (goal_type IN ('yearly','semester','monthly','weekly','custom')) DEFAULT 'custom'`, `start_date DATE`, `target_date DATE`, `status VARCHAR(20) CHECK (status IN ('not_started','in_progress','completed','on_hold','cancelled')) DEFAULT 'not_started'`, `progress_mode VARCHAR(20) CHECK (progress_mode IN ('milestone','numeric','manual')) DEFAULT 'milestone'`, `current_value NUMERIC(12,2) DEFAULT 0`, `target_value NUMERIC(12,2)`, `manual_progress SMALLINT CHECK (manual_progress BETWEEN 0 AND 100) DEFAULT 0`, `archived_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`goal_milestones`**: `id UUID PK`, `goal_id UUID FK -> goals(id) ON DELETE CASCADE`, `user_id UUID FK`, `title VARCHAR(200) NOT NULL`, `target_date DATE`, `status VARCHAR(20) CHECK (status IN ('pending','completed','cancelled','archived')) DEFAULT 'pending'`, `position INT DEFAULT 0`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.
* **`monthly_plans`**: `id UUID PK`, `user_id UUID FK`, `year SMALLINT NOT NULL`, `month SMALLINT CHECK (month BETWEEN 1 AND 12) NOT NULL`, `main_focus TEXT`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`. *(Partial unique index `(user_id, year, month) WHERE deleted_at IS NULL`)*.
* **`monthly_plan_sections`**: `id UUID PK`, `monthly_plan_id UUID FK -> monthly_plans(id) ON DELETE CASCADE`, `title VARCHAR(120) NOT NULL`, `position INT DEFAULT 0`.
* **`monthly_goals`**: `id UUID PK`, `monthly_plan_id UUID FK -> monthly_plans(id) ON DELETE CASCADE`, `section_id UUID FK -> monthly_plan_sections(id) ON DELETE SET NULL`, `user_id UUID FK`, `global_goal_id UUID FK -> goals(id) ON DELETE SET NULL`, `origin_monthly_goal_id UUID FK -> monthly_goals(id) ON DELETE SET NULL`, `title VARCHAR(200) NOT NULL`, `notes TEXT`, `target_date DATE`, `status VARCHAR(20) CHECK (status IN ('active','completed','archived','cancelled')) DEFAULT 'active'`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
* **`monthly_checklist_items`**: `id UUID PK`, `monthly_goal_id UUID FK -> monthly_goals(id) ON DELETE CASCADE`, `user_id UUID FK`, `linked_task_id UUID FK -> tasks(id) ON DELETE SET NULL`, `title VARCHAR(255) NOT NULL`, `status VARCHAR(20) CHECK (status IN ('pending','in_progress','completed','cancelled','archived')) DEFAULT 'pending'`, `unlinked_reason VARCHAR(40)`, `position INT DEFAULT 0`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.
* **Di akhir `004_habits_goals_monthly.sql`:** Jalankan `ALTER TABLE tasks` untuk menambahkan Foreign Key `tasks.goal_id -> goals(id) ON DELETE SET NULL` dan `tasks.milestone_id -> goal_milestones(id) ON DELETE SET NULL`.

### `005_calendar_preferences.sql`
* **`personal_events`**: `id UUID PK`, `user_id UUID FK`, `category_id UUID FK -> categories(id) ON DELETE SET NULL`, `title VARCHAR(200) NOT NULL`, `description TEXT`, `location VARCHAR(200)`, `is_all_day BOOLEAN DEFAULT FALSE`, `event_date DATE`, `start_at TIMESTAMPTZ`, `end_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `deleted_at TIMESTAMPTZ`.
  * *Constraint:* `CHECK ((is_all_day = TRUE AND event_date IS NOT NULL AND start_at IS NULL AND end_at IS NULL) OR (is_all_day = FALSE AND start_at IS NOT NULL AND end_at IS NOT NULL AND end_at > start_at))`.
* **`user_calendar_preferences`**: `user_id UUID PK FK -> users(id) ON DELETE CASCADE`, `default_view_mobile VARCHAR(10) DEFAULT 'month'`, `default_view_desktop VARCHAR(10) DEFAULT 'week'`, `saved_filters JSONB DEFAULT '{}'::jsonb`, `updated_at TIMESTAMPTZ`.
* **Indeks Komposit Kalender:** Tambahkan indeks `(user_id, due_date)` pada `tasks`, `(user_id, start_at, end_at)` pada `task_work_sessions` dan `personal_events`, serta `(user_id, agenda_date)` pada `org_agendas`.

---

## 9. Peta Endpoint REST API (`/api/v1`) — `DISINKRONKAN v1.0`

* **Health, CSRF & Auth:** `GET /api/v1/health`, `GET /api/v1/auth/csrf`, `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`, `PATCH /api/v1/users/profile`, `PATCH /api/v1/users/password`, `GET/PATCH /api/v1/users/preferences`.
* **Arsip Seragam (`categories`, `tasks`, `courses`, `organisations`, `habits`, `goals`):** `PATCH /api/v1/{resource}/:id/archive` dengan body `{ "archived": true | false }`.
* **Categories:** `GET/POST /api/v1/categories`, `PATCH/DELETE /api/v1/categories/:id`.
* **Tasks, Inbox & Sessions:** `GET/POST /api/v1/tasks`, `GET/PATCH/DELETE /api/v1/tasks/:id`, `POST /api/v1/tasks/:id/complete`, `POST /api/v1/tasks/:id/reopen`, `POST /api/v1/tasks/:id/convert-to-goal`, `GET/POST /api/v1/tasks/:id/sessions`, `PATCH/DELETE /api/v1/work-sessions/:id`, `POST /api/v1/tasks/:id/checklists`, `PATCH/DELETE /api/v1/task-checklists/:id`.
* **Courses, Exams & Questions:** `GET/POST /api/v1/courses`, `GET/PATCH/DELETE /api/v1/courses/:id`, `PUT /api/v1/courses/:id/exams/:exam_type`, `POST /api/v1/exams/:id/links`, `DELETE /api/v1/exams/:id/links`, `GET/POST /api/v1/questions`, `PATCH/DELETE /api/v1/questions/:id`, `POST /api/v1/questions/:id/link-task`, `GET /api/v1/questions/:id/files/:side/stream?disposition=inline|attachment` (`side = question|answer`).
* **Organisations:** `GET/POST /api/v1/organisations`, `GET/PATCH/DELETE /api/v1/organisations/:id`, `GET/POST /api/v1/organisations/:id/agendas`, `PATCH/DELETE /api/v1/org-agendas/:id`, `GET/POST /api/v1/organisations/:id/materials`, `PATCH/DELETE /api/v1/org-materials/:id`.
* **Uploads & Streaming:** `POST /api/v1/uploads`, `GET/PATCH/DELETE /api/v1/uploads/:id`, `GET /api/v1/uploads/:id/stream?disposition=inline|attachment`, `POST /api/v1/uploads/:id/link-task`.
* **Habits & Weekly Routines:** `GET/POST /api/v1/habits`, `GET/PATCH/DELETE /api/v1/habits/:id`, `POST /api/v1/habits/:id/logs`, `DELETE /api/v1/habit-logs/:id`, `POST /api/v1/habits/:id/exceptions`, `DELETE /api/v1/habit-exceptions/:id`, `GET/POST /api/v1/weekly-routines`, `PATCH/DELETE /api/v1/weekly-routines/:id`, `POST /api/v1/weekly-routines/:id/copy-to-task`.
* **Goals & Monthly Planning:** `GET/POST /api/v1/goals`, `GET/PATCH/DELETE /api/v1/goals/:id`, `POST /api/v1/goals/:id/milestones`, `PATCH/DELETE /api/v1/milestones/:id`, `GET/PATCH /api/v1/monthly-plans/:year/:month`, `GET/POST /api/v1/monthly-plans/:year/:month/sections`, `PATCH/DELETE /api/v1/monthly-sections/:id`, `POST /api/v1/monthly-plans/:year/:month/goals`, `PATCH/DELETE /api/v1/monthly-goals/:id`, `POST /api/v1/monthly-goals/:id/carry-forward`, `POST /api/v1/monthly-goals/:id/checklists`, `PATCH/DELETE /api/v1/monthly-checklists/:id`, `POST /api/v1/monthly-checklists/:id/convert-to-task`, `POST /api/v1/monthly-checklists/:id/link-task`.
* **Calendar, Dashboard, Export & AI:** `GET /api/v1/calendar?start=...&end=...&category_id=...`, `GET/PATCH /api/v1/calendar/preferences`, `GET/POST /api/v1/personal-events`, `PATCH/DELETE /api/v1/personal-events/:id`, `GET /api/v1/dashboard/summary`, `GET /api/v1/export/csv/summary`, `GET /api/v1/export/csv?scope=...`, `POST /api/v1/ai/chat`.

---

## 10. Urutan Build Bertahap (*Sprint Plan 1–10*) untuk Antigravity

### Phase 1 — MVP v1.0 (Sprint 1–6)
1. **Sprint 1 — Fondasi, Auth & Halaman Publik:** Setup monorepo (`docs/`, `RULES.md`, `backend/sqlc.yaml`, `.github/workflows/{backend-ci.yml, frontend-ci.yml, deploy.yml}`), PostgreSQL + Goose (`001_auth_users.sql`) + SQLC, React + Vite Proxy (`/api` → `:8080`) + Tailwind (*Elegant Editorial* Light & Dark Mode tokens + Tipografi `Instrument Serif`, `Plus Jakarta Sans`, `JetBrains Mono`), Auth (`HttpOnly` Session + Remember Me + Double-Submit CSRF + Dual-panel UI + Strength Meter), Profil/Password, UX Global (Toast, Confirm Modal, Top Progress Line, *Soft Incomplete Badge*), dan 4 Halaman Publik (`/`, `/status`, `/changelog`, `/privacy`).
2. **Sprint 2 — Categories, Inbox, Tasks & Work Sessions:** Migrasi `002`, starter categories + warna default + custom warna, Header Quick Add & Inbox, Tasks Terpadu (auto-assign kategori, 7-Day Week Strip & Progress Bar Harian), Subtask Checklist, Detail Tugas (`/tasks/:id` lengkap dengan badge urgensi & portal), dan Work Sessions + overlap warning + auto-cancel saat complete.
3. **Sprint 3 — Ruang Kuliah, Organisasi & Upload 25 MB:** Migrasi `003` (`uploads` sebelum `org_materials` + `ALTER TABLE tasks` FK `course_id`/`org_id`), Daftar MK (Card/Timetable), Detail MK 5 Tab (Tugas, Materi + 5 sub-filter + auto-label platform, UTS/UAS, Bank Soal + 5 sub-filter, Riwayat), Organisasi 3 Tab, Upload 25 MB + Streaming Preview PDF/Gambar/YouTube (termasuk lampiran Bank Soal) + panel Bank Soal & Berkas di `/tasks/:id`.
4. **Sprint 4 — Habit Tracker, Weekly Routines, Goals & Monthly Planning:** Migrasi `004` (+ `ALTER TABLE tasks` FK `goal_id`/`milestone_id`), Habit (Binary/Measurable, Rest/Skip, Streak, Retroaktif 30 hari, hapus exception), Weekly Routines (`Copy to Task`), Goals 2 tingkat + 3 mode progres, Monthly Planning (Lazy Creation, Sections, `main_focus`, Checklist-Task Link, Carry Forward).
5. **Sprint 5 — Kalender Pleriva, Navigasi Mobile/Desktop & Dashboard:** Migrasi `005`, Unified + Category Calendar (Day/Week/Month, Mobile default `Month` dot grid, Desktop default `Week`), Full-Page Daily Detail + Return Context, 5 Tab Footer Mobile (`Home`, `Kuliah`, `[⊞ Fitur]`, `Kalender`, `Planner`), dan Dashboard Ringkas (4 Kartu + Bar Chart 7 Hari + Donut Chart Kategori + Jadwal Hari Ini + Deadline).
6. **Sprint 6 — Ekspor CSV, Pleriva AI, Spotlight Tour, Animasi Polish & Audit:** Ekspor CSV UTF-8 BOM (8 kolom standar + 8 scope + ringkasan record), Widget `Pleriva AI` + PostgreSQL context + arsitektur model & fallback 4-lapis (NVIDIA NIM Llama 3.2 11B → GPT-OSS 20B → DB Rule Engine → Pollinations Client Fallback), Spotlight Onboarding Tour 6 langkah (`Panduan`), **Animasi Polish selektif (GSAP + Lenis di Landing Page, micro-interactions, transisi modal/drawer, hormati `prefers-reduced-motion`)**, serta pengujian end-to-end.

### Phase 2 — My Growth, Recurrence, Multi-View Tasks & Reminders (Sprint 7–10 — `BARU v1.1`)
Seluruh sprint Phase 2 wajib mematuhi aturan infrastruktur native (`GOOS=linux GOARCH=386`, bebas Docker) dan sinkronisasi push ke `main` + `staging`:

7. **Sprint 7 — My Growth: Reflection (SSCC & Custom Template):**
   * **Database & Backend:** Migrasi `006_reflections.sql` (`reflection_templates` dan `reflection_entries` terpisah, filter `user_id`, soft-delete `deleted_at`, partial unique index). Seed template bawaan **SSCC** (*Start, Stop, Continue, Change*) + CRUD template kustom + CRUD entry refleksi privat dengan dukungan *auto-save* (`PATCH`).
   * **Frontend:** Halaman `/growth/reflections`, pemilih template (SSCC & kustom), editor tenang bergaya *Elegant Editorial* dengan indikator *debounced auto-save* (nada bahasa suportif & non-punitif), riwayat refleksi + filter tanggal, serta penambahan grup `MY GROWTH` pada Sidebar Desktop dan kartu akses cepat di `/hub`.
8. **Sprint 8 — My Growth: Personal Notes (`JSONB` Block Editor):**
   * **Database & Backend:** Migrasi `007_personal_notes.sql` (`personal_notes` dengan `content_blocks JSONB`, `category_id`, `is_pinned`, `archived_at`, `deleted_at`). Endpoint CRUD, pin/unpin, arsip seragam (`PATCH /api/v1/notes/:id/archive`), pencarian judul/konten, dan *auto-save*.
   * **Frontend:** Halaman `/growth/notes` & `/growth/notes/:id`, *lightweight block editor* (heading, paragraf, bullet/numbered list, checklist, kutipan, blok kode `JetBrains Mono`, pemisah), fitur pin/arsip, filter kategori, dan pencarian cepat.
9. **Sprint 9 — Recurring Tasks, Calendar Recurrence & Tampilan Task Kanban/Timeline:**
   * **Database & Backend:** Migrasi `008_recurrence.sql` (`recurrence_rules`, `recurrence_exceptions` untuk `tasks` dan `personal_events`). Mesin proyeksi *series + exception* yang aman 32-bit (`int64`/`time.Time`) pada agregator `GET /api/v1/calendar`, serta dukungan aksi edit/lewati *"kejadian ini saja"* vs *"seri ini & seterusnya"* tanpa mutasi diam-diam.
   * **Frontend:** Switcher tampilan pada `/tasks` (**List | Kanban | Timeline**); papan Kanban (pindah status via drag-and-drop di Desktop & tombol aksi cepat di Mobile); tampilan Timeline kronologis; serta pengaturan pengulangan (*harian, mingguan, bulanan, batas akhir*) pada modal Task & Personal Event.
10. **Sprint 10 — Notifications & Reminders (Redis 7.0 + Asynq) & Audit Phase 2:**
    * **Database & Backend:** Migrasi `009_notifications_reminders.sql` (`reminders`, `notifications`, preferensi pengingat). Aktivasi `go-redis` + **Asynq** terhubung ke **Redis 7.0 lokal (batas 64 MB)** dengan konfigurasi hemat resource (`REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` terisolasi, `Concurrency: 2`, payload antrean tipis hanya `reminder_id`, retensi task selesai singkat). Auto-cancel reminder saat task selesai/dihapus, serta endpoint daftar notifikasi, unread count, dan *mark-as-read*.
    * **Frontend & Audit:** Pusat Notifikasi In-App (ikon lonceng + badge angka di Desktop; integrasi rapi di Mobile tanpa melanggar batas 3 ikon Header Atas), pengaturan waktu pengingat pada form Task/Ujian/Agenda, verifikasi kompilasi `GOOS=linux GOARCH=386 go build ./...`, serta **Audit Read-Only + Gap Closure Phase 2**.

---

## 11. Change Log
* **v0.1 – v0.9:** Fondasi Pleriva, migrasi PostgreSQL, batas MVP, standar teknis, Poin 1–6, Global UX Rule, penyeragaman DB/API Inggris `snake_case`, adopsi penuh TugasKu, skema PostgreSQL, peta API, dan Sprint Plan 1–6.
* **v1.0 (Final Locked):** Penambahan lengkap Kontrak Teknis untuk menutup seluruh celah AI: Palet Warna **Dark Mode** (*Elegant Editorial*), **Sistem Tipografi Final (`Instrument Serif` + `Plus Jakarta Sans` + `JetBrains Mono`)**, format respons JSON sukses & pagination seragam, pola **Double-Submit CSRF** + Vite dev proxy, penutupan 5 celah SQL/API, definisi pasti **Bar Chart 7 Hari & Donut Chart Kategori** di Dashboard, batas pemicu *Soft Incomplete Badge* + 5 warna default kategori + auto-assign kategori, struktur monorepo lengkap, peta route React, kebijakan **Animasi Polish di Sprint 6**, serta **paritas penuh 100% detail TugasKu** (Detail Tugas `/tasks/:id`, 7-Day Week Strip & Progress Bar harian, 5 sub-filter MK & auto-label tautan, 8 kolom & scope CSV, arsitektur model AI & fallback 4-lapis, Top Progress Line, serta `ALTER TABLE` FK `tasks` pada migrasi `003` & `004`).
* **v1.1 (Saat Ini):** Menghapus seluruh referensi Docker (`Dockerfile`, `docker-compose.yml`) dan beralih penuh ke spesifikasi deployment native Linux (`Debian 12 Bookworm 32-bit i386`, Atom 2 thread, RAM 2.0 GiB + ZRAM 50%, Nginx `30M`, PostgreSQL, Redis 7.0 64 MB); menambahkan aturan Git branching wajib push ke `main` dan `staging`; serta menambahkan rancangan lengkap **Sprint Phase 2 (Sprint 7–10)** di Bagian 10 tanpa mengubah konten MVP v1.0 lainnya.