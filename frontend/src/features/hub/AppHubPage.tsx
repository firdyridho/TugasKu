import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Bell,
  BookMarked,
  BookOpen,
  Calendar,
  CalendarClock,
  CalendarRange,
  CheckSquare,
  Compass,
  Download,
  FileText,
  Flame,
  HelpCircle,
  Monitor,
  Moon,
  Search,
  Settings,
  Sun,
  Target,
  Users,
} from 'lucide-react';
import { useTheme, type ThemeMode } from '@/components/common/ThemeProvider';
import { useSpotlightTour } from '@/features/tour/SpotlightTourModal';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useAuthMe } from '@/lib/api/auth';
import { useUnreadNotificationCount } from '@/lib/api/notifications';
import { useUpdatePreferences } from '@/lib/api/users';
import { cn } from '@/lib/utils';

interface HubFeatureItem {
  id: string;
  title: string;
  description: string;
  to?: string;
  icon: typeof BookOpen;
  keywords: string;
  badge?: string;
  hidden?: boolean;
  onAction?: () => void;
}

export function AppHubPage() {
  const { data: authData } = useAuthMe();
  const { data: unreadData } = useUnreadNotificationCount();
  const prefs = authData?.preferences;
  const unreadNotifCount = unreadData?.unread_count ?? 0;
  const { theme, setTheme } = useTheme();
  const { openTour } = useSpotlightTour();
  const updatePrefs = useUpdatePreferences();
  const [query, setQuery] = useState('');

  const handleThemeSelect = (mode: ThemeMode) => {
    setTheme(mode);
    if (!prefs) return;
    updatePrefs.mutate({
      timezone: prefs.timezone,
      theme: mode,
      week_start: prefs.week_start,
      show_academic_space: prefs.show_academic_space,
      show_org_space: prefs.show_org_space,
    });
  };

  const features: HubFeatureItem[] = useMemo(
    () => [
      {
        id: 'tasks',
        title: 'Tugas & Work Sessions',
        description: 'Daftar tugas harian, 7-day strip, checklist, dan blok sesi kerja.',
        to: '/tasks',
        icon: CheckSquare,
        keywords: 'tugas task work session inbox deadline',
      },
      {
        id: 'courses',
        title: 'Kuliah & Bank Soal',
        description: 'Jadwal kuliah 7 hari, materi 25 MB, paket UTS/UAS, dan bank soal.',
        to: '/courses',
        icon: BookOpen,
        keywords: 'kuliah mata kuliah uts uas materi bank soal',
        hidden: prefs?.show_academic_space === false,
      },
      {
        id: 'organisations',
        title: 'Organisasi & UKM',
        description: 'Notulensi rapat, agenda kegiatan, dan tugas kepanitiaan.',
        to: '/organisations',
        icon: Users,
        keywords: 'organisasi ukm ormawa notulensi agenda rapat',
        hidden: prefs?.show_org_space === false,
      },
      {
        id: 'calendar',
        title: 'Kalender Pleriva',
        description: 'Tampilan Bulan, Minggu, Hari, filter multi-modul, dan acara pribadi.',
        to: '/calendar',
        icon: Calendar,
        keywords: 'kalender schedule agenda event pribadi',
      },
      {
        id: 'habits',
        title: 'Habits Tracker',
        description: 'Kebiasaan biner & terukur, mode Rest/Skip Day, dan riwayat 30 hari.',
        to: '/habits',
        icon: Flame,
        keywords: 'habit kebiasaan streak rest day skip day',
      },
      {
        id: 'routines',
        title: 'Rutinitas Mingguan',
        description: 'Blok jadwal tetap Senin–Minggu yang bisa disalin jadi tugas hari ini.',
        to: '/routines',
        icon: CalendarClock,
        keywords: 'rutinitas mingguan schedule tetap',
      },
      {
        id: 'goals',
        title: 'Goals & Milestone',
        description: 'Tujuan 2 tingkat dengan progres milestone, numerik, atau manual.',
        to: '/goals',
        icon: Target,
        keywords: 'goal target milestone pencapaian',
      },
      {
        id: 'monthly',
        title: 'Rencana Bulanan',
        description: 'Fokus utama, seksi tematik, checklist tertaut tugas, dan Carry Forward.',
        to: '/monthly',
        icon: CalendarRange,
        keywords: 'bulanan monthly plan carry forward fokus',
      },
      {
        id: 'planner',
        title: 'Planner Terpadu',
        description: 'Gabungan tab cepat Tasks, Habits, Goals, dan Monthly Plan.',
        to: '/planner',
        icon: Compass,
        keywords: 'planner tab terpadu',
      },
      {
        id: 'reflections',
        title: 'Refleksi (My Growth)',
        description: 'Evaluasi tenang dengan metode SSCC, template kustom, dan simpan otomatis.',
        to: '/growth/reflections',
        icon: BookMarked,
        keywords: 'refleksi reflection sscc my growth jurnal evaluasi',
      },
      {
        id: 'notes',
        title: 'Catatan (My Growth)',
        description: 'Editor catatan blok ringan untuk ringkasan materi, checklist, dan kode.',
        to: '/growth/notes',
        icon: FileText,
        keywords: 'catatan notes personal block editor kode checklist',
      },
      {
        id: 'notifications',
        title: 'Notifikasi & Pengingat',
        description: 'Lihat riwayat notifikasi in-app untuk tugas, ujian, agenda, dan acara.',
        icon: Bell,
        badge: unreadNotifCount > 0 ? `${unreadNotifCount} baru` : undefined,
        keywords: 'notifikasi pengingat reminder bell lonceng',
        onAction: () => window.dispatchEvent(new CustomEvent('pleriva:open-notifications')),
      },
      {
        id: 'settings',
        title: 'Pengaturan Lengkap',
        description: 'Profil mahasiswa, kata sandi, kategori kustom, dan preferensi ruang.',
        to: '/settings',
        icon: Settings,
        keywords: 'pengaturan profil password kategori tema',
      },
      {
        id: 'export',
        title: 'Ekspor Data CSV',
        description: 'Unduh ringkasan jadwal dan tugas format CSV UTF-8 BOM (8 kolom).',
        to: '/export',
        icon: Download,
        keywords: 'ekspor csv download spreadsheet laporan',
      },
      {
        id: 'tour',
        title: 'Panduan Penggunaan',
        description: 'Tur interaktif 6 langkah untuk mengenal seluruh fitur Pleriva.',
        icon: HelpCircle,
        keywords: 'panduan tour tutorial bantuan spotlight',
        onAction: openTour,
      },
    ],
    [prefs?.show_academic_space, prefs?.show_org_space, openTour, unreadNotifCount],
  );

  const visibleFeatures = useMemo(() => {
    const q = query.trim().toLowerCase();
    return features.filter((f) => {
      if (f.hidden) return false;
      if (!q) return true;
      return (
        f.title.toLowerCase().includes(q) ||
        f.description.toLowerCase().includes(q) ||
        f.keywords.toLowerCase().includes(q)
      );
    });
  }, [features, query]);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl text-ink">Pusat Fitur</h1>
        <p className="mt-1 text-sm text-ink-secondary">
          Akses cepat seluruh modul Pleriva dan atur tema tampilan dari satu tempat.
        </p>
      </div>

      {/* Quick Theme Switcher at Top */}
      <Card>
        <CardContent className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <p className="text-sm font-semibold text-ink">Tema Tampilan</p>
            <p className="text-xs text-ink-secondary">
              Pilih mode Terang, Gelap, atau ikuti pengaturan perangkatmu.
            </p>
          </div>
          <div className="grid grid-cols-3 gap-1.5 rounded-lg border border-subtle bg-canvas p-1">
            {[
              { id: 'light' as const, label: 'Terang', icon: Sun },
              { id: 'dark' as const, label: 'Gelap', icon: Moon },
              { id: 'system' as const, label: 'Sistem', icon: Monitor },
            ].map((opt) => {
              const Icon = opt.icon;
              const active = theme === opt.id;
              return (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => handleThemeSelect(opt.id)}
                  className={cn(
                    'inline-flex items-center justify-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition-colors',
                    active
                      ? 'bg-burgundy text-[#FFFDF9]'
                      : 'text-ink-secondary hover:text-ink',
                  )}
                >
                  <Icon className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>{opt.label}</span>
                </button>
              );
            })}
          </div>
        </CardContent>
      </Card>

      {/* Search Bar */}
      <div className="relative">
        <Search
          className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
          strokeWidth={1.75}
        />
        <Input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Cari fitur, mis. Habits, Notulensi, Bank Soal, Pengaturan..."
          className="pl-9"
        />
      </div>

      {/* Feature Grid */}
      {visibleFeatures.length === 0 ? (
        <Card>
          <CardContent className="py-10 text-center text-sm text-ink-secondary">
            Tidak ada fitur yang cocok dengan pencarian &ldquo;{query}&rdquo;.
            <div className="mt-3">
              <Button type="button" size="sm" variant="outline" onClick={() => setQuery('')}>
                Reset Pencarian
              </Button>
            </div>
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {visibleFeatures.map((item) => {
            const Icon = item.icon;
            const inner = (
              <Card className="h-full transition-colors duration-150 hover:border-burgundy/40">
                <CardHeader className="pb-2">
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-burgundy/10 text-burgundy">
                      <Icon className="h-4 w-4" strokeWidth={1.75} />
                    </div>
                    {item.badge && (
                      <Badge variant="outline" className="font-mono text-[10px]">
                        {item.badge}
                      </Badge>
                    )}
                  </div>
                  <CardTitle className="pt-2 text-base">{item.title}</CardTitle>
                  <CardDescription className="text-xs leading-relaxed">
                    {item.description}
                  </CardDescription>
                </CardHeader>
              </Card>
            );

            if (item.to) {
              return (
                <Link key={item.id} to={item.to} className="block h-full">
                  {inner}
                </Link>
              );
            }
            return (
              <button
                key={item.id}
                type="button"
                onClick={item.onAction}
                className="block h-full w-full text-left"
              >
                {inner}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
