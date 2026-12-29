import { PublicLayout } from '@/features/public/PublicLayout';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Layers, Shield, Sparkles } from 'lucide-react';

type HighlightTag = 'Fitur' | 'Peningkatan' | 'Perbaikan' | 'Keamanan';

interface ReleaseHighlight {
  tag: HighlightTag;
  text: string;
}

interface ReleaseEntry {
  version: string;
  date: string;
  status: 'Dirilis' | 'Tahap Berikutnya';
  title: string;
  summary: string;
  highlights: ReleaseHighlight[];
}

const TAG_VARIANT: Record<HighlightTag, 'default' | 'secondary' | 'gold' | 'success'> = {
  Fitur: 'default',
  Peningkatan: 'secondary',
  Perbaikan: 'gold',
  Keamanan: 'success',
};

const RELEASES: ReleaseEntry[] = [
  {
    version: 'v1.0.0-sprint1',
    date: '2026-12-28',
    status: 'Dirilis',
    title: 'Fondasi Pleriva: Monorepo, Identitas, dan Sistem Desain Tenang',
    summary:
      'Pembangunan ulang total dari arsitektur lama menuju Go Modular Monolith dan React + TypeScript dengan standar keamanan sesi penuh dan palet hangat akademik.',
    highlights: [
      {
        tag: 'Fitur',
        text: 'Migrasi skema 001_auth_users.sql (users, user_sessions, user_preferences) berbasis PostgreSQL 16 + Goose + SQLC.',
      },
      {
        tag: 'Keamanan',
        text: 'Backend Go (Chi + pgx/v5) dengan cookie HttpOnly, opsi Remember Me 30 hari, proteksi Double-Submit CSRF, serta pembaruan profil dan kata sandi.',
      },
      {
        tag: 'Peningkatan',
        text: 'Sistem token Light Mode (#F7F2EA / #5B2633) & Dark Mode (#181315 / #A34B60) dengan tipografi Instrument Serif, Plus Jakarta Sans, dan penomoran tabular presisi.',
      },
      {
        tag: 'Fitur',
        text: 'Empat halaman publik transparan: Beranda Produk, Status Layanan (/status), Catatan Rilis (/changelog), dan Kebijakan Privasi (/privacy).',
      },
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
      {
        tag: 'Keamanan',
        text: 'Migrasi 002_categories_tasks.sql beserta constraint deadline saling eksklusif, partial unique index, dan filter kepemilikan user_id.',
      },
      {
        tag: 'Fitur',
        text: 'Auto-seed 4 starter categories (Kuliah, Organisasi, Personal, Self-Dev), preset opsional Spiritual (#94576D), arsip kategori, dan soft-delete ke Uncategorized.',
      },
      {
        tag: 'Peningkatan',
        text: 'Header Catat Cepat (+), drawer My Inbox, strip mingguan 7 hari & progress bar harian, serta Detail Tugas (/tasks/:id) lengkap dengan work sessions.',
      },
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
      {
        tag: 'Fitur',
        text: 'Migrasi 003_courses_orgs_uploads.sql beserta Foreign Key tasks ke courses & organisations.',
      },
      {
        tag: 'Fitur',
        text: 'Detail Mata Kuliah 5 tab, Organisasi 3 tab, upload 25 MB + auto-label platform URL, Smart Media Renderer (/materials/:id), dan panel Bank Soal di Detail Tugas.',
      },
      {
        tag: 'Keamanan',
        text: 'Validasi 16 ekstensi berkas + pemeriksaan MIME riil di Go serta streaming terotorisasi inline maupun attachment.',
      },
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
      {
        tag: 'Fitur',
        text: 'Pelacak Kebiasaan biner & terukur dengan multi-log harian, mode Rest Day/Skip Day fleksibel, serta riwayat retroaktif 30 hari.',
      },
      {
        tag: 'Fitur',
        text: 'Rutinitas Mingguan Senin–Minggu dengan pengelompokan harian, warna penanda, dan konversi satu klik ke Task hari ini.',
      },
      {
        tag: 'Peningkatan',
        text: 'Hierarki Goal 2 tingkat (Parent ke Sub-Goal + Milestone) dengan 3 mode progres serta Rencana Bulanan Lazy Creation, progres N/A, dan Carry Forward eksplisit.',
      },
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
      {
        tag: 'Fitur',
        text: 'Migrasi 005_calendar_preferences.sql (personal_events, user_calendar_preferences, serta indeks komposit kalender).',
      },
      {
        tag: 'Fitur',
        text: 'Unified & Category Calendar (Day, Week Time-Blocking Grid, Month Compact Dot Grid), filter multi-select (OR dalam grup, AND antargrup), dan CRUD Acara Pribadi.',
      },
      {
        tag: 'Peningkatan',
        text: 'Full-Page Daily Detail (/calendar/day/:date) yang menjaga konteks kalender asal saat kembali atau refresh, serta Dashboard Ringkas Recharts 7 hari & kategori.',
      },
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
      {
        tag: 'Fitur',
        text: 'Ekspor CSV UTF-8 BOM lengkap dengan ringkasan jumlah record per kategori & 8 cakupan data (/export).',
      },
      {
        tag: 'Fitur',
        text: 'Widget Floating Pleriva AI dengan 5 saran cepat, injeksi konteks PostgreSQL real-time, 6 turn riwayat, Markdown + salin blok kode, dan fallback 4-lapis.',
      },
      {
        tag: 'Peningkatan',
        text: 'Spotlight Onboarding Tour interaktif 6 langkah (Panduan) dari Header Desktop & App Hub Mobile, serta polish Lenis & GSAP di Landing Page.',
      },
      {
        tag: 'Perbaikan',
        text: 'Penyempurnaan responsivitas tab Planner, strip filter mobile Tasks, Month Dot Grid kalender seluler, dan ruang aman widget AI di perangkat layar kecil.',
      },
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
                      <li key={item.text} className="flex items-start gap-2.5 text-sm text-foreground/90">
                        <Badge
                          variant={TAG_VARIANT[item.tag]}
                          className="mt-0.5 shrink-0 px-2 py-0 text-[11px]"
                        >
                          {item.tag}
                        </Badge>
                        <span>{item.text}</span>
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
                <p className="text-sm font-semibold text-foreground">MVP v1.0 Tuntas</p>
                <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                  Seluruh modul inti Sprint 1 hingga 6 telah aktif dan terintegrasi untuk kebutuhan studi harian.
                </p>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="mt-8 flex items-center gap-2 text-xs text-muted-foreground">
          <Layers className="h-3.5 w-3.5" />
          <span>Pembaruan berkelanjutan dicatat transparan di halaman ini.</span>
        </div>
      </section>
    </PublicLayout>
  );
}
