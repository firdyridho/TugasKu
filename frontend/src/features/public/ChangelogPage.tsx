import { PublicLayout } from '@/features/public/PublicLayout';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Check, Layers, Shield, Sparkles } from 'lucide-react';

interface ReleaseEntry {
  version: string;
  date: string;
  status: 'Dirilis' | 'Tahap Berikutnya';
  title: string;
  summary: string;
  highlights: string[];
}

const RELEASES: ReleaseEntry[] = [
  {
    version: 'v1.0.0-sprint1',
    date: '2026-12-28',
    status: 'Dirilis',
    title: 'Fondasi Pleriva: Monorepo, Identitas, dan Sistem Desain Tenang',
    summary:
      'Pembangunan ulang total dari arsitektur lama menuju Go Modular Monolith dan React + TypeScript dengan standar keamanan sesi penuh dan palet hangat akademik.',
    highlights: [
      'Migrasi skema 001_auth_users.sql (users, user_sessions, user_preferences) berbasis PostgreSQL 16 + Goose + SQLC.',
      'Backend Go (Chi + pgx/v5) dengan cookie HttpOnly, opsi Remember Me 30 hari, proteksi Double-Submit CSRF, serta pembaruan profil, kata sandi, dan preferensi tema.',
      'Sistem token Light Mode (#F7F2EA / #5B2633) & Dark Mode (#181315 / #A34B60) dengan tipografi Instrument Serif, Plus Jakarta Sans, dan penomoran tabular presisi.',
      'Empat halaman publik transparan: Beranda Produk, Status Layanan (/status), Catatan Rilis (/changelog), dan Kebijakan Privasi (/privacy).',
    ],
  },
  {
    version: 'v1.1.0-sprint2',
    date: '2026-12-29',
    status: 'Dirilis',
    title: 'Categories, My Inbox, Tasks & Work Sessions',
    summary:
      'Ruang kerja harian terstruktur: kategori bidang hidup, penangkap cepat Inbox, daftar tugas kompak dengan strip 7 hari, detail tugas, dan penjadwal blok kerja.',
    highlights: [
      'Migrasi 002_categories_tasks.sql (categories, tasks, task_work_sessions, task_checklist_items) beserta constraint deadline & partial unique index.',
      'Auto-seed 4 starter categories (Kuliah, Organisasi, Personal, Self-Dev), preset opsional Spiritual (#94576D), arsip kategori, dan soft-delete ke Uncategorized.',
      'Header Catat Cepat (+), drawer My Inbox, strip mingguan 7 hari & progress bar harian (optimistic UI), serta halaman Detail Tugas (/tasks/:id) dengan portal pengumpulan dan work sessions.',
    ],
  },
  {
    version: 'v1.2.0-sprint3',
    date: '2026-12-29',
    status: 'Dirilis',
    title: 'Ruang Kuliah, Organisasi & Upload Berkas 25 MB',
    summary:
      'Jadwal mata kuliah & timetable 7 hari, paket UTS/UAS, bank soal & kunci jawaban, notulensi organisasi, serta preview streaming dokumen terotorisasi.',
    highlights: [
      'Migrasi 003_courses_orgs_uploads.sql beserta Foreign Key tasks ke courses & organisations.',
      'Detail Mata Kuliah 5 tab, Organisasi 3 tab, upload 25 MB dengan UploadProgressModal & auto-label tautan platform, Smart Media Renderer (/materials/:id), serta panel Bank Soal & Berkas di Detail Tugas.',
    ],
  },
  {
    version: 'v1.3.0-sprint4',
    date: '2026-12-29',
    status: 'Dirilis',
    title: 'Habit Tracker, Weekly Routines, Goals & Monthly Planning',
    summary:
      'Pelacakan kebiasaan fleksibel, jadwal rutinitas mingguan, hierarki goal 2 tingkat, serta rencana bulanan berbasis Lazy Creation dan Carry Forward.',
    highlights: [
      'Pelacak Kebiasaan biner & terukur dengan multi-log harian, mode Rest Day/Skip Day fleksibel, serta riwayat retroaktif 30 hari.',
      'Rutinitas Mingguan Senin–Minggu dengan pengelompokan harian, warna penanda, dan konversi satu klik ke Task hari ini.',
      'Hierarki Goal 2 tingkat (Parent -> Sub-Goal + Milestone) dengan 3 mode progres dan penautan langsung ke tugas.',
      'Rencana Bulanan dengan Lazy Creation, progres N/A saat 0 item aktif, sinkronisasi status tugas, dan Carry Forward eksplisit.',
    ],
  },
  {
    version: 'v1.4.0-sprint5',
    date: '2026-12-29',
    status: 'Dirilis',
    title: 'Kalender Pleriva, Navigasi Mobile 5-Tab, App Hub & Dashboard Recharts',
    summary:
      'Agregator kalender terpadu 7 sumber tanpa duplikasi, Full-Page Daily Detail dengan pemulihan konteks, navigasi 5-tab seluler dengan App Hub, serta grafik Dashboard real-time.',
    highlights: [
      'Migrasi 005_calendar_preferences.sql (personal_events, user_calendar_preferences, serta indeks komposit kalender).',
      'Unified & Category Calendar (Day, Week Time-Blocking Grid, Month Compact Dot Grid), filter multi-select (OR dalam grup, AND antargrup), dan CRUD Acara Pribadi.',
      'Full-Page Daily Detail (/calendar/day/:date) yang menjaga konteks kalender asal saat kembali atau browser di-refresh.',
      'Dashboard Ringkas real-time dengan 4 kartu statistik, Bar Chart Ritme 7 Hari Terakhir, Donut Chart Distribusi Tugas Aktif, Jadwal Hari Ini, dan 5 Deadline Terdekat.',
    ],
  },
  {
    version: 'v1.5.0-sprint6',
    date: '2026-12-29',
    status: 'Dirilis',
    title: 'MVP v1.0 Lengkap: Ekspor CSV, Pleriva AI 4-Lapis, Spotlight Tour & Polish',
    summary:
      'Penutup MVP v1.0 dengan ekspor CSV UTF-8 BOM (8 kolom & 8 scope), asisten Pleriva AI kontekstual 4-lapis, panduan tur 6 langkah, serta animasi polish selektif.',
    highlights: [
      'Ekspor CSV UTF-8 BOM lengkap dengan ringkasan jumlah record per kategori & 8 cakupan data (/export).',
      'Widget Floating Pleriva AI dengan 5 saran cepat, injeksi konteks PostgreSQL real-time, 6 turn riwayat, Markdown + salin blok kode, dan arsitektur fallback 4-lapis (NVIDIA NIM -> GPT-OSS -> Rule Engine -> Client Fallback).',
      'Spotlight Onboarding Tour interaktif 6 langkah (Panduan) yang dapat diakses dari Header Desktop dan App Hub Mobile.',
      'Polish animasi selektif menggunakan Lenis & GSAP di Landing Page, micro-interactions penyelesaian Task/Habit & progress bar, serta transisi halus permukaan mengambang.',
    ],
  },
];

export function ChangelogPage() {
  return (
    <PublicLayout>
      <section className="mx-auto max-w-4xl px-4 py-14 sm:px-6 lg:py-20">
        <div className="space-y-3 pb-6">
          <h1 className="font-display text-4xl tracking-tight text-foreground sm:text-5xl">
            Catatan Rilis
          </h1>
          <p className="max-w-2xl text-base text-muted-foreground">
            Rekam jejak pengembangan Pleriva dari fondasi keamanan hingga modul produktivitas harian mahasiswa.
          </p>
        </div>

        <div className="mt-10 space-y-6">
          {RELEASES.map((release) => {
            const isReleased = release.status === 'Dirilis';
            return (
              <Card key={release.version} className={isReleased ? 'border-primary/30' : 'opacity-90'}>
                <CardHeader>
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <Badge variant={isReleased ? 'default' : 'outline'} className="font-mono tabular-nums"> {/* taste-skill-ignore */}
                        {release.version}
                      </Badge>
                      <span className="font-mono text-xs tabular-nums text-muted-foreground"> {/* taste-skill-ignore */}
                        {release.date}
                      </span>
                    </div>
                    <Badge variant={isReleased ? 'success' : 'gold'}>
                      {release.status}
                    </Badge>
                  </div>
                  <CardTitle className="pt-2 text-xl">{release.title}</CardTitle>
                  <CardDescription className="text-sm leading-relaxed">
                    {release.summary}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <ul className="space-y-2.5">
                    {release.highlights.map((item) => (
                      <li key={item} className="flex items-start gap-2.5 text-sm text-foreground/90">
                        {isReleased ? (
                          <Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                        ) : (
                          <Layers className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                        )}
                        <span>{item}</span>
                      </li>
                    ))}
                  </ul>
                </CardContent>
              </Card>
            );
          })}
        </div>

        <div className="mt-10 grid gap-4 sm:grid-cols-2">
          <Card className="bg-surface">
            <CardContent className="flex items-start gap-3 p-5">
              <Shield className="mt-0.5 h-5 w-5 shrink-0 text-primary" />
              <div>
                <p className="text-sm font-semibold text-foreground">Migrasi Terkontrol</p>
                <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                  Setiap perubahan skema basis data dicatat lewat file migrasi Goose bernomor urut dengan rollback yang jelas.
                </p>
              </div>
            </CardContent>
          </Card>
          <Card className="bg-surface">
            <CardContent className="flex items-start gap-3 p-5">
              <Sparkles className="mt-0.5 h-5 w-5 shrink-0 text-primary" />
              <div>
                <p className="text-sm font-semibold text-foreground">Fokus pada Kejelasan</p>
                <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                  Antarmuka bebas elemen berisik agar jadwal kuliah, tugas, dan agenda organisasi selalu terbaca cepat.
                </p>
              </div>
            </CardContent>
          </Card>
        </div>
      </section>
    </PublicLayout>
  );
}
