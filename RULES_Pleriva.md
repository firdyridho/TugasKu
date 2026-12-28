# PLERIVA — AI AGENT RULES (WAJIB DIPATUHI)

Aturan ini berlaku mutlak bagi **Antigravity AI Agent** dan seluruh asisten AI yang bekerja di repositori ini. Baca bersama `docs/Pleriva_PRD_v1.0.md` dan `docs/ERD.md` sebelum menulis kode apa pun.

## 1. Aturan Git & Branching (KRITIS)

1. **DILARANG KERAS `commit` atau `push` ke branch `main`.** Branch `main` adalah produksi live.

2. **Seluruh pekerjaan wajib dilakukan dan di-push ke branch `staging`** (atau feature branch turunan `staging` yang di-merge ke `staging`).

3. Selalu cek branch aktif (`git branch --show-current`) sebelum menjalankan perintah `git commit` atau `git push`.

4. Dilarang menjalankan `git push --force`, `git reset --hard` pada commit yang sudah di-push, atau menghapus tag arsip `v2.10.0-tugasku-php`.

5. Gunakan format pesan commit yang jelas (Conventional Commits), contoh: `feat(auth): implement double-submit csrf and cookie session`.

## 2. Aturan UI/UX & Anti-AI-Slop (KRITIS)

1. **DILARANG menggunakan Emoji di mana pun pada UI** (contoh: 🔥, ✨, ❤️, 🚀, ✅, 📅, 🎯, dll.) — termasuk di tombol, heading, label navigasi, kartu statistik, *empty state*, toast notification, maupun modal.

   * **Wajib** gunakan ikon dari **`lucide-react`** dengan ketebalan garis konsisten (`strokeWidth={1.75}` atau `1.5`).

2. **Wajib menggunakan komponen `shadcn/ui`** sebagai fondasi seluruh elemen antarmuka (Button, Card, Dialog, Sheet, Tabs, Input, Select, DropdownMenu, Toast/Sonner, Skeleton). Dilarang memasang library UI lain (MUI, AntD, Chakra) atau menulis komponen modal/dropdown mentah dari nol jika sudah ada di `shadcn/ui`.

3. **DILARANG menghasilkan *AI Slop*:**

   * Jangan memenuhi kartu dengan deretan *pill badge* dekoratif yang tidak perlu (misal badge *"AI Powered"*, *"New"*, *"Active"*, *"Pro"* yang tidak fungsional).

   * Jangan menggunakan gradien neon/ungu-biru generik, *glowing shadow* berlebihan, atau kartu *glassmorphism* di semua tempat.

   * Jangan menulis copy klise ala AI (seperti *"Supercharge your productivity"*, *"Unlock your full potential"*, atau kalimat motivasi berlebihan). Gunakan Bahasa Indonesia yang tenang, ringkas, suportif, dan langsung pada intinya.

   * Jangan menumpuk semua data di Dashboard. Dashboard wajib ringkas (*mobile-first*).

4. **Wajib patuhi Design System Pleriva (`PRD Bagian 3`):**

   * Gunakan persis token warna Light Mode (`Cream #F7F2EA`, `Ivory #FFFDF9`, `Burgundy #5B2633`, `Muted Gold #A9824C`, `Espresso #30272A`, `Sand #E8DDD1`) dan Dark Mode (`#181315`, `#231C1F`, `#2D2428`, `#3A2F34`, `#F5EFE8`, `#B8ABA5`, `#A34B60`, `#C9A46C`).

   * Gradasi tipis (*subtle tint*) hanya boleh dipakai di **Welcome Banner Dashboard** dan **tombol tengah Footer HP `[⊞ Fitur]`**.

   * Tipografi wajib: **`Instrument Serif`** (hanya Logotype, Hero, Sapaan Dashboard, `H1 >= 24px`), **`Plus Jakarta Sans`** (seluruh UI & body), dan **`JetBrains Mono`** + `tabular-nums` (khusus jam, countdown, persentase, angka statistik, tanggal badge, dan blok kode).

5. **Wajib terapkan Global UX Rule (`PRD Bagian 3.4`):**

   * Form hanya memblokir field *Hard Required*. Field opsional tidak boleh memblokir simpan.

   * Tampilkan *Soft Incomplete Badge* (`accent-gold`, *"Lengkapi detail"*) **hanya** pada pemicu yang tertulis di PRD Bagian 3.4 (bukan karena `notes` kosong).

6. **Kebijakan Animasi:**

   * **Sprint 1–5:** DILARANG memasang GSAP atau Lenis. Pakai transisi CSS Tailwind ringan saja (`transition-colors duration-150`).

   * **Sprint 6:** Baru pasang GSAP + Lenis secara selektif (Landing Page, micro-interactions, modal/drawer) dengan wajib menghormati `prefers-reduced-motion`.

## 3. Aturan Arsitektur, Backend & Database

1. **Ikuti Sprint Plan 1–6 secara berurutan (`PRD Bagian 10`).** Jangan melompat ke sprint berikutnya sebelum sprint aktif selesai, bisa dijalankan, dan lulus verifikasi.

2. **Standar Bahasa Sistem vs UI:**

   * **100% Bahasa Inggris `snake_case`** untuk nama tabel PostgreSQL, kolom, nilai `CHECK`, struct Go, route API, dan JSON key.

   * **Bahasa Indonesia** untuk seluruh teks tampilan UI.

3. **Stack Mutlak:** React + TypeScript + Vite + Tailwind + shadcn/ui + TanStack Query + React Hook Form + Zod (Frontend); Go Modular Monolith + Chi + `pgx/v5` + SQLC + Goose + PostgreSQL (Backend).

   * **DILARANG** membawa kode PHP, MySQL, `.htaccess`, microservices, GraphQL, atau ORM berat (seperti GORM) ke proyek ini.

   * Redis + Asynq **tidak** dipasang di MVP v1.0 (baru aktif di Phase 2).

4. **Standar PostgreSQL (`docs/ERD.md`):**

   * Primary Key wajib `UUID` (UUIDv7 di Go / `gen_random_uuid()`).

   * Gunakan `VARCHAR + CHECK (...)`, **dilarang** memakai native PostgreSQL `CREATE TYPE ... AS ENUM`.

   * Wajib pisahkan `DATE` (tanggal saja) dan `TIMESTAMPTZ` (waktu presisi UTC).

   * Wajib pakai *Partial Unique Index* `WHERE deleted_at IS NULL` untuk tabel dengan soft delete.

5. **Keamanan & Kontrak API:**

   * Setiap query di backend wajib memfilter `user_id` dari sesi terautentikasi.

   * Autentikasi memakai `HttpOnly` Cookie Session + **Double-Submit CSRF** (`GET /api/v1/auth/csrf`, cookie `pleriva_csrf`, header `X-CSRF-Token`).

   * Seluruh respons API wajib mengikuti format seragam `{ "data": ..., "meta": ... }` dan `{ "error": { "code", "message", "details" } }`.

   * Seluruh file upload & preview inline PDF/gambar wajib melalui endpoint Go terotorisasi (`/stream?disposition=inline|attachment`).

   * Dilarang *hardcode* kredensial database, secret, atau API key LLM di dalam kode.

6. **Dilarang Mutasi Diam-Diam:** Jangan pernah menggeser deadline otomatis, menjadwal ulang *work session* otomatis, atau *rollover* *monthly goal* otomatis tanpa aksi dan konfirmasi eksplisit pengguna.

## 4. Aturan Komunikasi & Eksekusi Agent

1. Sebelum menulis kode di setiap sprint, tampilkan terlebih dahulu **rencana file yang akan dibuat/diubah** secara ringkas.

2. Jika menemukan ketidaksesuaian atau detail yang belum jelas, **tanyakan terlebih dahulu** — jangan mengarang fitur, status, atau skema tabel di luar `docs/Pleriva_PRD_v1.0.md`.

3. Setelah menyelesaikan satu sprint, jalankan pengecekan build/test (`go test ./...`, `npm run build`, dan cek migrasi Goose) sebelum melapor selesai.