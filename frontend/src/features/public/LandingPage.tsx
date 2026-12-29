import * as React from 'react';
import { Link } from 'react-router-dom';
import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis from 'lenis';
import {
  ArrowRight,
  BookOpen,
  CalendarDays,
  Check,
  CheckSquare,
  Flame,
  Search,
  Target,
  Users,
} from 'lucide-react';
import { PublicLayout } from '@/features/public/PublicLayout';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { useAuthMe } from '@/lib/api/auth';
import { useHealthStatus } from '@/lib/api/health';
import { cn } from '@/lib/utils';

type WorkspaceTab = 'tasks' | 'timetable' | 'organization' | 'habits';

interface SampleTask {
  id: string;
  title: string;
  course: string;
  due: string;
  done: boolean;
}

interface SampleHabit {
  id: string;
  name: string;
  streak: string;
  done: boolean;
}

interface CapabilityItem {
  id: string;
  title: string;
  shortcut: string[];
  summary: string;
  detail: string;
}

const INITIAL_TASKS: SampleTask[] = [
  {
    id: 't1',
    title: 'Finalisasi Makalah Etika Profesi TI',
    course: 'Akademik',
    due: 'H-2',
    done: false,
  },
  {
    id: 't2',
    title: 'Notulensi Rapat Koordinasi Himpunan',
    course: 'Organisasi',
    due: 'Besok 19:00',
    done: false,
  },
  {
    id: 't3',
    title: 'Latihan Normalisasi Basis Data Lanjut',
    course: 'Praktikum',
    due: 'Selesai',
    done: true,
  },
];

const INITIAL_HABITS: SampleHabit[] = [
  { id: 'h1', name: 'Membaca literatur kuliah 25 menit', streak: '12 hari', done: true },
  { id: 'h2', name: 'Evaluasi agenda dan prioritas esok hari', streak: '8 hari', done: true },
  { id: 'h3', name: 'Tanpa notifikasi distraksi saat belajar', streak: '5 hari', done: false },
];

const TIMETABLE_SLOTS = [
  { time: '08:00-09:40', course: 'Sistem Operasi', room: 'Gedung C R.302', lecturer: 'Dr. Hendra' },
  { time: '10:15-11:55', course: 'Jaringan Komputer', room: 'Lab Terpadu B', lecturer: 'Ir. Nadia' },
  { time: '14:00-15:30', course: 'Manajemen Proyek', room: 'Gedung A R.108', lecturer: 'R. Pratama' },
];

const ORG_AGENDAS = [
  { role: 'Divisi Keilmuan BEM', event: 'Kurasi Materi Seminar Nasional', date: 'Kam 16:00' },
  { role: 'Asisten Laboratorium', event: 'Sinkronisasi Modul Praktikum Pekan 6', date: 'Jum 13:30' },
  { role: 'Unit Kegiatan Riset', event: 'Tinjauan Draf Proposal PKM', date: 'Sab 09:00' },
];

const CAPABILITIES: CapabilityItem[] = [
  {
    id: 'tasks',
    title: 'Tugas & Subtugas Kuliah',
    shortcut: ['T'],
    summary: 'Pecah tugas besar menjadi langkah kecil dengan tenggat dan prioritas yang terukur.',
    detail: 'Dukungan filter konteks, hitung mundur otomatis, dan pelacakan status tanpa penuh sesak.',
  },
  {
    id: 'timetable',
    title: 'Timetable Perkuliahan',
    shortcut: ['J'],
    summary: 'Peta jadwal mingguan mata kuliah lengkap dengan ruangan, dosen, dan rentang jam.',
    detail: 'Langsung sinkron dengan tampilan hari ini agar Anda tidak pernah salah ruang kelas.',
  },
  {
    id: 'organization',
    title: 'Agenda Organisasi',
    shortcut: ['O'],
    summary: 'Pisahkan tanggung jawab panitia, himpunan, atau asisten lab dari beban kuliah inti.',
    detail: 'Tetap teratur saat jadwal rapat padat menjelang acara fakultas maupun ujian.',
  },
  {
    id: 'goals',
    title: 'Target Semester Terarah',
    shortcut: ['G'],
    summary: 'Hubungkan sasaran jangka menengah seperti PKM, magang, atau IPK ke aksi mingguan.',
    detail: 'Menjaga fokus tetap panjang meski rutinitas harian datang silih berganti.',
  },
  {
    id: 'habits',
    title: 'Pelacak Habit Harian',
    shortcut: ['H'],
    summary: 'Bangun kebiasaan belajar konsisten dengan pencatatan ringan tanpa hukuman visual.',
    detail: 'Menampilkan ritme mingguan yang jujur untuk menjaga stamina sepanjang semester.',
  },
  {
    id: 'calm-brief',
    title: 'Ringkasan Pagi Tenang',
    shortcut: ['R'],
    summary: 'Satu layar pembuka yang hanya merangkum hal terpenting untuk dikerjakan hari ini.',
    detail: 'Mengurangi kelelahan memilih keputusan sejak Anda membuka peramban di pagi hari.',
  },
];

const HOW_IT_WORKS = [
  {
    clause: 'Buka meja pagimu.',
    detail: 'Lihat tenggat terdekat, kelas hari ini, dan rapat organisasi tanpa menggulir lima aplikasi.',
    offsetClass: 'lg:ml-0',
    mobileOffsetClass: 'ml-0',
  },
  {
    clause: 'Pisahkan kuliah dan panitia.',
    detail: 'Kategori yang jelas menjaga catatan praktikum tidak tercampur agenda kepanitiaan.',
    offsetClass: 'lg:ml-[12%]',
    mobileOffsetClass: 'ml-4',
  },
  {
    clause: 'Catat progres tanpa tekanan.',
    detail: 'Subtugas dan habit harian bergerak pelan mengikuti ritme belajar Anda sendiri.',
    offsetClass: 'lg:ml-[24%]',
    mobileOffsetClass: 'ml-8',
  },
  {
    clause: 'Hadapi pekan ujian dengan tenang.',
    detail: 'Prioritas otomatis tersusun rapi ketika beban kuliah dan kegiatan datang bersamaan.',
    offsetClass: 'lg:ml-[36%]',
    mobileOffsetClass: 'ml-12',
    accent: true,
  },
];

const PLATFORM_LEDGER = [
  { module: 'Manajemen Tugas & Subtugas', scope: 'Prioritas & Tenggat', count: '1' },
  { module: 'Jadwal Kuliah Mingguan', scope: 'Mata Kuliah & Ruang', count: '1' },
  { module: 'Konteks Organisasi & Kepanitiaan', scope: 'Agenda Terpisah', count: '1' },
  { module: 'Pelacak Habit Konsistensi', scope: 'Log Harian', count: '1' },
  { module: 'Target & Milestone Semester', scope: 'Rencana Jangka Panjang', count: '1' },
  { module: 'Ringkasan Fokus Harian', scope: 'Dasbor Utama', count: '1' },
  { module: 'Keamanan Sesi HttpOnly & CSRF', scope: 'Fondasi Privasi', count: '1' },
];

export function LandingPage() {
  const { data } = useAuthMe();
  const { data: healthData, isLoading: healthLoading, isError: healthError } = useHealthStatus();
  const isLoggedIn = Boolean(data?.user);

  const [activeTab, setActiveTab] = React.useState<WorkspaceTab>('tasks');
  const [sampleTasks, setSampleTasks] = React.useState<SampleTask[]>(INITIAL_TASKS);
  const [sampleHabits, setSampleHabits] = React.useState<SampleHabit[]>(INITIAL_HABITS);
  const [featureQuery, setFeatureQuery] = React.useState('');
  const [selectedFeatureId, setSelectedFeatureId] = React.useState<string>('tasks');
  const pageRef = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    const root = pageRef.current;
    if (!root) return;

    const items = Array.from(root.querySelectorAll<HTMLElement>('.reveal-item'));
    if (items.length === 0) return;

    const prefersReducedMotion =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    if (prefersReducedMotion) {
      items.forEach((el) => el.classList.add('is-visible'));
      return;
    }

    gsap.registerPlugin(ScrollTrigger);

    const lenis = new Lenis({
      duration: 1.05,
      smoothWheel: true,
    });

    lenis.on('scroll', ScrollTrigger.update);
    const tick = (time: number) => {
      lenis.raf(time * 1000);
    };
    gsap.ticker.add(tick);
    gsap.ticker.lagSmoothing(0);

    const ctx = gsap.context(() => {
      items.forEach((el) => {
        el.classList.add('is-visible');
        gsap.fromTo(
          el,
          { autoAlpha: 0, y: 20 },
          {
            autoAlpha: 1,
            y: 0,
            duration: 0.65,
            ease: 'power2.out',
            clearProps: 'transform,opacity,visibility',
            scrollTrigger: {
              trigger: el,
              start: 'top 90%',
              once: true,
            },
          },
        );
      });
    }, root);

    return () => {
      ctx.revert();
      gsap.ticker.remove(tick);
      lenis.destroy();
    };
  }, []);

  const filteredCapabilities = React.useMemo(() => {
    const q = featureQuery.trim().toLowerCase();
    if (!q) return CAPABILITIES;
    return CAPABILITIES.filter(
      (item) =>
        item.title.toLowerCase().includes(q) ||
        item.summary.toLowerCase().includes(q) ||
        item.detail.toLowerCase().includes(q),
    );
  }, [featureQuery]);

  React.useEffect(() => {
    if (
      filteredCapabilities.length > 0 &&
      !filteredCapabilities.some((item) => item.id === selectedFeatureId)
    ) {
      setSelectedFeatureId(filteredCapabilities[0].id);
    }
  }, [filteredCapabilities, selectedFeatureId]);

  const toggleSampleTask = (id: string) => {
    setSampleTasks((prev) =>
      prev.map((task) => (task.id === id ? { ...task, done: !task.done } : task)),
    );
  };

  const toggleSampleHabit = (id: string) => {
    setSampleHabits((prev) =>
      prev.map((habit) => (habit.id === id ? { ...habit, done: !habit.done } : habit)),
    );
  };

  const completedHabitPct = Math.round(
    (sampleHabits.filter((h) => h.done).length / sampleHabits.length) * 100,
  );

  return (
    <PublicLayout>
      <div ref={pageRef}>
        {/* 1. HERO: Two flat colour fields meeting cleanly across a hard edge */}
        <section className="overflow-hidden">
          <div className="bg-canvas px-4 pb-10 pt-14 md:px-8 md:pb-14 md:pt-20">
            <div className="mx-auto max-w-6xl">
              <h1
                className="reveal-item max-w-4xl font-display text-[clamp(2.75rem,7vw,6rem)] leading-[0.94] tracking-tight text-ink"
                style={{ transitionDelay: '40ms' }}
              >
                Ritme kuliah tenang.
                <br />
                Semua beres di satu meja.
              </h1>
            </div>
          </div>

          <div className="bg-burgundy px-4 py-12 text-[#FFFDF9] md:px-8 md:py-16 dark:bg-[#3A1922]">
            <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-8 md:flex-row md:items-end">
              <p
                className="reveal-item max-w-xl text-base leading-relaxed text-[#FFFDF9]/90 md:text-lg"
                style={{ transitionDelay: '120ms' }}
              >
                Pleriva menyatukan tugas kuliah, jadwal kelas, rapat organisasi, habit harian, dan
                target semester ke dalam ruang kerja yang rapi dan bebas hiruk pikuk.
              </p>
              <div
                className="reveal-item flex flex-wrap items-center gap-3"
                style={{ transitionDelay: '200ms' }}
              >
                <Button
                  asChild
                  size="lg"
                  className="rounded-none bg-[#FFFDF9] px-7 text-[#30272A] transition-transform duration-150 hover:bg-[#F7F2EA] active:scale-[0.99]"
                >
                  <Link to={isLoggedIn ? '/dashboard' : '/auth?mode=register'}>
                    {isLoggedIn ? 'Buka Dashboard' : 'Mulai Susun Harimu'}
                    <ArrowRight className="h-4 w-4" strokeWidth={1.75} />
                  </Link>
                </Button>
                <Button
                  asChild
                  variant="outline"
                  size="lg"
                  className="rounded-none border-[#FFFDF9]/40 bg-transparent text-[#FFFDF9] transition-transform duration-150 hover:bg-[#FFFDF9]/10 hover:text-[#FFFDF9] active:scale-[0.99]"
                >
                  <a href="#fitur">Lihat Kemampuan</a>
                </Button>
                <Link
                  to="/status"
                  className="inline-flex items-center gap-2 px-3 py-2 text-xs text-[#FFFDF9]/85 underline-offset-4 hover:underline"
                >
                  <span
                    className={cn(
                      'h-2 w-2 rounded-full',
                      healthError
                        ? 'bg-[#C96C6C]'
                        : healthData?.database?.connected
                          ? 'bg-[#6C9878]'
                          : 'bg-[#C9A46C]',
                    )}
                  />
                  <span>
                    {healthLoading
                      ? 'Memeriksa layanan...'
                      : healthError || !healthData?.database?.connected
                        ? 'Status: Terdegradasi'
                        : 'Sistem Operasional'}
                  </span>
                  {healthData?.database?.connected && (
                    <code className="font-mono text-[11px] tabular-nums text-[#FFFDF9]/75"> {/* taste-skill-ignore */}
                      {healthData.database.latency_ms} ms
                    </code>
                  )}
                </Link>
              </div>
            </div>
          </div>
        </section>

        {/* 2. SHOWCASE: Live interactive product interface fragments (data-ui) */}
        <section className="mx-auto max-w-6xl px-4 py-20 md:px-8 md:py-28">
          <div className="grid gap-6 md:grid-cols-12 md:items-end">
            <div className="reveal-item md:col-span-6" style={{ transitionDelay: '60ms' }}>
              <h2 className="font-display text-3xl leading-[1.05] tracking-tight text-ink sm:text-5xl">
                Lihat cara kerjanya
                <br />
                secara langsung
              </h2>
            </div>
            <p
              className="reveal-item text-base leading-relaxed text-ink-secondary md:col-span-6"
              style={{ transitionDelay: '130ms' }}
            >
              Klik tab pilar dan tandai daftar di bawah. Seluruh elemen dirancang dengan angka
              terstruktur dan pemisahan konteks agar beban akademik selalu terbaca dalam sekali lihat.
            </p>
          </div>

          {/* Two asymmetric sibling workspace panels (no row of identical icon cards) */}
          <div className="mt-12 grid gap-6 md:grid-cols-12">
            <div
              data-ui="true"
              className="reveal-item overflow-hidden rounded-lg border border-subtle bg-surface md:col-span-8"
              style={{ transitionDelay: '120ms' }}
            >
              <div className="flex flex-wrap items-center justify-between gap-3 bg-elevated px-4 py-3 md:px-6">
                <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Pratinjau pilar Pleriva">
                  {[
                    { id: 'tasks' as const, label: 'Tugas & Tenggat', icon: CheckSquare },
                    { id: 'timetable' as const, label: 'Timetable Kuliah', icon: CalendarDays },
                    { id: 'organization' as const, label: 'Organisasi', icon: Users },
                    { id: 'habits' as const, label: 'Target & Habit', icon: Flame },
                  ].map((tab) => {
                    const Icon = tab.icon;
                    const active = activeTab === tab.id;
                    return (
                      <button
                        key={tab.id}
                        type="button"
                        role="tab"
                        aria-selected={active}
                        onClick={() => setActiveTab(tab.id)}
                        className={cn(
                          'inline-flex items-center gap-2 rounded-md px-3.5 py-2 text-sm font-medium transition-colors duration-150',
                          active
                            ? 'bg-burgundy text-[#FFFDF9]'
                            : 'text-ink-secondary hover:bg-surface hover:text-ink',
                        )}
                      >
                        <Icon className="h-4 w-4" strokeWidth={1.75} />
                        <span>{tab.label}</span>
                      </button>
                    );
                  })}
                </div>
                <span className="text-[13px] tabular-nums text-ink-secondary">
                  Semester Ganjil · Minggu 9
                </span>
              </div>

              <div className="p-5 md:p-8">
                {activeTab === 'tasks' && (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between pb-1">
                      <p className="text-sm font-semibold text-ink">Antrean Prioritas Hari Ini</p>
                      <span className="text-[13px] tabular-nums text-ink-secondary">
                        {sampleTasks.filter((t) => !t.done).length} tersisa
                      </span>
                    </div>
                    {sampleTasks.map((task) => (
                      <button
                        key={task.id}
                        type="button"
                        onClick={() => toggleSampleTask(task.id)}
                        className="flex w-full items-center justify-between gap-4 rounded-md border border-subtle bg-canvas px-4 py-3 text-left transition-colors hover:border-burgundy/50"
                      >
                        <div className="flex items-center gap-3">
                          <span
                            className={cn(
                              'flex h-5 w-5 shrink-0 items-center justify-center rounded border',
                              task.done
                                ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                                : 'border-subtle bg-surface',
                            )}
                          >
                            {task.done && <Check className="h-3.5 w-3.5" strokeWidth={2} />}
                          </span>
                          <div>
                            <p
                              className={cn(
                                'text-sm font-medium',
                                task.done ? 'text-ink-secondary line-through' : 'text-ink',
                              )}
                            >
                              {task.title}
                            </p>
                            <p className="text-[13px] text-ink-secondary">{task.course}</p>
                          </div>
                        </div>
                        <code
                          className={cn(
                            'shrink-0 rounded px-2 py-0.5 font-mono text-[13px] tabular-nums', // taste-skill-ignore
                            task.done ? 'bg-success/15 text-success' : 'bg-gold/15 text-gold',
                          )}
                        >
                          {task.done ? 'Selesai' : task.due}
                        </code>
                      </button>
                    ))}
                  </div>
                )}

                {activeTab === 'timetable' && (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between pb-1">
                      <p className="text-sm font-semibold text-ink">Jadwal Mata Kuliah — Senin</p>
                      <span className="text-[13px] tabular-nums text-ink-secondary">
                        3 sesi · 6 SKS
                      </span>
                    </div>
                    {TIMETABLE_SLOTS.map((slot) => (
                      <div
                        key={slot.time}
                        className="flex flex-col justify-between gap-2 rounded-md border border-subtle bg-canvas px-4 py-3 sm:flex-row sm:items-center"
                      >
                        <div className="flex items-center gap-4">
                          <code className="font-mono text-[13px] font-medium tabular-nums text-burgundy dark:text-[#E28A9E]"> {/* taste-skill-ignore */}
                            {slot.time}
                          </code>
                          <div>
                            <p className="text-sm font-medium text-ink">{slot.course}</p>
                            <p className="text-[13px] text-ink-secondary">{slot.lecturer}</p>
                          </div>
                        </div>
                        <span className="text-[13px] font-medium text-ink-secondary">{slot.room}</span>
                      </div>
                    ))}
                  </div>
                )}

                {activeTab === 'organization' && (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between pb-1">
                      <p className="text-sm font-semibold text-ink">Agenda Organisasi & Lab</p>
                      <span className="text-[13px] text-ink-secondary">
                        Terpisah dari Kuliah
                      </span>
                    </div>
                    {ORG_AGENDAS.map((item) => (
                      <div
                        key={item.event}
                        className="flex items-center justify-between gap-4 rounded-md border border-subtle bg-canvas px-4 py-3"
                      >
                        <div>
                          <p className="text-sm font-medium text-ink">{item.event}</p>
                          <p className="text-[13px] text-ink-secondary">{item.role}</p>
                        </div>
                        <code className="shrink-0 font-mono text-[13px] tabular-nums text-ink-secondary"> {/* taste-skill-ignore */}
                          {item.date}
                        </code>
                      </div>
                    ))}
                  </div>
                )}

                {activeTab === 'habits' && (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between pb-1">
                      <p className="text-sm font-semibold text-ink">Checklist Habit Harian</p>
                      <code className="font-mono text-[13px] tabular-nums text-burgundy dark:text-[#E28A9E]"> {/* taste-skill-ignore */}
                        {completedHabitPct}% hari ini
                      </code>
                    </div>
                    {sampleHabits.map((habit) => (
                      <button
                        key={habit.id}
                        type="button"
                        onClick={() => toggleSampleHabit(habit.id)}
                        className="flex w-full items-center justify-between gap-4 rounded-md border border-subtle bg-canvas px-4 py-3 text-left transition-colors hover:border-burgundy/50"
                      >
                        <div className="flex items-center gap-3">
                          <span
                            className={cn(
                              'flex h-5 w-5 shrink-0 items-center justify-center rounded border',
                              habit.done
                                ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                                : 'border-subtle bg-surface',
                            )}
                          >
                            {habit.done && <Check className="h-3.5 w-3.5" strokeWidth={2} />}
                          </span>
                          <span className="text-sm font-medium text-ink">{habit.name}</span>
                        </div>
                        <code className="shrink-0 font-mono text-[13px] tabular-nums text-ink-secondary"> {/* taste-skill-ignore */}
                          {habit.streak}
                        </code>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            </div>

            <div
              data-ui="true"
              className="reveal-item flex flex-col justify-between gap-6 rounded-lg border border-subtle bg-surface p-6 md:col-span-4"
              style={{ transitionDelay: '180ms' }}
            >
              <div className="space-y-5">
                <div className="flex items-center gap-2 text-burgundy">
                  <BookOpen className="h-4 w-4" strokeWidth={1.75} />
                  <p className="text-sm font-semibold text-ink">Ringkasan Konteks</p>
                </div>
                <div className="space-y-3 text-sm">
                  <div className="flex items-center justify-between">
                    <span className="text-ink-secondary">Tugas Aktif</span>
                    <span className="font-medium tabular-nums text-ink">
                      {sampleTasks.filter((t) => !t.done).length}
                    </span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-ink-secondary">Kelas Hari Ini</span>
                    <span className="font-medium tabular-nums text-ink">3</span>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-ink-secondary">Konsistensi Habit</span>
                    <code className="font-mono font-medium tabular-nums text-ink"> {/* taste-skill-ignore */}
                      {completedHabitPct}%
                    </code>
                  </div>
                </div>
              </div>

              <div className="rounded-md bg-canvas p-4">
                <div className="flex items-center gap-2 text-[13px] text-ink-secondary">
                  <Target className="h-4 w-4 shrink-0 text-gold" strokeWidth={1.75} />
                  <span>Target: Proposal PKM tuntas sebelum UTS</span>
                </div>
              </div>
            </div>
          </div>

          {/* Secondary asymmetric live UI fragments strip (timetable snapshot + weekly focus) */}
          <div className="mt-6 grid gap-6 md:grid-cols-12">
            <div
              data-ui="true"
              className="reveal-item flex flex-col justify-between rounded-lg border border-subtle bg-surface p-5 md:col-span-5"
              style={{ transitionDelay: '220ms' }}
            >
              <div className="flex items-center justify-between">
                <p className="text-sm font-semibold text-ink">Jadwal Terdekat</p>
                <code className="font-mono text-[13px] tabular-nums text-burgundy dark:text-[#E28A9E]">08:00-09:40</code> {/* taste-skill-ignore */}
              </div>
              <div className="mt-4 flex items-end justify-between gap-4">
                <div>
                  <p className="text-base font-medium text-ink">Sistem Operasi</p>
                  <p className="text-[13px] text-ink-secondary">Gedung C R.302 · Dr. Hendra</p>
                </div>
                <button
                  type="button"
                  onClick={() => setActiveTab('timetable')}
                  className="text-[13px] font-medium text-burgundy hover:underline dark:text-[#E28A9E]"
                >
                  Lihat jadwal
                </button>
              </div>
            </div>

            <div
              data-ui="true"
              className="reveal-item flex flex-col justify-between rounded-lg border border-subtle bg-surface p-5 md:col-span-7"
              style={{ transitionDelay: '260ms' }}
            >
              <div className="flex items-center justify-between">
                <p className="text-sm font-semibold text-ink">Fokus Organisasi Pekan Ini</p>
                <code className="font-mono text-[13px] tabular-nums text-gold">Kam 16:00</code> {/* taste-skill-ignore */}
              </div>
              <div className="mt-4 flex flex-col justify-between gap-2 sm:flex-row sm:items-end">
                <div>
                  <p className="text-base font-medium text-ink">Kurasi Materi Seminar Nasional BEM</p>
                  <p className="text-[13px] text-ink-secondary">
                    Konteks organisasi terisolasi agar tidak menumpuk di antrean praktikum.
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setActiveTab('organization')}
                  className="shrink-0 text-[13px] font-medium text-burgundy hover:underline dark:text-[#E28A9E]"
                >
                  Buka konteks
                </button>
              </div>
            </div>
          </div>
        </section>

        {/* 3. FEATURES: Giant interactive command list (data-ui) */}
        <section id="fitur" className="bg-surface px-4 py-20 md:px-8 md:py-28">
          <div data-ui="true" className="mx-auto max-w-6xl">
            <div className="reveal-item relative" style={{ transitionDelay: '60ms' }}>
              <Search
                className="pointer-events-none absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-ink-secondary"
                strokeWidth={1.75}
              />
              <Input
                value={featureQuery}
                onChange={(e) => setFeatureQuery(e.target.value)}
                placeholder="Cari fitur atau alur kerja..."
                aria-label="Cari fitur atau alur kerja"
                className="h-14 rounded-none border-0 bg-elevated pl-12 text-lg text-ink placeholder:text-ink-secondary focus-visible:ring-1 md:h-16 md:text-2xl" // taste-skill-ignore
              />
            </div>

            <div className="mt-6 space-y-2">
              {filteredCapabilities.length === 0 ? (
                <p className="py-10 text-base text-ink-secondary">
                  Tidak ada fitur yang cocok dengan kata kunci tersebut.
                </p>
              ) : (
                filteredCapabilities.map((item, idx) => {
                  const selected = selectedFeatureId === item.id;
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => setSelectedFeatureId(item.id)}
                      onMouseEnter={() => setSelectedFeatureId(item.id)}
                      className={cn(
                        'reveal-item w-full px-4 py-5 text-left transition-colors duration-150 md:px-6 md:py-6',
                        selected
                          ? 'bg-burgundy text-[#FFFDF9]'
                          : 'bg-transparent text-ink hover:bg-elevated',
                      )}
                      style={{ transitionDelay: `${80 + idx * 45}ms` }}
                    >
                      <div className="flex items-center justify-between gap-4">
                        <span className="font-display text-3xl leading-tight tracking-tight sm:text-5xl">
                          {item.title}
                        </span>
                        <div className="hidden items-center gap-1.5 md:flex">
                          {item.shortcut.map((key) => (
                            <kbd
                              key={key}
                              className={cn(
                                'inline-flex h-8 w-8 items-center justify-center rounded-sm text-sm font-medium',
                                selected
                                  ? 'bg-[#FFFDF9] text-[#30272A]'
                                  : 'bg-elevated text-ink-secondary',
                              )}
                            >
                              {key}
                            </kbd>
                          ))}
                        </div>
                      </div>
                      {selected && (
                        <div className="mt-3 max-w-2xl space-y-1 text-base leading-relaxed text-[#FFFDF9]/90">
                          <p>{item.summary}</p>
                          <p className="text-[13px] text-[#FFFDF9]/80">{item.detail}</p>
                        </div>
                      )}
                    </button>
                  );
                })
              )}
            </div>
          </div>
        </section>

        {/* 4. HOW IT WORKS: Stepped diagonal lines */}
        <section className="mx-auto max-w-6xl px-4 py-24 md:px-8 md:py-32">
          <div className="space-y-12 md:space-y-14">
            {HOW_IT_WORKS.map((stage, idx) => (
              <div
                key={stage.clause}
                className={cn(
                  'reveal-item max-w-xl',
                  stage.mobileOffsetClass,
                  stage.offsetClass,
                )}
                style={{ transitionDelay: `${60 + idx * 80}ms` }}
              >
                <h2
                  className={cn(
                    'font-display text-3xl leading-[1.02] tracking-tight sm:text-5xl',
                    stage.accent ? 'text-burgundy dark:text-[#E28A9E]' : 'text-ink',
                  )}
                >
                  {stage.clause}
                </h2>
                <p className="mt-3 max-w-md text-base leading-relaxed text-ink-secondary">
                  {stage.detail}
                </p>
              </div>
            ))}
          </div>
        </section>

        {/* 5. STATS & LEDGER: Giant numeral alongside unified system slip */}
        <section className="bg-surface px-4 py-20 md:px-8 md:py-28">
          <div className="mx-auto grid max-w-6xl gap-12 md:grid-cols-12 md:items-start">
            <div className="flex flex-col justify-between gap-10 md:col-span-6">
              <div className="reveal-item space-y-3" style={{ transitionDelay: '60ms' }}>
                <h2 className="font-display text-3xl leading-tight tracking-tight text-ink sm:text-5xl">
                  Tujuh ruang,
                  <br />
                  satu arsitektur
                </h2>
                <p className="max-w-md text-base leading-relaxed text-ink-secondary">
                  Seluruh catatan akademik, agenda himpunan, hingga target semester berada dalam satu
                  arsitektur terstruktur tanpa perlu berpindah alat bantu.
                </p>
              </div>

              <div className="reveal-item" style={{ transitionDelay: '150ms' }}>
                <p
                  className="font-display text-[clamp(6rem,14vw,9.5rem)] leading-[0.85] tracking-tight text-burgundy"
                  aria-label="7 pilar terpadu"
                >
                  7
                </p>
                <p className="mt-3 text-base text-ink-secondary">
                  Modul terhubung dalam satu sistem otentikasi dan preferensi pribadi.
                </p>
              </div>
            </div>

            <div
              data-ui="true"
              className="reveal-item rounded-lg border border-subtle bg-canvas p-6 md:col-span-6 md:p-8"
              style={{ transitionDelay: '180ms' }}
            >
              <div className="flex items-center justify-between pb-4">
                <p className="text-sm font-semibold text-ink">Rincian Arsitektur Pleriva</p>
                <code className="font-mono text-[13px] tabular-nums text-ink-secondary"> {/* taste-skill-ignore */}
                  Sprint 1–6
                </code>
              </div>

              <div className="space-y-2">
                {PLATFORM_LEDGER.map((row) => (
                  <div
                    key={row.module}
                    className="flex items-baseline justify-between gap-4 rounded bg-surface px-3 py-2.5 text-sm"
                  >
                    <div>
                      <p className="font-medium text-ink">{row.module}</p>
                      <p className="text-[13px] text-ink-secondary">{row.scope}</p>
                    </div>
                    <span className="tabular-nums text-ink-secondary">{row.count}</span>
                  </div>
                ))}
              </div>

              <div className="mt-4 flex items-center justify-between bg-[#30272A] px-4 py-3 text-sm font-semibold text-[#FFFDF9] dark:bg-burgundy">
                <span>Total Ruang Terpadu</span>
                <code className="font-mono tabular-nums">7 Modul</code> {/* taste-skill-ignore */}
              </div>
            </div>
          </div>
        </section>

        {/* 6. INVERTED CTA: High-contrast deep wine / espresso closing field */}
        <section className="bg-[#30272A] px-4 py-24 text-[#FFFDF9] md:px-8 md:py-32 dark:bg-[#2B151B] dark:text-[#F5EFE8]">
          <div className="mx-auto flex max-w-6xl flex-col justify-between gap-16">
            <h2
              className="reveal-item max-w-4xl font-display text-[clamp(2.5rem,6.5vw,5.5rem)] leading-[0.94] tracking-tight"
              style={{ transitionDelay: '60ms' }}
            >
              Belajar lebih jernih.
              <br />
              Mulai dari hari ini.
            </h2>

            <div className="flex flex-col items-start justify-between gap-6 md:flex-row md:items-end">
              <p
                className="reveal-item max-w-md text-base leading-relaxed text-[#FFFDF9]/85 md:text-lg"
                style={{ transitionDelay: '140ms' }}
              >
                Buat akun dalam hitungan detik, atur jadwal kuliahmu, dan rasakan pengalaman belajar
                yang lebih tertata sepanjang semester.
              </p>
              <div className="reveal-item" style={{ transitionDelay: '220ms' }}>
                <Button
                  asChild
                  size="lg"
                  className="rounded-none bg-burgundy px-8 py-6 text-base text-[#FFFDF9] transition-transform duration-150 hover:bg-burgundy/90 active:scale-[0.99]"
                >
                  <Link to={isLoggedIn ? '/dashboard' : '/auth?mode=register'}>
                    {isLoggedIn ? 'Buka Workspace Saya' : 'Buat Akun Pleriva'}
                    <ArrowRight className="h-4 w-4" strokeWidth={1.75} />
                  </Link>
                </Button>
              </div>
            </div>
          </div>
        </section>
      </div>
    </PublicLayout>
  );
}
