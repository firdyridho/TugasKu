import { useMemo, useState } from 'react';
import {
  Archive,
  ArchiveRestore,
  CalendarCheck,
  CalendarDays,
  Check,
  Clock,
  Coffee,
  Flame,
  History,
  Link2,
  Pencil,
  Plus,
  Search,
  SkipForward,
  Trash2,
  X,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { useCategories } from '@/lib/api/categories';
import { DAY_OF_WEEK_OPTIONS, type DayOfWeek } from '@/lib/api/courses';
import {
  type ExceptionType,
  type HabitDTO,
  type HabitDailyStatus,
  type HabitType,
  type ScheduleDayDTO,
  type ScheduleType,
  useArchiveHabit,
  useCreateHabit,
  useCreateHabitLog,
  useDeleteHabit,
  useDeleteHabitException,
  useDeleteHabitLog,
  useHabitDetail,
  useHabits,
  useSetHabitDailyStatus,
  useUpdateHabit,
  useUpsertHabitException,
} from '@/lib/api/habits';
import { useTasks } from '@/lib/api/tasks';
import { Link } from 'react-router-dom';
import { cn } from '@/lib/utils';

interface HabitsPageProps {
  embedded?: boolean;
}

interface HabitFormState {
  title: string;
  category_id: string;
  habit_type: HabitType;
  schedule_type: ScheduleType;
  target_value: string;
  unit: string;
  weekly_quota: string;
  start_time: string;
  end_time: string;
  linked_task_id: string;
  notes: string;
  selectedDays: DayOfWeek[];
  fixedRestDays: DayOfWeek[];
}

function getLocalISODate(date = new Date()): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

const DEFAULT_FORM: HabitFormState = {
  title: '',
  category_id: 'none',
  habit_type: 'binary',
  schedule_type: 'daily',
  target_value: '30',
  unit: 'menit',
  weekly_quota: '3',
  start_time: '',
  end_time: '',
  linked_task_id: 'none',
  notes: '',
  selectedDays: ['monday', 'tuesday', 'wednesday', 'thursday', 'friday'],
  fixedRestDays: [],
};

const SCHEDULE_LABELS: Record<ScheduleType, string> = {
  daily: 'Harian',
  selected_days: 'Hari Tertentu',
  weekly_quota: 'Kuota Mingguan',
};

function buildScheduleDays(form: HabitFormState): ScheduleDayDTO[] | undefined {
  if (form.schedule_type === 'daily') {
    return form.fixedRestDays.map((day_of_week) => ({
      day_of_week,
      is_rest_day: true,
    }));
  }
  if (form.schedule_type === 'selected_days') {
    return form.selectedDays.map((day_of_week) => ({
      day_of_week,
      is_rest_day: false,
    }));
  }
  return undefined;
}

export function HabitsPage({ embedded = false }: HabitsPageProps) {
  const [search, setSearch] = useState('');
  const [showArchived, setShowArchived] = useState(false);

  const [formOpen, setFormOpen] = useState(false);
  const [editingHabit, setEditingHabit] = useState<HabitDTO | null>(null);
  const [form, setForm] = useState<HabitFormState>(DEFAULT_FORM);

  const [detailHabitId, setDetailHabitId] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<HabitDTO | null>(null);
  const [quickValues, setQuickValues] = useState<Record<string, string>>({});

  // Retroactive logging inputs inside the 30-day detail modal
  const [retroDate, setRetroDate] = useState(() => getLocalISODate());
  const [retroValue, setRetroValue] = useState('1');
  const [retroNotes, setRetroNotes] = useState('');

  const { data: habits = [], isLoading } = useHabits(showArchived, search);
  const { data: categories = [] } = useCategories();
  const { data: tasksRes } = useTasks({ archived: 'active', per_page: 100 });
  const availableTasks = useMemo(
    () => (tasksRes?.data ?? []).filter((t) => t.status !== 'cancelled'),
    [tasksRes?.data],
  );
  const { data: habitDetail, isLoading: loadingDetail } = useHabitDetail(detailHabitId ?? undefined);

  const createHabit = useCreateHabit();
  const updateHabit = useUpdateHabit();
  const archiveHabit = useArchiveHabit();
  const deleteHabit = useDeleteHabit();
  const setDailyStatus = useSetHabitDailyStatus();
  const createLog = useCreateHabitLog();
  const deleteLog = useDeleteHabitLog();
  const upsertException = useUpsertHabitException();
  const deleteException = useDeleteHabitException();

  const todayISO = useMemo(() => getLocalISODate(), []);

  const summary = useMemo(() => {
    const active = habits.filter((h) => !h.archived_at);
    const completedToday = active.filter((h) => h.today_completed).length;
    const bestStreak = active.reduce((max, h) => Math.max(max, h.daily_streak, h.weekly_streak), 0);
    return {
      activeCount: active.length,
      completedToday,
      bestStreak,
    };
  }, [habits]);

  const openCreateModal = () => {
    setEditingHabit(null);
    setForm(DEFAULT_FORM);
    setFormOpen(true);
  };

  const openEditModal = (habit: HabitDTO) => {
    setEditingHabit(habit);
    setForm({
      title: habit.title,
      category_id: habit.category_id ?? 'none',
      habit_type: habit.habit_type,
      schedule_type: habit.schedule_type,
      target_value: habit.target_value != null ? String(habit.target_value) : '1',
      unit: habit.unit ?? '',
      weekly_quota: habit.weekly_quota != null ? String(habit.weekly_quota) : '3',
      start_time: habit.start_time ?? '',
      end_time: habit.end_time ?? '',
      linked_task_id: habit.linked_tasks?.[0]?.id ?? 'none',
      notes: habit.notes ?? '',
      selectedDays: habit.schedule_days
        .filter((d) => !d.is_rest_day)
        .map((d) => d.day_of_week),
      fixedRestDays: habit.schedule_days
        .filter((d) => d.is_rest_day)
        .map((d) => d.day_of_week),
    });
    setFormOpen(true);
  };

  const toggleWeekday = (key: 'selectedDays' | 'fixedRestDays', day: DayOfWeek) => {
    setForm((prev) => {
      const exists = prev[key].includes(day);
      return {
        ...prev,
        [key]: exists ? prev[key].filter((d) => d !== day) : [...prev[key], day],
      };
    });
  };

  const handleSaveHabit = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = form.title.trim();
    if (!title) {
      toast.error('Judul kebiasaan wajib diisi');
      return;
    }

    if (form.habit_type === 'measurable') {
      const targetNum = Number(form.target_value);
      if (!Number.isFinite(targetNum) || targetNum <= 0) {
        toast.error('Target terukur harus lebih besar dari 0');
        return;
      }
    }

    if (form.schedule_type === 'selected_days' && form.selectedDays.length === 0) {
      toast.error('Pilih minimal satu hari aktif untuk jadwal hari tertentu');
      return;
    }

    const weeklyQuota =
      form.schedule_type === 'weekly_quota' ? Number(form.weekly_quota) : undefined;
    if (
      form.schedule_type === 'weekly_quota' &&
      (!Number.isInteger(weeklyQuota) || (weeklyQuota ?? 0) < 1 || (weeklyQuota ?? 0) > 7)
    ) {
      toast.error('Kuota mingguan harus antara 1 sampai 7 hari');
      return;
    }

    if ((form.start_time && !form.end_time) || (!form.start_time && form.end_time)) {
      toast.error('Isi jam mulai dan jam selesai secara berpasangan');
      return;
    }
    if (form.start_time && form.end_time && form.end_time <= form.start_time) {
      toast.error('Jam selesai harus lebih akhir dari jam mulai');
      return;
    }

    const payload = {
      title,
      category_id: form.category_id === 'none' ? null : form.category_id,
      habit_type: form.habit_type,
      schedule_type: form.schedule_type,
      target_value: form.habit_type === 'measurable' ? Number(form.target_value) : null,
      unit: form.habit_type === 'measurable' ? form.unit.trim() || null : null,
      weekly_quota: form.schedule_type === 'weekly_quota' ? weeklyQuota ?? null : null,
      start_time: form.start_time || null,
      end_time: form.end_time || null,
      linked_task_id: form.linked_task_id === 'none' ? null : form.linked_task_id,
      notes: form.notes.trim() || null,
      schedule_days: buildScheduleDays(form),
    };

    try {
      if (editingHabit) {
        await updateHabit.mutateAsync({ id: editingHabit.id, data: payload });
        toast.success('Kebiasaan berhasil diperbarui');
      } else {
        await createHabit.mutateAsync(payload);
        toast.success('Kebiasaan baru ditambahkan');
      }
      setFormOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan kebiasaan');
    }
  };

  const handleQuickLog = async (habit: HabitDTO, customValue?: number) => {
    const val =
      habit.habit_type === 'binary'
        ? 1
        : customValue ?? Number(quickValues[habit.id] ?? '1');

    if (!Number.isFinite(val) || val <= 0) {
      toast.error('Masukkan nilai log lebih dari 0');
      return;
    }

    try {
      await createLog.mutateAsync({
        habitId: habit.id,
        log_date: todayISO,
        value: val,
      });
      if (habit.habit_type === 'measurable') {
        setQuickValues((prev) => ({ ...prev, [habit.id]: '' }));
      }
      toast.success('Progres hari ini tercatat');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mencatat progres');
    }
  };

  const handleSetHabitStatus = async (habit: HabitDTO, nextStatus: HabitDailyStatus) => {
    try {
      await setDailyStatus.mutateAsync({
        habitId: habit.id,
        date: todayISO,
        status: nextStatus,
      });
      const label =
        nextStatus === 'completed'
          ? 'Tandai Selesai'
          : nextStatus === 'in_progress'
            ? 'Sedang Dikerjakan'
            : 'Belum Dikerjakan';
      toast.success(
        habit.linked_tasks && habit.linked_tasks.length > 0
          ? `Status "${habit.title}" & tugas tertaut diubah ke ${label}.`
          : `Status "${habit.title}" diubah ke ${label}.`,
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal memperbarui status kebiasaan');
    }
  };

  const handleToggleException = async (
    habitId: string,
    date: string,
    type: ExceptionType,
  ) => {
    try {
      await upsertException.mutateAsync({
        habitId,
        exception_date: date,
        exception_type: type,
      });
      toast.success(
        type === 'rest_day' ? 'Ditandai sebagai Rest Day' : 'Ditandai sebagai Skip Day',
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal memperbarui pengecualian hari');
    }
  };

  const handleRemoveException = async (habitId: string, exceptionId: string) => {
    try {
      await deleteException.mutateAsync({ habitId, exceptionId });
      toast.success('Pengecualian hari dihapus');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menghapus pengecualian');
    }
  };

  const handleRetroLogSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!habitDetail) return;

    const val = habitDetail.habit_type === 'binary' ? 1 : Number(retroValue);
    if (!Number.isFinite(val) || val <= 0) {
      toast.error('Nilai log harus lebih besar dari 0');
      return;
    }

    try {
      await createLog.mutateAsync({
        habitId: habitDetail.id,
        log_date: retroDate,
        value: val,
        notes: retroNotes.trim() || undefined,
      });
      setRetroNotes('');
      toast.success(`Log tanggal ${retroDate} berhasil dicatat`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mencatat log retroaktif');
    }
  };

  const minRetroISO = useMemo(() => {
    const d = new Date();
    d.setDate(d.getDate() - 30);
    return getLocalISODate(d);
  }, []);

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          {embedded ? (
            <h2 className="font-display text-2xl text-ink">Pelacak Kebiasaan</h2>
          ) : (
            <h1 className="font-display text-3xl text-ink">Pelacak Kebiasaan</h1>
          )}
          <p className="mt-1 text-sm text-ink-secondary">
            Bangun konsistensi harian dan mingguan dengan dukungan Rest Day, multi-log terukur, dan riwayat 30 hari.
          </p>
        </div>
        <Button onClick={openCreateModal} className="shrink-0">
          <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
          Kebiasaan Baru
        </Button>
      </div>

      {/* Summary Strip */}
      <div className="grid gap-3 sm:grid-cols-3">
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Kebiasaan Aktif
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.activeCount}
              </p>
            </div>
            <CalendarCheck className="h-5 w-5 text-burgundy" strokeWidth={1.75} />
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Tuntas Hari Ini
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.completedToday}/{summary.activeCount}
              </p>
            </div>
            <Check className="h-5 w-5 text-sage" strokeWidth={1.75} />
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Streak Terbaik
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.bestStreak}
              </p>
            </div>
            <Flame className="h-5 w-5 text-gold" strokeWidth={1.75} />
          </CardContent>
        </Card>
      </div>

      {/* Filter Bar */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative flex-1 sm:max-w-sm">
          <Search
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            strokeWidth={1.75}
          />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari kebiasaan..."
            className="pl-9"
          />
        </div>
        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant={showArchived ? 'outline' : 'secondary'}
            size="sm"
            onClick={() => setShowArchived(false)}
          >
            Aktif
          </Button>
          <Button
            type="button"
            variant={showArchived ? 'secondary' : 'outline'}
            size="sm"
            onClick={() => setShowArchived(true)}
          >
            Semua &amp; Arsip
          </Button>
        </div>
      </div>

      {/* Habits List */}
      {isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-32 w-full rounded-xl" />
          <Skeleton className="h-32 w-full rounded-xl" />
        </div>
      ) : habits.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <CalendarCheck className="h-10 w-10 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-base font-medium text-ink">
              Belum ada kebiasaan yang sesuai
            </p>
            <p className="mt-1 max-w-sm text-sm text-ink-secondary">
              Mulai dari satu kebiasaan kecil setiap hari, atau aktifkan filter arsip untuk melihat riwayat lama.
            </p>
            <Button onClick={openCreateModal} variant="outline" className="mt-4">
              <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
              Buat Kebiasaan Pertama
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-3">
          {habits.map((habit) => {
            const clampedBar = Math.min(100, Math.max(0, habit.today_percent));
            const fixedRestLabels = habit.schedule_days
              .filter((d) => d.is_rest_day)
              .map(
                (d) => DAY_OF_WEEK_OPTIONS.find((opt) => opt.value === d.day_of_week)?.short ?? d.day_of_week,
              );
            const selectedDayLabels = habit.schedule_days
              .filter((d) => !d.is_rest_day)
              .map(
                (d) => DAY_OF_WEEK_OPTIONS.find((opt) => opt.value === d.day_of_week)?.short ?? d.day_of_week,
              );

            return (
              <Card
                key={habit.id}
                className={cn(
                  'transition-colors duration-150',
                  habit.archived_at && 'opacity-75',
                )}
              >
                <CardContent className="p-4 sm:p-5">
                  <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                    {/* Left Info */}
                    <div className="min-w-0 flex-1 space-y-2.5">
                      <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-base font-semibold text-ink">{habit.title}</h3>
                        {habit.category_name && (
                          <Badge variant="outline" className="gap-1.5">
                            <span
                              className="h-2 w-2 rounded-full"
                              style={{ backgroundColor: habit.category_color_hex ?? '#738C78' }}
                            />
                            {habit.category_name}
                          </Badge>
                        )}
                        <Badge variant="secondary">
                          {habit.habit_type === 'binary' ? 'Biner' : 'Terukur'}
                        </Badge>
                        <Badge variant="outline">
                          {SCHEDULE_LABELS[habit.schedule_type]}
                          {habit.schedule_type === 'weekly_quota' && habit.weekly_quota
                            ? ` (${habit.weekly_quota}x/mgg)`
                            : ''}
                        </Badge>
                        {habit.start_time && habit.end_time ? (
                          <Badge variant="outline" className="gap-1 font-mono tabular-nums">
                            <Clock className="h-3 w-3 text-burgundy" strokeWidth={1.75} />
                            {habit.start_time}–{habit.end_time}
                          </Badge>
                        ) : (
                          habit.schedule_type !== 'weekly_quota' && (
                            <Badge variant="outline" className="text-ink-secondary">
                              Seharian
                            </Badge>
                          )
                        )}
                        {habit.archived_at && <Badge variant="outline">Diarsipkan</Badge>}
                      </div>

                      {habit.linked_tasks && habit.linked_tasks.length > 0 && (
                        <div className="flex flex-wrap items-center gap-1.5 text-xs">
                          <span className="inline-flex items-center gap-1 text-ink-secondary">
                            <Link2 className="h-3 w-3 text-burgundy" strokeWidth={1.75} />
                            Tugas tertaut:
                          </span>
                          {habit.linked_tasks.map((lt) => (
                            <Link
                              key={lt.id}
                              to={`/tasks/${lt.id}`}
                              className="inline-flex items-center gap-1 rounded-md border border-burgundy/25 bg-burgundy/5 px-2 py-0.5 font-medium text-burgundy hover:underline"
                            >
                              {lt.title}
                            </Link>
                          ))}
                        </div>
                      )}

                      {habit.notes && (
                        <p className="text-sm text-ink-secondary">{habit.notes}</p>
                      )}

                      {/* Schedule metadata */}
                      <div className="flex flex-wrap items-center gap-3 text-xs text-ink-secondary">
                        {habit.schedule_type === 'daily' && fixedRestLabels.length > 0 && (
                          <span>Rest day tetap: {fixedRestLabels.join(', ')}</span>
                        )}
                        {habit.schedule_type === 'selected_days' && selectedDayLabels.length > 0 && (
                          <span>Hari aktif: {selectedDayLabels.join(', ')}</span>
                        )}
                        {habit.schedule_type === 'weekly_quota' && (
                          <span className="font-mono tabular-nums">
                            Minggu ini: {habit.week_unique_days}/{habit.weekly_quota ?? 1} hari unik
                          </span>
                        )}
                      </div>

                      {/* Streaks + Today Status Badges */}
                      <div className="flex flex-wrap items-center gap-2 pt-0.5">
                        <Badge variant="outline" className="gap-1 font-mono tabular-nums">
                          <Flame className="h-3.5 w-3.5 text-gold" strokeWidth={1.75} />
                          Harian: {habit.daily_streak}
                        </Badge>
                        <Badge variant="outline" className="gap-1 font-mono tabular-nums">
                          <CalendarCheck className="h-3.5 w-3.5 text-sage" strokeWidth={1.75} />
                          Mingguan: {habit.weekly_streak}
                        </Badge>

                        {habit.today_exception ? (
                          <Badge
                            variant={
                              habit.today_exception.exception_type === 'rest_day'
                                ? 'secondary'
                                : 'gold'
                            }
                            className="gap-1.5"
                          >
                            {habit.today_exception.exception_type === 'rest_day'
                              ? 'Rest Day Hari Ini'
                              : 'Skip Day Hari Ini'}
                            <button
                              type="button"
                              onClick={() =>
                                void handleRemoveException(habit.id, habit.today_exception!.id)
                              }
                              className="rounded-full p-0.5 hover:bg-black/10"
                              aria-label="Hapus pengecualian hari ini"
                            >
                              <X className="h-3 w-3" />
                            </button>
                          </Badge>
                        ) : !habit.today_scheduled ? (
                          <Badge variant="outline">Hari Libur Terjadwal</Badge>
                        ) : habit.today_completed ? (
                          <Badge variant="success" className="animate-pop gap-1">
                            <Check className="h-3 w-3" strokeWidth={2} />
                            Tuntas Hari Ini
                          </Badge>
                        ) : habit.today_status === 'in_progress' ? (
                          <Badge variant="gold" className="gap-1">
                            <Clock className="h-3 w-3" strokeWidth={1.75} />
                            Sedang Dikerjakan
                          </Badge>
                        ) : null}
                      </div>

                      {/* Measurable progress */}
                      {habit.habit_type === 'measurable' && (
                        <div className="max-w-md space-y-1.5 pt-1">
                          <div className="flex items-center justify-between text-xs">
                            <span className="font-mono tabular-nums text-ink">
                              {habit.today_value} / {habit.target_value ?? 1}{' '}
                              {habit.unit ?? 'unit'}
                            </span>
                            <span
                              className={cn(
                                'font-mono font-semibold tabular-nums',
                                habit.today_percent >= 100 ? 'text-sage' : 'text-ink-secondary',
                              )}
                            >
                              {Math.round(habit.today_percent)}%
                            </span>
                          </div>
                          <div className="h-2 w-full overflow-hidden rounded-full bg-elevated">
                            <div
                              className={cn(
                                'h-full rounded-full transition-all duration-500 ease-out',
                                habit.today_percent >= 100 ? 'bg-sage' : 'bg-burgundy',
                              )}
                              style={{ width: `${clampedBar}%` }}
                            />
                          </div>
                        </div>
                      )}
                    </div>

                    {/* Right Action Controls */}
                    <div className="flex flex-col gap-2 lg:items-end">
                      {!habit.archived_at && (
                        <div className="flex flex-wrap items-center gap-2">
                          {habit.habit_type === 'binary' ? (
                            <div className="inline-flex rounded-lg border border-subtle bg-canvas p-0.5">
                              {[
                                { id: 'pending' as const, label: 'Belum' },
                                { id: 'in_progress' as const, label: 'Sedang' },
                                { id: 'completed' as const, label: 'Selesai' },
                              ].map((opt) => {
                                const current = habit.today_completed
                                  ? 'completed'
                                  : habit.today_status || 'pending';
                                const active = current === opt.id;
                                return (
                                  <button
                                    key={opt.id}
                                    type="button"
                                    disabled={setDailyStatus.isPending}
                                    onClick={() => void handleSetHabitStatus(habit, opt.id)}
                                    className={cn(
                                      'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                                      active
                                        ? opt.id === 'completed'
                                          ? 'bg-sage text-[#FFFDF9]'
                                          : opt.id === 'in_progress'
                                            ? 'bg-gold text-[#FFFDF9]'
                                            : 'bg-surface text-ink shadow-sm'
                                        : 'text-ink-secondary hover:text-ink',
                                    )}
                                  >
                                    {opt.label}
                                  </button>
                                );
                              })}
                            </div>
                          ) : (
                            <div className="flex flex-wrap items-center gap-1.5">
                              {!habit.today_completed && (
                                <Button
                                  size="sm"
                                  variant={habit.today_status === 'in_progress' ? 'secondary' : 'outline'}
                                  disabled={setDailyStatus.isPending}
                                  onClick={() =>
                                    void handleSetHabitStatus(
                                      habit,
                                      habit.today_status === 'in_progress' ? 'pending' : 'in_progress',
                                    )
                                  }
                                >
                                  {habit.today_status === 'in_progress' ? 'Sedang' : 'Mulai'}
                                </Button>
                              )}
                              <Input
                                type="number"
                                step="any"
                                min="0.1"
                                placeholder={`+${habit.unit || 'nilai'}`}
                                value={quickValues[habit.id] ?? ''}
                                onChange={(e) =>
                                  setQuickValues((prev) => ({
                                    ...prev,
                                    [habit.id]: e.target.value,
                                  }))
                                }
                                className="h-8 w-24 font-mono text-xs tabular-nums"
                              />
                              <Button
                                size="sm"
                                disabled={createLog.isPending}
                                onClick={() => void handleQuickLog(habit)}
                              >
                                <Plus className="mr-1 h-3.5 w-3.5" />
                                Log
                              </Button>
                            </div>
                          )}

                          <Button
                            size="sm"
                            variant="outline"
                            title="Tandai Rest Day hari ini (menjaga streak)"
                            onClick={() => void handleToggleException(habit.id, todayISO, 'rest_day')}
                          >
                            <Coffee className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                            Rest
                          </Button>
                          <Button
                            size="sm"
                            variant="outline"
                            title="Tandai Skip Day hari ini"
                            onClick={() => void handleToggleException(habit.id, todayISO, 'skip_day')}
                          >
                            <SkipForward className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                            Skip
                          </Button>
                        </div>
                      )}

                      <div className="flex flex-wrap items-center gap-1.5">
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => {
                            setDetailHabitId(habit.id);
                            setRetroDate(todayISO);
                            setRetroValue('1');
                          }}
                        >
                          <History className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                          Riwayat 30 Hari
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => openEditModal(habit)}>
                          <Pencil className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                          Edit
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() =>
                            void archiveHabit.mutateAsync({
                              id: habit.id,
                              archived: !habit.archived_at,
                            })
                          }
                        >
                          {habit.archived_at ? (
                            <>
                              <ArchiveRestore className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                              Pulihkan
                            </>
                          ) : (
                            <>
                              <Archive className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                              Arsipkan
                            </>
                          )}
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          className="text-danger hover:text-danger"
                          onClick={() => setDeleteTarget(habit)}
                        >
                          <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </Button>
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}

      {/* Create / Edit Habit Dialog */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {editingHabit ? 'Edit Kebiasaan' : 'Kebiasaan Baru'}
            </DialogTitle>
            <DialogDescription>
              Field bertanda <span className="text-danger">*</span> wajib diisi. Pilih jenis pelacakan dan jadwal yang sesuai.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={(e) => void handleSaveHabit(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="habit-title">
                Judul Kebiasaan <span className="text-danger">*</span>
              </Label>
              <Input
                id="habit-title"
                value={form.title}
                onChange={(e) => setForm((p) => ({ ...p, title: e.target.value }))}
                placeholder="Mis. Membaca buku 30 menit"
                required
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>
                  Tipe Pelacakan <span className="text-danger">*</span>
                </Label>
                <Select
                  value={form.habit_type}
                  onValueChange={(val: HabitType) =>
                    setForm((p) => ({ ...p, habit_type: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="binary">Biner (Selesai / Belum)</SelectItem>
                    <SelectItem value="measurable">Terukur (Target Angka)</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label>
                  Pola Jadwal <span className="text-danger">*</span>
                </Label>
                <Select
                  value={form.schedule_type}
                  onValueChange={(val: ScheduleType) =>
                    setForm((p) => ({ ...p, schedule_type: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="daily">Setiap Hari (+ Rest Day)</SelectItem>
                    <SelectItem value="selected_days">Hari Tertentu</SelectItem>
                    <SelectItem value="weekly_quota">Kuota Mingguan</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>

            {form.habit_type === 'measurable' && (
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="habit-target">Target Harian</Label>
                  <Input
                    id="habit-target"
                    type="number"
                    step="any"
                    min="0.1"
                    value={form.target_value}
                    onChange={(e) => setForm((p) => ({ ...p, target_value: e.target.value }))}
                    className="font-mono tabular-nums"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="habit-unit">Satuan</Label>
                  <Input
                    id="habit-unit"
                    value={form.unit}
                    onChange={(e) => setForm((p) => ({ ...p, unit: e.target.value }))}
                    placeholder="menit / halaman / gelas"
                  />
                </div>
              </div>
            )}

            {form.schedule_type === 'daily' && (
              <div className="space-y-2 rounded-lg border border-subtle bg-elevated/50 p-3">
                <Label>Rest Day Tetap Mingguan (opsional)</Label>
                <p className="text-xs text-ink-secondary">
                  Hari yang dipilih dianggap hari istirahat terjadwal dan tidak memutus streak.
                </p>
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {DAY_OF_WEEK_OPTIONS.map((d) => {
                    const active = form.fixedRestDays.includes(d.value);
                    return (
                      <Button
                        key={d.value}
                        type="button"
                        size="sm"
                        variant={active ? 'secondary' : 'outline'}
                        onClick={() => toggleWeekday('fixedRestDays', d.value)}
                      >
                        {d.short}
                      </Button>
                    );
                  })}
                </div>
              </div>
            )}

            {form.schedule_type === 'selected_days' && (
              <div className="space-y-2 rounded-lg border border-subtle bg-elevated/50 p-3">
                <Label>Hari Aktif Terjadwal</Label>
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {DAY_OF_WEEK_OPTIONS.map((d) => {
                    const active = form.selectedDays.includes(d.value);
                    return (
                      <Button
                        key={d.value}
                        type="button"
                        size="sm"
                        variant={active ? 'default' : 'outline'}
                        onClick={() => toggleWeekday('selectedDays', d.value)}
                      >
                        {d.short}
                      </Button>
                    );
                  })}
                </div>
              </div>
            )}

            {form.schedule_type === 'weekly_quota' && (
              <div className="space-y-1.5">
                <Label htmlFor="habit-quota">Target Hari Unik per Minggu (1–7)</Label>
                <Input
                  id="habit-quota"
                  type="number"
                  min={1}
                  max={7}
                  value={form.weekly_quota}
                  onChange={(e) => setForm((p) => ({ ...p, weekly_quota: e.target.value }))}
                  className="font-mono tabular-nums"
                />
              </div>
            )}

            <div className="space-y-1.5">
              <Label>Kategori (opsional)</Label>
              <Select
                value={form.category_id}
                onValueChange={(val) => setForm((p) => ({ ...p, category_id: val }))}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Pilih kategori" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Tanpa Kategori</SelectItem>
                  {categories.map((cat) => (
                    <SelectItem key={cat.id} value={cat.id}>
                      {cat.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2 rounded-lg border border-subtle bg-elevated/40 p-3">
              <Label className="flex items-center gap-1.5">
                <Clock className="h-3.5 w-3.5 text-burgundy" strokeWidth={1.75} />
                <span>Rentang Jam di Kalender (opsional)</span>
              </Label>
              <p className="text-xs text-ink-secondary">
                Isi jam jika ingin muncul di slot jam Kalender Mingguan; kosongkan agar diletakkan di baris Seharian.
              </p>
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1">
                  <Label htmlFor="habit-start-time" className="text-xs text-ink-secondary">
                    Jam Mulai
                  </Label>
                  <Input
                    id="habit-start-time"
                    type="time"
                    value={form.start_time}
                    onChange={(e) => setForm((p) => ({ ...p, start_time: e.target.value }))}
                    className="font-mono tabular-nums"
                  />
                </div>
                <div className="space-y-1">
                  <Label htmlFor="habit-end-time" className="text-xs text-ink-secondary">
                    Jam Selesai
                  </Label>
                  <Input
                    id="habit-end-time"
                    type="time"
                    value={form.end_time}
                    onChange={(e) => setForm((p) => ({ ...p, end_time: e.target.value }))}
                    className="font-mono tabular-nums"
                  />
                </div>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label>Tautkan ke Tugas (opsional)</Label>
              <Select
                value={form.linked_task_id}
                onValueChange={(val) => setForm((p) => ({ ...p, linked_task_id: val }))}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Pilih tugas untuk disinkronkan" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Tanpa Tugas Tertaut</SelectItem>
                  {availableTasks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>
                      {t.title}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <p className="text-[11px] text-ink-secondary">
                Status Belum, Sedang, dan Selesai akan ikut tersinkron otomatis antara Kebiasaan dan Tugas ini.
              </p>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="habit-notes">Catatan (opsional)</Label>
              <Textarea
                id="habit-notes"
                rows={2}
                value={form.notes}
                onChange={(e) => setForm((p) => ({ ...p, notes: e.target.value }))}
                placeholder="Pemicu waktu atau detail pelaksanaan..."
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createHabit.isPending || updateHabit.isPending}
              >
                {editingHabit ? 'Simpan Perubahan' : 'Buat Kebiasaan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* 30-Day Retroactive Detail Modal */}
      <Dialog
        open={Boolean(detailHabitId)}
        onOpenChange={(open) => {
          if (!open) setDetailHabitId(null);
        }}
      >
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {habitDetail?.title ?? 'Riwayat 30 Hari Kebiasaan'}
            </DialogTitle>
            <DialogDescription>
              Catat log retroaktif hingga 30 hari ke belakang, kelola pengecualian Rest/Skip, atau hapus entri log.
            </DialogDescription>
          </DialogHeader>

          {loadingDetail || !habitDetail ? (
            <div className="space-y-3 py-4">
              <Skeleton className="h-24 w-full" />
              <Skeleton className="h-40 w-full" />
            </div>
          ) : (
            <div className="space-y-6">
              {/* Retroactive Add Form */}
              <form
                onSubmit={(e) => void handleRetroLogSubmit(e)}
                className="space-y-3 rounded-xl border border-subtle bg-elevated/40 p-4"
              >
                <p className="text-sm font-medium text-ink">Catat Log / Pengecualian (Maks. 30 Hari Terakhir)</p>
                <div className="grid gap-3 sm:grid-cols-3">
                  <div className="space-y-1">
                    <Label htmlFor="retro-date" className="text-xs">
                      Tanggal
                    </Label>
                    <Input
                      id="retro-date"
                      type="date"
                      min={minRetroISO}
                      max={todayISO}
                      value={retroDate}
                      onChange={(e) => setRetroDate(e.target.value)}
                      className="font-mono text-xs tabular-nums"
                    />
                  </div>
                  {habitDetail.habit_type === 'measurable' && (
                    <div className="space-y-1">
                      <Label htmlFor="retro-value" className="text-xs">
                        Nilai ({habitDetail.unit || 'unit'})
                      </Label>
                      <Input
                        id="retro-value"
                        type="number"
                        step="any"
                        min="0.1"
                        value={retroValue}
                        onChange={(e) => setRetroValue(e.target.value)}
                        className="font-mono text-xs tabular-nums"
                      />
                    </div>
                  )}
                  <div className="space-y-1">
                    <Label htmlFor="retro-notes" className="text-xs">
                      Catatan
                    </Label>
                    <Input
                      id="retro-notes"
                      value={retroNotes}
                      onChange={(e) => setRetroNotes(e.target.value)}
                      placeholder="Opsional..."
                      className="text-xs"
                    />
                  </div>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button type="submit" size="sm" disabled={createLog.isPending}>
                    <Plus className="mr-1 h-3.5 w-3.5" />
                    Simpan Log
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => void handleToggleException(habitDetail.id, retroDate, 'rest_day')}
                  >
                    <Coffee className="mr-1 h-3.5 w-3.5" />
                    Tandai Rest Day
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => void handleToggleException(habitDetail.id, retroDate, 'skip_day')}
                  >
                    <SkipForward className="mr-1 h-3.5 w-3.5" />
                    Tandai Skip Day
                  </Button>
                </div>
              </form>

              {/* 30-Day Grid */}
              <div className="space-y-2">
                <h4 className="flex items-center gap-1.5 text-sm font-semibold text-ink">
                  <CalendarDays className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                  Ringkasan 30 Hari Terakhir
                </h4>
                <div className="grid grid-cols-5 gap-2 sm:grid-cols-6">
                  {habitDetail.recent_days.map((day) => {
                    const shortDate = day.date.slice(5);
                    return (
                      <button
                        key={day.date}
                        type="button"
                        onClick={() => setRetroDate(day.date)}
                        className={cn(
                          'flex flex-col items-start rounded-lg border p-2 text-left transition-colors',
                          retroDate === day.date ? 'border-burgundy ring-1 ring-burgundy' : 'border-subtle',
                          day.is_completed
                            ? 'bg-sage/15'
                            : day.exception_type === 'rest_day'
                              ? 'bg-elevated'
                              : day.exception_type === 'skip_day'
                                ? 'bg-gold/15'
                                : 'bg-surface',
                        )}
                      >
                        <span className="font-mono text-[11px] font-medium tabular-nums text-ink">
                          {shortDate}
                        </span>
                        <span className="mt-1 font-mono text-[10px] tabular-nums text-ink-secondary">
                          {day.exception_type === 'rest_day'
                            ? 'Rest'
                            : day.exception_type === 'skip_day'
                              ? 'Skip'
                              : habitDetail.habit_type === 'measurable'
                                ? `${Math.round(day.percent)}%`
                                : day.is_completed
                                  ? 'Tuntas'
                                  : day.is_scheduled
                                    ? '-'
                                    : 'Libur'}
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Individual Logs List */}
              <div className="space-y-2">
                <h4 className="text-sm font-semibold text-ink">
                  Entri Log ({habitDetail.logs.length})
                </h4>
                {habitDetail.logs.length === 0 ? (
                  <p className="text-sm text-ink-secondary">Belum ada entri log dalam 30 hari terakhir.</p>
                ) : (
                  <div className="max-h-52 space-y-1.5 overflow-y-auto pr-1">
                    {habitDetail.logs.map((log) => (
                      <div
                        key={log.id}
                        className="flex items-center justify-between rounded-lg border border-subtle bg-surface px-3 py-2 text-sm"
                      >
                        <div className="min-w-0">
                          <span className="font-mono text-xs tabular-nums text-ink">
                            {log.log_date}
                          </span>
                          <span className="mx-2 font-mono text-xs font-semibold tabular-nums text-burgundy">
                            +{log.value} {habitDetail.unit ?? ''}
                          </span>
                          {log.notes && (
                            <span className="text-xs text-ink-secondary">— {log.notes}</span>
                          )}
                        </div>
                        <Button
                          type="button"
                          size="sm"
                          variant="ghost"
                          className="h-7 px-2 text-danger hover:text-danger"
                          onClick={() =>
                            void deleteLog.mutateAsync({
                              logId: log.id,
                              habitId: habitDetail.id,
                            })
                          }
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </Button>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {/* Exceptions List */}
              {habitDetail.exceptions.length > 0 && (
                <div className="space-y-2">
                  <h4 className="text-sm font-semibold text-ink">Pengecualian Hari</h4>
                  <div className="flex flex-wrap gap-2">
                    {habitDetail.exceptions.map((exc) => (
                      <Badge key={exc.id} variant="outline" className="gap-1.5 font-mono text-xs tabular-nums">
                        {exc.exception_date} ({exc.exception_type === 'rest_day' ? 'Rest' : 'Skip'})
                        <button
                          type="button"
                          onClick={() =>
                            void handleRemoveException(habitDetail.id, exc.id)
                          }
                          aria-label="Hapus pengecualian"
                        >
                          <X className="h-3 w-3" />
                        </button>
                      </Badge>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation */}
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Hapus Kebiasaan?"
        description={`Kebiasaan "${deleteTarget?.title ?? ''}" beserta histori log-nya akan dihapus dari daftar aktif.`}
        confirmLabel="Hapus Kebiasaan"
        destructive
        loading={deleteHabit.isPending}
        onConfirm={async () => {
          if (!deleteTarget) return;
          try {
            await deleteHabit.mutateAsync(deleteTarget.id);
            toast.success('Kebiasaan dihapus');
            setDeleteTarget(null);
          } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus kebiasaan');
          }
        }}
      />
    </div>
  );
}
