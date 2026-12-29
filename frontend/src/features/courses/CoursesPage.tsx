import * as React from 'react';
import { Link } from 'react-router-dom';
import {
  Archive,
  BookOpen,
  CalendarDays,
  CheckSquare,
  Clock,
  GraduationCap,
  LayoutGrid,
  MapPin,
  Plus,
  Search,
  User,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { CourseFormDialog } from '@/features/courses/CourseFormDialog';
import {
  DAY_OF_WEEK_OPTIONS,
  getDayOfWeekLabel,
  useCourses,
  type CourseDTO,
} from '@/lib/api/courses';
import { cn } from '@/lib/utils';

type ViewMode = 'cards' | 'timetable';

function getNearestExamBadge(course: CourseDTO): { label: string; iso: string } | null {
  const now = Date.now();
  const candidates: { type: string; at: number; iso: string }[] = [];
  if (course.uts_exam_at) {
    candidates.push({ type: 'UTS', at: new Date(course.uts_exam_at).getTime(), iso: course.uts_exam_at });
  }
  if (course.uas_exam_at) {
    candidates.push({ type: 'UAS', at: new Date(course.uas_exam_at).getTime(), iso: course.uas_exam_at });
  }
  const upcoming = candidates.filter((c) => c.at >= now - 86_400_000).sort((a, b) => a.at - b.at);
  const picked = upcoming[0];
  if (!picked) return null;

  const daysLeft = Math.ceil((picked.at - now) / 86_400_000);
  if (daysLeft <= 0) return { label: `${picked.type} Hari Ini`, iso: picked.iso };
  if (daysLeft === 1) return { label: `${picked.type} Besok`, iso: picked.iso };
  return { label: `${picked.type} · ${daysLeft}h lagi`, iso: picked.iso };
}

export function CoursesPage() {
  const [viewMode, setViewMode] = React.useState<ViewMode>('cards');
  const [showArchived, setShowArchived] = React.useState(false);
  const [search, setSearch] = React.useState('');
  const [dialogOpen, setDialogOpen] = React.useState(false);

  const { data: courses = [], isLoading } = useCourses(showArchived, search);

  const coursesByDay = React.useMemo(() => {
    const grouped: Record<string, CourseDTO[]> = {};
    for (const d of DAY_OF_WEEK_OPTIONS) {
      grouped[d.value] = [];
    }
    for (const c of courses) {
      const bucket = grouped[c.day_of_week] ?? (grouped[c.day_of_week] = []);
      bucket.push(c);
    }
    return grouped;
  }, [courses]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-widest text-ink-secondary">
            Ruang Kuliah
          </p>
          <h1 className="font-display text-3xl tracking-tight text-ink">Mata Kuliah</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Jadwal mingguan, tugas kuliah, materi, bank soal, dan persiapan paket UTS/UAS dalam satu tempat.
          </p>
        </div>
        <Button onClick={() => setDialogOpen(true)} className="gap-2 self-start sm:self-auto">
          <Plus className="h-4 w-4" strokeWidth={1.75} />
          <span>Tambah Mata Kuliah</span>
        </Button>
      </div>

      {/* Controls */}
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative flex-1 sm:max-w-sm">
          <Search
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            strokeWidth={1.75}
          />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari mata kuliah, dosen, atau ruang..."
            className="pl-9"
          />
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant={showArchived ? 'secondary' : 'outline'}
            size="sm"
            onClick={() => setShowArchived((v) => !v)}
            className="gap-1.5"
          >
            <Archive className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>{showArchived ? 'Tampilkan Semua' : 'Hanya Aktif'}</span>
          </Button>

          <div className="inline-flex rounded-lg border border-subtle bg-canvas p-0.5">
            <button
              type="button"
              onClick={() => setViewMode('cards')}
              className={cn(
                'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors',
                viewMode === 'cards'
                  ? 'bg-surface text-ink shadow-sm'
                  : 'text-ink-secondary hover:text-ink',
              )}
            >
              <LayoutGrid className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Kartu</span>
            </button>
            <button
              type="button"
              onClick={() => setViewMode('timetable')}
              className={cn(
                'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors',
                viewMode === 'timetable'
                  ? 'bg-surface text-ink shadow-sm'
                  : 'text-ink-secondary hover:text-ink',
              )}
            >
              <CalendarDays className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Jadwal 7 Hari</span>
            </button>
          </div>
        </div>
      </div>

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-44 w-full rounded-xl" />
          ))}
        </div>
      ) : courses.length === 0 ? (
        <Card className="border-dashed">
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-xl border border-subtle bg-elevated text-burgundy">
              <GraduationCap className="h-6 w-6" strokeWidth={1.5} />
            </div>
            <h2 className="mt-4 font-display text-xl text-ink">
              {search.trim() ? 'Mata kuliah tidak ditemukan' : 'Belum ada mata kuliah'}
            </h2>
            <p className="mt-1 max-w-md text-sm text-ink-secondary">
              {search.trim()
                ? 'Coba kata kunci lain atau nonaktifkan filter pencarian Anda.'
                : 'Tambahkan jadwal mata kuliah semester ini untuk mengelola tugas, materi, bank soal, dan paket UTS/UAS.'}
            </p>
            {!search.trim() && (
              <Button onClick={() => setDialogOpen(true)} className="mt-4 gap-2">
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>Tambah Mata Kuliah Pertama</span>
              </Button>
            )}
          </CardContent>
        </Card>
      ) : viewMode === 'cards' ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {courses.map((course) => {
            const isIncomplete = !course.lecturer?.trim() || !course.room?.trim();
            const examBadge = getNearestExamBadge(course);
            const accent = course.color_hex || '#7773A3';

            return (
              <Link key={course.id} to={`/courses/${course.id}`} className="group block">
                <Card
                  className={cn(
                    'relative h-full overflow-hidden transition-colors hover:border-burgundy/50',
                    course.archived_at && 'opacity-70',
                  )}
                >
                  <div
                    className="absolute inset-y-0 left-0 w-1"
                    style={{ backgroundColor: accent }}
                  />
                  <CardHeader className="pb-2 pl-5">
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div className="space-y-1">
                        {course.class_code && (
                          <span className="font-mono text-[11px] font-medium uppercase tracking-wider text-ink-secondary">
                            {course.class_code}
                          </span>
                        )}
                        <CardTitle className="font-display text-xl font-normal leading-snug text-ink group-hover:text-burgundy">
                          {course.title}
                        </CardTitle>
                      </div>
                      {course.archived_at && (
                        <Badge variant="outline" className="text-[11px]">
                          Arsip
                        </Badge>
                      )}
                    </div>
                  </CardHeader>

                  <CardContent className="space-y-3 pl-5 text-sm">
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-ink-secondary">
                      <span className="inline-flex items-center gap-1.5 font-medium text-ink">
                        <Clock className="h-3.5 w-3.5 text-gold" strokeWidth={1.75} />
                        <span>{getDayOfWeekLabel(course.day_of_week)}</span>
                        <span className="font-mono text-xs tabular-nums">
                          {course.start_time}–{course.end_time}
                        </span>
                      </span>
                      {course.room && (
                        <span className="inline-flex items-center gap-1 text-xs">
                          <MapPin className="h-3.5 w-3.5" strokeWidth={1.75} />
                          <span>{course.room}</span>
                        </span>
                      )}
                    </div>

                    {course.lecturer && (
                      <div className="flex items-center gap-1.5 text-xs text-ink-secondary">
                        <User className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
                        <span className="truncate">{course.lecturer}</span>
                      </div>
                    )}

                    <div className="flex flex-wrap items-center gap-1.5 pt-1">
                      <Badge variant="secondary" className="gap-1 font-mono text-xs tabular-nums">
                        <CheckSquare className="h-3 w-3" strokeWidth={1.75} />
                        <span>{course.active_tasks_count} tugas aktif</span>
                      </Badge>
                      {examBadge && (
                        <Badge variant="gold" className="font-mono text-xs tabular-nums">
                          {examBadge.label}
                        </Badge>
                      )}
                      <SoftIncompleteBadge
                        show={isIncomplete}
                        label="Dosen/Ruang belum diisi"
                      />
                    </div>
                  </CardContent>
                </Card>
              </Link>
            );
          })}
        </div>
      ) : (
        <div className="grid gap-3 md:grid-cols-7">
          {DAY_OF_WEEK_OPTIONS.map((day) => {
            const list = coursesByDay[day.value] ?? [];
            return (
              <div
                key={day.value}
                className="flex min-h-[220px] flex-col rounded-xl border border-subtle bg-surface p-3"
              >
                <div className="mb-2.5 flex items-center justify-between border-b border-subtle pb-2">
                  <span className="text-xs font-semibold uppercase tracking-wider text-ink">
                    {day.label}
                  </span>
                  <span className="font-mono text-xs text-ink-secondary tabular-nums">
                    {list.length}
                  </span>
                </div>
                {list.length === 0 ? (
                  <p className="py-6 text-center text-xs text-ink-secondary/70">Kosong</p>
                ) : (
                  <div className="space-y-2">
                    {list.map((c) => (
                      <Link
                        key={c.id}
                        to={`/courses/${c.id}`}
                        className="block rounded-lg border border-subtle bg-elevated p-2.5 transition-colors hover:border-burgundy/60"
                        style={{
                          borderLeftWidth: '3px',
                          borderLeftColor: c.color_hex || '#7773A3',
                        }}
                      >
                        <div className="font-mono text-[11px] font-medium text-burgundy tabular-nums">
                          {c.start_time}–{c.end_time}
                        </div>
                        <div className="mt-0.5 line-clamp-2 text-xs font-semibold text-ink">
                          {c.title}
                        </div>
                        {c.room && (
                          <div className="mt-1 truncate text-[11px] text-ink-secondary">{c.room}</div>
                        )}
                        {c.active_tasks_count > 0 && (
                          <div className="mt-1.5 inline-flex items-center gap-1 font-mono text-[10px] text-ink-secondary tabular-nums">
                            <BookOpen className="h-3 w-3" strokeWidth={1.75} />
                            <span>{c.active_tasks_count} tugas</span>
                          </div>
                        )}
                      </Link>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      <CourseFormDialog open={dialogOpen} onOpenChange={setDialogOpen} />
    </div>
  );
}
