import { Link } from 'react-router-dom';
import {
  ArrowRight,
  BookOpen,
  Calendar,
  CalendarCheck,
  CheckCircle2,
  CheckSquare,
  Clock,
  MapPin,
  Users,
} from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { useTheme } from '@/components/common/ThemeProvider';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { getDeadlineUrgency } from '@/features/tasks/taskUtils';
import { useAuthMe } from '@/lib/api/auth';
import { useDashboardSummary } from '@/lib/api/dashboard';

function getGreeting(): string {
  const hour = new Date().getHours();
  if (hour >= 4 && hour < 11) return 'Selamat Pagi';
  if (hour >= 11 && hour < 15) return 'Selamat Siang';
  if (hour >= 15 && hour < 18) return 'Selamat Sore';
  return 'Selamat Malam';
}

export function DashboardPage() {
  const { data: authData } = useAuthMe();
  const { data: summary, isLoading } = useDashboardSummary();
  const { resolvedTheme } = useTheme();

  const firstName = authData?.user?.full_name?.split(' ')[0] ?? 'Mahasiswa';
  const isDark = resolvedTheme === 'dark';

  const burgundyChart = isDark ? '#A34B60' : '#5B2633';
  const sageChart = isDark ? '#A6B1A0' : '#738C78';
  const axisTickColor = isDark ? '#B8ABA5' : '#6E6166';
  const gridStrokeColor = isDark ? '#3A2F34' : '#E8DDD1';

  const totalActiveInDonut =
    summary?.category_distribution.reduce((sum, item) => sum + item.count, 0) ?? 0;

  return (
    <div className="space-y-6">
      {/* Welcome Banner (Subtle tint allowed per PRD 3.1) */}
      <section className="rounded-xl border border-subtle bg-gradient-to-br from-burgundy/10 via-surface to-dusty-rose/15 p-6 md:p-8">
        <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center">
          <div className="space-y-1.5">
            <h1 className="font-display text-3xl text-ink md:text-4xl">
              {getGreeting()}, <span className="italic">{firstName}</span>.
            </h1>
            <p className="max-w-xl text-sm leading-relaxed text-ink-secondary">
              Masa depanmu layak diperjuangkan, tetapi dirimu juga layak mendapatkan waktu untuk beristirahat.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button asChild>
              <Link to="/tasks">
                <CheckSquare className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
                <span>Ruang Tugas</span>
              </Link>
            </Button>
            <Button asChild variant="outline">
              <Link to="/calendar">
                <Calendar className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
                <span>Buka Kalender</span>
              </Link>
            </Button>
          </div>
        </div>
      </section>

      {isLoading || !summary ? (
        <div className="space-y-6">
          <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <Skeleton className="h-24 rounded-xl" />
            <Skeleton className="h-24 rounded-xl" />
            <Skeleton className="h-24 rounded-xl" />
            <Skeleton className="h-24 rounded-xl" />
          </div>
          <div className="grid gap-4 lg:grid-cols-2">
            <Skeleton className="h-72 rounded-xl" />
            <Skeleton className="h-72 rounded-xl" />
          </div>
        </div>
      ) : (
        <>
          {/* 4 Real-Time Stat Cards */}
          <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <Link to="/organisations" className="block">
              <Card className="transition-colors duration-150 hover:border-burgundy/40">
                <CardContent className="flex items-start justify-between p-4">
                  <div>
                    <p className="text-xs font-medium text-ink-secondary">Organisasi &amp; UKM</p>
                    <p className="mt-1.5 font-mono text-2xl font-semibold tabular-nums text-ink">
                      {summary.stats.active_orgs_count}
                    </p>
                  </div>
                  <Users className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                </CardContent>
              </Card>
            </Link>

            <Link to="/tasks" className="block">
              <Card className="transition-colors duration-150 hover:border-burgundy/40">
                <CardContent className="flex items-start justify-between p-4">
                  <div>
                    <p className="text-xs font-medium text-ink-secondary">Tugas Belum Selesai</p>
                    <p className="mt-1.5 font-mono text-2xl font-semibold tabular-nums text-ink">
                      {summary.stats.incomplete_tasks_count}
                    </p>
                  </div>
                  <CheckSquare className="h-4 w-4 text-gold" strokeWidth={1.75} />
                </CardContent>
              </Card>
            </Link>

            <Link to="/courses" className="block">
              <Card className="transition-colors duration-150 hover:border-burgundy/40">
                <CardContent className="flex items-start justify-between p-4">
                  <div>
                    <p className="text-xs font-medium text-ink-secondary">Mata Kuliah Aktif</p>
                    <p className="mt-1.5 font-mono text-2xl font-semibold tabular-nums text-ink">
                      {summary.stats.active_courses_count}
                    </p>
                  </div>
                  <BookOpen className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                </CardContent>
              </Card>
            </Link>

            <Card>
              <CardContent className="flex items-start justify-between p-4">
                <div>
                  <p className="text-xs font-medium text-ink-secondary">% Tugas Tuntas</p>
                  <p className="mt-1.5 font-mono text-2xl font-semibold tabular-nums text-ink">
                    {summary.stats.task_completion_percent}%
                  </p>
                  <p className="mt-0.5 font-mono text-[11px] tabular-nums text-ink-secondary">
                    {summary.stats.completed_tasks_count}/{summary.stats.total_tracked_tasks} selesai
                  </p>
                </div>
                <CheckCircle2 className="h-4 w-4 text-sage" strokeWidth={1.75} />
              </CardContent>
            </Card>
          </div>

          {/* Charts Row: Bar Chart (7 Days) + Donut Chart (Categories) */}
          <div className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">Ritme 7 Hari Terakhir</CardTitle>
                <CardDescription>
                  Perbandingan tugas selesai dan kebiasaan yang tercapai per hari.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="h-56 w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart
                      data={summary.weekly_rhythm}
                      margin={{ top: 8, right: 8, left: -24, bottom: 0 }}
                    >
                      <CartesianGrid strokeDasharray="3 3" stroke={gridStrokeColor} vertical={false} />
                      <XAxis
                        dataKey="label"
                        tick={{ fill: axisTickColor, fontSize: 12 }}
                        axisLine={{ stroke: gridStrokeColor }}
                        tickLine={false}
                      />
                      <YAxis
                        allowDecimals={false}
                        tick={{ fill: axisTickColor, fontSize: 11 }}
                        axisLine={false}
                        tickLine={false}
                      />
                      <Tooltip
                        contentStyle={{
                          backgroundColor: isDark ? '#2D2428' : '#FFFFFF',
                          borderColor: gridStrokeColor,
                          borderRadius: '8px',
                          fontSize: '12px',
                        }}
                      />
                      <Bar
                        dataKey="tasks_completed"
                        name="Tugas Selesai"
                        fill={burgundyChart}
                        radius={[4, 4, 0, 0]}
                      />
                      <Bar
                        dataKey="habits_completed"
                        name="Habit Tercapai"
                        fill={sageChart}
                        radius={[4, 4, 0, 0]}
                      />
                    </BarChart>
                  </ResponsiveContainer>
                </div>

                <div className="flex flex-wrap items-center justify-center gap-4 text-xs text-ink-secondary">
                  <span className="inline-flex items-center gap-1.5">
                    <span
                      className="h-2.5 w-2.5 rounded-sm"
                      style={{ backgroundColor: burgundyChart }}
                    />
                    <span>Tugas Selesai</span>
                  </span>
                  <span className="inline-flex items-center gap-1.5">
                    <span
                      className="h-2.5 w-2.5 rounded-sm"
                      style={{ backgroundColor: sageChart }}
                    />
                    <span>Habit Tercapai</span>
                  </span>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">Distribusi Tugas Aktif</CardTitle>
                <CardDescription>
                  Proporsi tugas berstatus Todo &amp; Dikerjakan per kategori.
                </CardDescription>
              </CardHeader>
              <CardContent>
                {summary.category_distribution.length === 0 ? (
                  <div className="flex h-60 flex-col items-center justify-center text-center">
                    <CheckCircle2 className="h-8 w-8 text-sage" strokeWidth={1.75} />
                    <p className="mt-2 text-sm font-medium text-ink">Tidak ada tugas aktif</p>
                    <p className="mt-1 text-xs text-ink-secondary">
                      Semua tugasmu sudah beres atau belum ada yang ditambahkan.
                    </p>
                  </div>
                ) : (
                  <div className="grid items-center gap-4 sm:grid-cols-2">
                    <div className="relative h-56 w-full">
                      <ResponsiveContainer width="100%" height="100%">
                        <PieChart>
                          <Pie
                            data={summary.category_distribution}
                            dataKey="count"
                            nameKey="category_name"
                            innerRadius={56}
                            outerRadius={82}
                            paddingAngle={2}
                            stroke="none"
                          >
                            {summary.category_distribution.map((entry) => (
                              <Cell
                                key={entry.category_id ?? entry.category_name}
                                fill={entry.color_hex}
                              />
                            ))}
                          </Pie>
                          <Tooltip
                            contentStyle={{
                              backgroundColor: isDark ? '#2D2428' : '#FFFFFF',
                              borderColor: gridStrokeColor,
                              borderRadius: '8px',
                              fontSize: '12px',
                            }}
                          />
                        </PieChart>
                      </ResponsiveContainer>
                      <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-center">
                        <span className="font-mono text-2xl font-bold tabular-nums text-ink">
                          {totalActiveInDonut}
                        </span>
                        <span className="text-[11px] text-ink-secondary">Tugas Aktif</span>
                      </div>
                    </div>

                    <div className="space-y-2">
                      {summary.category_distribution.map((entry) => (
                        <div
                          key={entry.category_id ?? entry.category_name}
                          className="flex items-center justify-between gap-2 text-xs"
                        >
                          <span className="flex min-w-0 items-center gap-2">
                            <span
                              className="h-2.5 w-2.5 shrink-0 rounded-full"
                              style={{ backgroundColor: entry.color_hex }}
                            />
                            <span className="truncate font-medium text-ink">
                              {entry.category_name}
                            </span>
                          </span>
                          <span className="shrink-0 font-mono tabular-nums text-ink-secondary">
                            {entry.count} ({entry.percent}%)
                          </span>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          {/* Panels Row: Today's Schedule + Top 5 Upcoming Deadlines */}
          <div className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader className="flex flex-row items-center justify-between pb-3">
                <div>
                  <CardTitle className="text-base">Jadwal Hari Ini</CardTitle>
                  <CardDescription className="font-mono text-xs tabular-nums">
                    {summary.today_date}
                  </CardDescription>
                </div>
                <Link
                  to={`/calendar/day/${summary.today_date}?from=general&view=day`}
                  className="inline-flex items-center gap-1 text-xs font-semibold text-burgundy hover:underline"
                >
                  <span>Detail Hari Ini</span>
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              </CardHeader>
              <CardContent className="space-y-2.5">
                {summary.today_schedule.length === 0 ? (
                  <div className="py-8 text-center text-sm text-ink-secondary">
                    <CalendarCheck className="mx-auto mb-2 h-7 w-7 opacity-60" strokeWidth={1.5} />
                    Belum ada jadwal kelas, sesi kerja, atau agenda hari ini.
                  </div>
                ) : (
                  summary.today_schedule.map((item) => (
                    <Link
                      key={item.id}
                      to={item.href}
                      className="flex items-start justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3 transition-colors hover:bg-canvas"
                    >
                      <div className="flex min-w-0 items-start gap-2.5">
                        <span
                          className="mt-1.5 h-2.5 w-2.5 shrink-0 rounded-full"
                          style={{ backgroundColor: item.color_hex }}
                        />
                        <div className="min-w-0">
                          <p className="truncate text-sm font-semibold text-ink">{item.title}</p>
                          <div className="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                            {item.subtitle && <span>{item.subtitle}</span>}
                            {item.location && (
                              <span className="inline-flex items-center gap-1">
                                <MapPin className="h-3 w-3" />
                                {item.location}
                              </span>
                            )}
                          </div>
                        </div>
                      </div>
                      <span className="inline-flex shrink-0 items-center gap-1 font-mono text-xs font-semibold tabular-nums text-burgundy">
                        <Clock className="h-3 w-3" />
                        {item.is_all_day
                          ? 'Seharian'
                          : `${item.start_time ?? ''}${item.end_time ? `–${item.end_time}` : ''}`}
                      </span>
                    </Link>
                  ))
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between pb-3">
                <div>
                  <CardTitle className="text-base">Deadline Terdekat</CardTitle>
                  <CardDescription>Maksimal 5 tenggat tugas aktif paling dekat.</CardDescription>
                </div>
                <Link
                  to="/tasks"
                  className="inline-flex items-center gap-1 text-xs font-semibold text-burgundy hover:underline"
                >
                  <span>Semua Tugas</span>
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              </CardHeader>
              <CardContent className="space-y-2.5">
                {summary.upcoming_deadlines.length === 0 ? (
                  <div className="py-8 text-center text-sm text-ink-secondary">
                    Tidak ada deadline tugas aktif yang menunggu.
                  </div>
                ) : (
                  summary.upcoming_deadlines.map((dl) => {
                    const urgency = getDeadlineUrgency(dl.due_date, dl.due_at, dl.status);
                    return (
                      <Link
                        key={dl.id}
                        to={`/tasks/${dl.id}`}
                        className="flex items-center justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3 transition-colors hover:bg-canvas"
                      >
                        <div className="min-w-0 space-y-0.5">
                          <p className="truncate text-sm font-semibold text-ink">{dl.title}</p>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                            {dl.category_name && (
                              <span className="inline-flex items-center gap-1">
                                <span
                                  className="h-2 w-2 rounded-full"
                                  style={{ backgroundColor: dl.category_color_hex ?? '#738C78' }}
                                />
                                {dl.category_name}
                              </span>
                            )}
                            {dl.course_title && <span>• {dl.course_title}</span>}
                            {dl.org_name && <span>• {dl.org_name}</span>}
                          </div>
                        </div>
                        {urgency && (
                          <Badge
                            variant={urgency.tone === 'destructive' ? 'destructive' : urgency.tone}
                            className="shrink-0 font-mono text-[11px] tabular-nums"
                          >
                            {urgency.label}
                          </Badge>
                        )}
                      </Link>
                    );
                  })
                )}
              </CardContent>
            </Card>
          </div>
        </>
      )}
    </div>
  );
}
