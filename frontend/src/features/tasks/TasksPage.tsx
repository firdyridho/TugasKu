import * as React from 'react';
import { Link } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  CalendarDays,
  CalendarRange,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Circle,
  Clock3,
  ExternalLink,
  Kanban,
  List,
  ListChecks,
  Plus,
  Repeat,
  Search,
  SlidersHorizontal,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { QuickAddDialog } from '@/features/tasks/QuickAddDialog';
import { TasksKanbanView } from '@/features/tasks/TasksKanbanView';
import { TasksTimelineView } from '@/features/tasks/TasksTimelineView';
import {
  buildWeekDays,
  extractValidHttpUrl,
  formatLocalDateISO,
  getDeadlineUrgency,
  getNextQuickCycleStatus,
  getPriorityLabel,
  getStatusLabel,
} from '@/features/tasks/taskUtils';
import { useAuthMe } from '@/lib/api/auth';
import { useCategories } from '@/lib/api/categories';
import {
  useArchiveTask,
  useCompleteTask,
  useDeleteTask,
  useReopenTask,
  useTasks,
  useUpdateTask,
  useWeekSummary,
  type TaskDTO,
  type TaskStatus,
} from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';
import { cn } from '@/lib/utils';

type FilterTab = 'active_all' | 'todo' | 'in_progress' | 'completed' | 'archived';
type TasksViewMode = 'list' | 'kanban' | 'timeline';

interface TasksPageProps {
  embedded?: boolean;
}

export function TasksPage({ embedded = false }: TasksPageProps) {
  const { data: authData } = useAuthMe();
  const weekStartPref = authData?.preferences?.week_start ?? 'monday';

  const [weekAnchor, setWeekAnchor] = React.useState<Date>(() => new Date());
  const [selectedDueDate, setSelectedDueDate] = React.useState<string>('');
  const [filterTab, setFilterTab] = React.useState<FilterTab>('active_all');
  const [categoryFilter, setCategoryFilter] = React.useState<string>('');
  const [search, setSearch] = React.useState<string>('');
  const [viewMode, setViewMode] = React.useState<TasksViewMode>('list');
  const [quickAddOpen, setQuickAddOpen] = React.useState(false);
  const [deleteTarget, setDeleteTarget] = React.useState<TaskDTO | null>(null);

  const weekDays = React.useMemo(
    () => buildWeekDays(weekAnchor, weekStartPref),
    [weekAnchor, weekStartPref],
  );
  const weekStartISO = weekDays[0]?.iso ?? formatLocalDateISO(new Date());
  const weekEndISO = weekDays[6]?.iso ?? weekStartISO;

  const { data: weekSummaryData } = useWeekSummary(weekStartISO, weekEndISO);
  const { data: categories = [] } = useCategories(false);

  const statusParam: TaskStatus | '' =
    filterTab === 'todo' || filterTab === 'in_progress' || filterTab === 'completed'
      ? filterTab
      : '';
  const archivedParam = filterTab === 'archived' ? 'archived' : 'active';

  const { data: tasksRes, isLoading } = useTasks({
    page: 1,
    per_page: 100,
    archived: archivedParam,
    status: statusParam,
    category_id: categoryFilter,
    search,
    due_date: selectedDueDate,
  });

  const completeTask = useCompleteTask();
  const reopenTask = useReopenTask();
  const updateTask = useUpdateTask();
  const archiveTask = useArchiveTask();
  const deleteTask = useDeleteTask();

  // Exclude raw inbox captures from the active Tasks view unless archived/explicit.
  const visibleTasks = React.useMemo(() => {
    const raw = tasksRes?.data ?? [];
    return raw.filter((t) => t.status !== 'inbox');
  }, [tasksRes?.data]);

  // Daily progress calculation (responds instantaneously to optimistic status toggles).
  const activeDayTarget = selectedDueDate || formatLocalDateISO(new Date());
  const progressStats = React.useMemo(() => {
    if (selectedDueDate) {
      const relevant = visibleTasks.filter((t) => t.status !== 'cancelled');
      const completed = relevant.filter((t) => t.status === 'completed').length;
      const total = relevant.length;
      return {
        label: `Progres Tanggal ${new Date(`${selectedDueDate}T00:00:00`).toLocaleDateString('id-ID', {
          day: 'numeric',
          month: 'short',
        })}`,
        completed,
        total,
        pct: total > 0 ? Math.round((completed / total) * 100) : 0,
      };
    }

    const relevant = visibleTasks.filter((t) => t.status !== 'cancelled');
    const completed = relevant.filter((t) => t.status === 'completed').length;
    const total = relevant.length;
    return {
      label: 'Progres Penyelesaian Daftar Ini',
      completed,
      total,
      pct: total > 0 ? Math.round((completed / total) * 100) : 0,
    };
  }, [visibleTasks, selectedDueDate]);

  const summaryByDate = React.useMemo(() => {
    const map = new Map<string, { total: number; completed: number }>();
    for (const d of weekSummaryData?.days ?? []) {
      map.set(d.date, { total: d.total_count, completed: d.completed_count });
    }
    return map;
  }, [weekSummaryData?.days]);

  const handleChangeStatus = async (task: TaskDTO, targetStatus: TaskStatus) => {
    try {
      if (targetStatus === 'completed') {
        const res = await completeTask.mutateAsync(task.id);
        if (res.cancelled_future_sessions > 0) {
          toast.success(
            `Tugas selesai. ${res.cancelled_future_sessions} sesi kerja mendatang otomatis dibatalkan.`,
          );
        } else {
          toast.success('Tugas ditandai selesai.');
        }
      } else if (task.status === 'completed') {
        const reopenStatus = targetStatus === 'in_progress' ? 'in_progress' : 'todo';
        await reopenTask.mutateAsync({ id: task.id, status: reopenStatus });
        toast.success(`Tugas dibuka kembali (${getStatusLabel(reopenStatus)}).`);
      } else {
        await updateTask.mutateAsync({ id: task.id, data: { status: targetStatus } });
        toast.success(`Status diubah ke ${getStatusLabel(targetStatus)}.`);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal memperbarui status tugas.');
      }
    }
  };

  const handleQuickCycle = async (task: TaskDTO) => {
    await handleChangeStatus(task, getNextQuickCycleStatus(task.status));
  };

  const handleToggleArchive = async (task: TaskDTO) => {
    const willArchive = !task.archived_at;
    try {
      await archiveTask.mutateAsync({ id: task.id, archived: willArchive });
      toast.success(willArchive ? 'Tugas diarsipkan.' : 'Tugas dipulihkan dari arsip.');
    } catch {
      toast.error('Gagal mengubah status arsip.');
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await deleteTask.mutateAsync(deleteTarget.id);
      toast.success('Tugas berhasil dihapus.');
      setDeleteTarget(null);
    } catch {
      toast.error('Gagal menghapus tugas.');
    }
  };

  const shiftWeek = (deltaDays: number) => {
    setWeekAnchor((prev) => new Date(prev.getFullYear(), prev.getMonth(), prev.getDate() + deltaDays));
  };

  return (
    <div className="space-y-6">
      {!embedded && (
        <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
          <div>
            <h1 className="font-display text-3xl text-ink md:text-4xl">Ruang Tugas</h1>
            <p className="mt-1 text-sm text-ink-secondary">
              Kelola seluruh tugas terencana, prioritas harian, dan progress belajar Anda.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button asChild variant="outline" size="sm">
              <Link to="/settings?tab=categories">
                <SlidersHorizontal className="h-4 w-4" strokeWidth={1.75} />
                <span>Kelola Kategori</span>
              </Link>
            </Button>
            <Button type="button" onClick={() => setQuickAddOpen(true)}>
              <Plus className="h-4 w-4" strokeWidth={1.75} />
              <span>Tambah Tugas</span>
            </Button>
          </div>
        </div>
      )}

      {/* 7-Day Week Strip & Daily Progress Bar */}
      <Card>
        <CardContent className="space-y-4 p-4 sm:p-5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <CalendarDays className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
              <span className="text-sm font-semibold text-ink">Strip Mingguan</span>
              {selectedDueDate && (
                <button
                  type="button"
                  onClick={() => setSelectedDueDate('')}
                  className="ml-1 rounded-md bg-canvas px-2 py-0.5 text-xs font-medium text-burgundy hover:underline"
                >
                  Tampilkan Semua Tanggal
                </button>
              )}
            </div>
            <div className="flex items-center gap-1">
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="h-8 w-8"
                aria-label="Minggu sebelumnya"
                onClick={() => shiftWeek(-7)}
              >
                <ChevronLeft className="h-4 w-4" strokeWidth={1.75} />
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="h-8 px-2.5 text-xs"
                onClick={() => {
                  const now = new Date();
                  setWeekAnchor(now);
                  setSelectedDueDate(formatLocalDateISO(now));
                }}
              >
                Hari Ini
              </Button>
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="h-8 w-8"
                aria-label="Minggu berikutnya"
                onClick={() => shiftWeek(7)}
              >
                <ChevronRight className="h-4 w-4" strokeWidth={1.75} />
              </Button>
            </div>
          </div>

          <div className="grid grid-cols-7 gap-1.5 sm:gap-2">
            {weekDays.map((day) => {
              const isSelected = selectedDueDate === day.iso;
              const stats = summaryByDate.get(day.iso);
              const hasTasks = (stats?.total ?? 0) > 0;
              const allDone = hasTasks && (stats?.completed ?? 0) >= (stats?.total ?? 0);

              return (
                <button
                  key={day.iso}
                  type="button"
                  onClick={() => setSelectedDueDate((cur) => (cur === day.iso ? '' : day.iso))}
                  className={cn(
                    'flex flex-col items-center gap-1 rounded-lg border px-1 py-2.5 text-center transition-colors duration-150',
                    isSelected
                      ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                      : day.isToday
                        ? 'border-gold/60 bg-canvas text-ink'
                        : 'border-subtle bg-canvas/50 text-ink-secondary hover:border-burgundy/40 hover:text-ink',
                  )}
                >
                  <span className="text-[11px] font-medium">{day.shortDay}</span>
                  <span className="font-mono text-sm font-semibold tabular-nums">{day.dayNum}</span>
                  <span
                    className={cn(
                      'h-1.5 w-1.5 rounded-full',
                      !hasTasks
                        ? 'bg-transparent'
                        : allDone
                          ? isSelected
                            ? 'bg-[#FFFDF9]'
                            : 'bg-success'
                          : isSelected
                            ? 'bg-[#C9A46C]'
                            : 'bg-burgundy',
                    )}
                    title={
                      hasTasks
                        ? `${stats?.completed ?? 0}/${stats?.total ?? 0} selesai`
                        : 'Tidak ada tenggat'
                    }
                  />
                </button>
              );
            })}
          </div>

          {/* Daily Completion Progress Bar */}
          <div className="space-y-1.5 border-t border-subtle pt-3">
            <div className="flex items-center justify-between text-xs">
              <span className="font-medium text-ink-secondary">{progressStats.label}</span>
              <span className="font-mono font-semibold tabular-nums text-ink">
                {progressStats.completed}/{progressStats.total} ({progressStats.pct}%)
              </span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-canvas">
              <div
                className="h-full rounded-full bg-burgundy transition-all duration-300"
                style={{ width: `${progressStats.pct}%` }}
              />
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Filters & Search */}
      <div className="space-y-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="no-scrollbar flex flex-nowrap items-center gap-1.5 overflow-x-auto pb-0.5 sm:flex-wrap sm:overflow-visible sm:pb-0">
            {[
              { id: 'active_all' as const, label: 'Semua Aktif' },
              { id: 'todo' as const, label: 'Belum Mulai' },
              { id: 'in_progress' as const, label: 'Sedang Jalan' },
              { id: 'completed' as const, label: 'Selesai' },
              { id: 'archived' as const, label: 'Arsip' },
            ].map((tab) => (
              <button
                key={tab.id}
                type="button"
                onClick={() => setFilterTab(tab.id)}
                className={cn(
                  'shrink-0 whitespace-nowrap rounded-md px-3 py-1.5 text-xs font-medium transition-colors',
                  filterTab === tab.id
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'border border-subtle bg-surface text-ink-secondary hover:text-ink',
                )}
              >
                {tab.label}
              </button>
            ))}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="inline-flex rounded-lg border border-subtle bg-surface p-0.5">
              {(
                [
                  { id: 'list', label: 'List', icon: List },
                  { id: 'kanban', label: 'Kanban', icon: Kanban },
                  { id: 'timeline', label: 'Timeline', icon: CalendarRange },
                ] as const
              ).map((opt) => {
                const VIcon = opt.icon;
                const active = viewMode === opt.id;
                return (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => setViewMode(opt.id)}
                    className={cn(
                      'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors',
                      active
                        ? 'bg-burgundy text-[#FFFDF9]'
                        : 'text-ink-secondary hover:text-ink',
                    )}
                  >
                    <VIcon className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>{opt.label}</span>
                  </button>
                );
              })}
            </div>
            <div className="relative min-w-0 flex-1 sm:w-56 sm:flex-none">
              <Search
                className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
                strokeWidth={1.75}
              />
              <Input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Cari tugas..."
                className="h-9 pl-9 text-sm"
              />
            </div>
            {embedded && (
              <Button type="button" size="sm" onClick={() => setQuickAddOpen(true)}>
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>Tambah</span>
              </Button>
            )}
          </div>
        </div>

        {/* Category Filter Strip */}
        <div className="no-scrollbar flex flex-nowrap items-center gap-1.5 overflow-x-auto pb-0.5 sm:flex-wrap sm:overflow-visible sm:pb-0">
          <button
            type="button"
            onClick={() => setCategoryFilter('')}
            className={cn(
              'shrink-0 whitespace-nowrap rounded-full border px-3 py-1 text-xs font-medium transition-colors',
              categoryFilter === ''
                ? 'border-ink bg-ink text-canvas'
                : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
            )}
          >
            Semua Kategori
          </button>
          {categories.map((cat) => (
            <button
              key={cat.id}
              type="button"
              onClick={() => setCategoryFilter((cur) => (cur === cat.id ? '' : cat.id))}
              className={cn(
                'inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full border px-3 py-1 text-xs font-medium transition-colors',
                categoryFilter === cat.id
                  ? 'border-burgundy bg-burgundy/10 text-burgundy'
                  : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
              )}
            >
              <span
                className="h-2 w-2 rounded-full"
                style={{ backgroundColor: cat.color_hex }}
              />
              <span>{cat.name}</span>
            </button>
          ))}
          <button
            type="button"
            onClick={() =>
              setCategoryFilter((cur) => (cur === 'uncategorized' ? '' : 'uncategorized'))
            }
            className={cn(
              'shrink-0 whitespace-nowrap rounded-full border px-3 py-1 text-xs font-medium transition-colors',
              categoryFilter === 'uncategorized'
                ? 'border-burgundy bg-burgundy/10 text-burgundy'
                : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
            )}
          >
            Tanpa Kategori
          </button>
        </div>
      </div>

      {/* Tasks Content by Active View Mode (List | Kanban | Timeline) */}
      {isLoading ? (
        <div className="space-y-2.5">
          <Skeleton className="h-16 w-full" />
          <Skeleton className="h-16 w-full" />
          <Skeleton className="h-16 w-full" />
        </div>
      ) : visibleTasks.length === 0 ? (
        <Card>
          <CardContent className="p-8 text-center">
            <ListChecks className="mx-auto h-8 w-8 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-base font-semibold text-ink">Belum ada tugas pada tampilan ini</p>
            <p className="mx-auto mt-1 max-w-md text-sm text-ink-secondary">
              {selectedDueDate
                ? 'Tidak ada tugas dengan tenggat pada tanggal tersebut. Anda bisa menambah tugas baru atau memilih tanggal lain.'
                : 'Tambahkan tugas pertama Anda untuk mulai menata pekan belajar dengan tenang.'}
            </p>
            <Button type="button" className="mt-4" onClick={() => setQuickAddOpen(true)}>
              <Plus className="h-4 w-4" strokeWidth={1.75} />
              <span>Buat Tugas Baru</span>
            </Button>
          </CardContent>
        </Card>
      ) : viewMode === 'kanban' ? (
        <TasksKanbanView tasks={visibleTasks} onChangeStatus={handleChangeStatus} />
      ) : viewMode === 'timeline' ? (
        <TasksTimelineView tasks={visibleTasks} onQuickCycle={handleQuickCycle} />
      ) : (
        <div className="space-y-2">
          {visibleTasks.map((task) => {
            const urgency = getDeadlineUrgency(task.due_date, task.due_at, task.status);
            const portalUrl = extractValidHttpUrl(task.submission_location);
            const isCompleted = task.status === 'completed';

            return (
              <div
                key={task.id}
                className="flex flex-col justify-between gap-3 rounded-lg border border-subtle bg-surface p-3.5 transition-colors hover:border-burgundy/40 sm:flex-row sm:items-center sm:px-4"
              >
                <div className="flex min-w-0 items-start gap-3">
                  {/* Quick-Cycle Status Trigger */}
                  <button
                    type="button"
                    onClick={() => void handleQuickCycle(task)}
                    title={`Klik untuk ubah status (${getStatusLabel(task.status)})`}
                    aria-label={`Ubah status tugas ${task.title}`}
                    className="mt-0.5 shrink-0 rounded-full p-0.5 text-ink-secondary transition-colors hover:text-burgundy"
                  >
                    {isCompleted ? (
                      <CheckCircle2 className="h-5 w-5 animate-pop text-success" strokeWidth={1.75} />
                    ) : task.status === 'in_progress' ? (
                      <Clock3 className="h-5 w-5 text-gold" strokeWidth={1.75} />
                    ) : (
                      <Circle className="h-5 w-5 text-ink-secondary" strokeWidth={1.75} />
                    )}
                  </button>

                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Link
                        to={`/tasks/${task.id}`}
                        className={cn(
                          'truncate text-sm font-semibold hover:text-burgundy hover:underline',
                          isCompleted ? 'text-ink-secondary line-through' : 'text-ink',
                        )}
                      >
                        {task.title}
                      </Link>
                      <SoftIncompleteBadge show={
                        task.status !== 'inbox' &&
                        !task.due_date &&
                        !task.due_at &&
                        !task.category_id
                      } />
                    </div>

                    <div className="flex flex-wrap items-center gap-2 text-xs">
                      {task.category_name && (
                        <span className="inline-flex items-center gap-1.5 rounded-md border border-subtle bg-canvas px-2 py-0.5 text-ink-secondary">
                          <span
                            className="h-2 w-2 rounded-full"
                            style={{ backgroundColor: task.category_color_hex ?? '#A9824C' }}
                          />
                          <span>{task.category_name}</span>
                        </span>
                      )}

                      <Badge
                        variant={
                          task.priority === 'high'
                            ? 'destructive'
                            : task.priority === 'medium'
                              ? 'secondary'
                              : 'outline'
                        }
                      >
                        {getPriorityLabel(task.priority)}
                      </Badge>

                      {urgency && (
                        <Badge variant={urgency.tone} className="font-mono tabular-nums">
                          {urgency.label}
                        </Badge>
                      )}

                      {task.recurrence_rule && (
                        <Badge variant="outline" className="gap-1 text-burgundy">
                          <Repeat className="h-3 w-3" strokeWidth={1.75} />
                          <span>Berulang</span>
                        </Badge>
                      )}

                      {task.start_time && task.end_time && (
                        <Badge variant="outline" className="gap-1 font-mono tabular-nums">
                          <Clock3 className="h-3 w-3 text-burgundy" strokeWidth={1.75} />
                          <span>
                            {task.start_time}–{task.end_time}
                          </span>
                        </Badge>
                      )}

                      {task.habit_title && (
                        <Badge variant="secondary" className="gap-1">
                          <CalendarRange className="h-3 w-3 text-sage" strokeWidth={1.75} />
                          <span>Habit: {task.habit_title}</span>
                        </Badge>
                      )}

                      {task.checklist_total > 0 && (
                        <span className="font-mono tabular-nums text-ink-secondary">
                          Subtask {task.checklist_completed}/{task.checklist_total}
                        </span>
                      )}

                      {task.session_count > 0 && (
                        <span className="font-mono tabular-nums text-ink-secondary">
                          {task.session_count} sesi
                        </span>
                      )}

                      {portalUrl && (
                        <a
                          href={portalUrl}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center gap-1 text-burgundy hover:underline"
                        >
                          <ExternalLink className="h-3 w-3" strokeWidth={1.75} />
                          <span>Portal</span>
                        </a>
                      )}
                    </div>
                  </div>
                </div>

                <div className="flex shrink-0 items-center justify-end gap-1.5">
                  <Button asChild variant="outline" size="sm" className="h-8 px-2.5 text-xs">
                    <Link to={`/tasks/${task.id}`}>Detail</Link>
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 text-ink-secondary hover:text-ink"
                    aria-label={task.archived_at ? 'Pulihkan tugas' : 'Arsipkan tugas'}
                    onClick={() => void handleToggleArchive(task)}
                  >
                    {task.archived_at ? (
                      <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
                    ) : (
                      <Archive className="h-4 w-4" strokeWidth={1.75} />
                    )}
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 text-ink-secondary hover:text-danger"
                    aria-label="Hapus tugas"
                    onClick={() => setDeleteTarget(task)}
                  >
                    <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                  </Button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      <QuickAddDialog
        open={quickAddOpen}
        onOpenChange={setQuickAddOpen}
        defaultMode="todo"
        defaultDueDate={selectedDueDate || activeDayTarget}
      />

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(v) => {
          if (!v) setDeleteTarget(null);
        }}
        title="Hapus Tugas"
        description={`Apakah Anda yakin ingin menghapus tugas "${deleteTarget?.title ?? ''}"?`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteTask.isPending}
        onConfirm={handleConfirmDelete}
      />
    </div>
  );
}
