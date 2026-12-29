import { Link } from 'react-router-dom';
import { ArrowRight, CheckSquare, Compass, SlidersHorizontal } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useAuthMe } from '@/lib/api/auth';
import { useInboxCount } from '@/lib/api/tasks';

function getGreeting(): string {
  const hour = new Date().getHours();
  if (hour >= 4 && hour < 11) return 'Selamat Pagi';
  if (hour >= 11 && hour < 15) return 'Selamat Siang';
  if (hour >= 15 && hour < 18) return 'Selamat Sore';
  return 'Selamat Malam';
}

export function DashboardSprint1Placeholder() {
  const { data } = useAuthMe();
  const { data: inboxData } = useInboxCount();
  const firstName = data?.user?.full_name?.split(' ')[0] ?? 'Mahasiswa';

  return (
    <div className="space-y-6">
      {/* Welcome Banner with allowed subtle Burgundy/Dusty Rose tint */}
      <section className="rounded-xl border border-subtle bg-gradient-to-br from-burgundy/10 via-surface to-dusty-rose/15 p-6 md:p-8">
        <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center">
          <div className="space-y-1.5">
            <h1 className="font-display text-3xl text-ink md:text-4xl">
              {getGreeting()}, <span className="italic">{firstName}</span>.
            </h1>
            <p className="max-w-xl text-sm leading-relaxed text-ink-secondary">
              Masa depanmu layak diperjuangkan, tetapi dirimu juga layak mendapatkan waktu untuk
              beristirahat. Ruang Tugas, Kuliah, Organisasi, Habits, Goals, dan Rencana Bulanan Anda sudah aktif.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button asChild>
              <Link to="/tasks">
                <CheckSquare className="h-4 w-4" strokeWidth={1.75} />
                <span>Buka Ruang Tugas</span>
              </Link>
            </Button>
            <Button asChild variant="outline">
              <Link to="/planner">
                <Compass className="h-4 w-4" strokeWidth={1.75} />
                <span>Planner</span>
              </Link>
            </Button>
          </div>
        </div>
      </section>

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center justify-between text-base">
              <span>Tugas, Inbox & Work Sessions</span>
              <span className="font-mono text-xs tabular-nums text-burgundy">
                {inboxData?.count ?? 0} di Inbox
              </span>
            </CardTitle>
            <CardDescription>
              Kelola daftar tugas harian, strip 7 hari, subtask checklist, portal pengumpulan,
              serta penjadwal blok kerja dari satu tempat.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-between pt-2 text-sm">
            <Link
              to="/tasks"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Kelola Tugas</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
            <Link
              to="/settings?tab=categories"
              className="inline-flex items-center gap-1 text-xs text-ink-secondary hover:text-ink"
            >
              <SlidersHorizontal className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Atur Kategori</span>
            </Link>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Ruang Kuliah & Organisasi</CardTitle>
            <CardDescription>
              Kelola jadwal 7 hari, paket UTS/UAS, bank soal & kunci jawaban, notulensi rapat,
              serta unggahan materi hingga 25 MB.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap items-center gap-4 pt-2 text-sm">
            <Link
              to="/courses"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Kuliah</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
            <Link
              to="/organisations"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Organisasi</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Kebiasaan &amp; Rutinitas Mingguan</CardTitle>
            <CardDescription>
              Lacak habit biner &amp; terukur, rest day fleksibel, riwayat 30 hari, serta rutinitas
              tetap Senin–Minggu yang bisa disalin jadi tugas hari ini.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap items-center gap-4 pt-2 text-sm">
            <Link
              to="/habits"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Habits</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
            <Link
              to="/routines"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Rutinitas</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Tujuan &amp; Rencana Bulanan</CardTitle>
            <CardDescription>
              Susun Goal &amp; Milestone 2 tingkat serta rencana bulanan dengan Lazy Creation,
              Carry Forward eksplisit, dan sinkronisasi status ke tugas.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap items-center gap-4 pt-2 text-sm">
            <Link
              to="/goals"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Goals</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
            <Link
              to="/monthly"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Buka Rencana Bulanan</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
