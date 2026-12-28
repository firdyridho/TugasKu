import { Link } from 'react-router-dom';
import { ArrowRight, Settings, ShieldCheck } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useAuthMe } from '@/lib/api/auth';

function getGreeting(): string {
  const hour = new Date().getHours();
  if (hour >= 4 && hour < 11) return 'Selamat Pagi';
  if (hour >= 11 && hour < 15) return 'Selamat Siang';
  if (hour >= 15 && hour < 18) return 'Selamat Sore';
  return 'Selamat Malam';
}

export function DashboardSprint1Placeholder() {
  const { data } = useAuthMe();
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
              beristirahat. Fondasi akun dan sesi Pleriva Anda aktif.
            </p>
          </div>
          <Button asChild>
            <Link to="/settings">
              <Settings className="h-4 w-4" strokeWidth={1.75} />
              <span>Pengaturan Akun</span>
            </Link>
          </Button>
        </div>
      </section>

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <ShieldCheck className="h-4 w-4 text-success" strokeWidth={1.75} />
              <span>Sesi Terautentikasi</span>
            </CardTitle>
            <CardDescription>
              Autentikasi cookie HttpOnly, token CSRF, profil mahasiswa, dan preferensi tema sudah
              siap digunakan.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-between pt-2 text-sm">
            <span className="text-ink-secondary">{data?.user?.email}</span>
            <Link
              to="/settings"
              className="inline-flex items-center gap-1 font-semibold text-burgundy hover:underline"
            >
              <span>Kelola Profil</span>
              <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Link>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Tahap Pembangunan Berikutnya</CardTitle>
            <CardDescription>
              Modul Tasks & Inbox (Sprint 2), Ruang Kuliah & Organisasi (Sprint 3), Habit & Goals
              (Sprint 4), dan Kalender + Grafik Dashboard (Sprint 5) akan ditambahkan bertahap.
            </CardDescription>
          </CardHeader>
          <CardContent className="pt-2">
            <span className="font-mono text-xs tabular-nums text-ink-secondary">
              Fondasi Sprint 1 aktif — v1.0.0
            </span>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
