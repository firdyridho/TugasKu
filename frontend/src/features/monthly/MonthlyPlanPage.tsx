import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  AlertTriangle,
  ArrowUpRight,
  CalendarRange,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Circle,
  Clock,
  FolderPlus,
  Forward,
  Link2,
  Plus,
  Save,
  Sparkles,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import { useGoals } from '@/lib/api/goals';
import {
  type MonthlyChecklistItemDTO,
  type MonthlyChecklistStatus,
  type MonthlyGoalDTO,
  type MonthlyGoalStatus,
  useConvertChecklistToTask,
  useCreateMonthlyChecklist,
  useCreateMonthlyGoal,
  useCreateMonthlySection,
  useDeleteMonthlyChecklist,
  useDeleteMonthlyGoal,
  useDeleteMonthlySection,
  useLinkChecklistToTask,
  useMonthlyPlan,
  useUpdateMonthlyChecklist,
  useUpdateMonthlyFocus,
  useUpdateMonthlyGoal,
} from '@/lib/api/monthly';
import { useTasks } from '@/lib/api/tasks';
import { cn } from '@/lib/utils';
import { CarryForwardModal } from './CarryForwardModal';

const MONTH_NAMES = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
];

const CHECKLIST_STATUS_LABELS: Record<MonthlyChecklistStatus, string> = {
  pending: 'Belum',
  in_progress: 'Berjalan',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  archived: 'Diarsipkan',
};

interface MonthlyPlanPageProps {
  embedded?: boolean;
}

export function MonthlyPlanPage({ embedded = false }: MonthlyPlanPageProps) {
  const params = useParams<{ year?: string; month?: string }>();
  const navigate = useNavigate();

  const now = useMemo(() => new Date(), []);
  const currentYear = now.getFullYear();
  const currentMonth = now.getMonth() + 1;

  const [embeddedPeriod, setEmbeddedPeriod] = useState({
    year: currentYear,
    month: currentMonth,
  });

  const parsedYear = Number(params.year);
  const parsedMonth = Number(params.month);
  const hasValidRouteParams =
    !embedded &&
    Number.isInteger(parsedYear) &&
    parsedYear >= 2000 &&
    Number.isInteger(parsedMonth) &&
    parsedMonth >= 1 &&
    parsedMonth <= 12;

  const year = embedded
    ? embeddedPeriod.year
    : hasValidRouteParams
      ? parsedYear
      : currentYear;
  const month = embedded
    ? embeddedPeriod.month
    : hasValidRouteParams
      ? parsedMonth
      : currentMonth;

  const goToPeriod = (y: number, m: number) => {
    if (embedded) {
      setEmbeddedPeriod({ year: y, month: m });
    } else {
      navigate(`/monthly/${y}/${m}`);
    }
  };

  const stepMonth = (delta: number) => {
    const d = new Date(year, month - 1 + delta, 1);
    goToPeriod(d.getFullYear(), d.getMonth() + 1);
  };

  const { data: plan, isLoading } = useMonthlyPlan(year, month);
  const { data: globalGoals = [] } = useGoals();
  const { data: tasksData } = useTasks({ archived: 'active', per_page: 100 });
  const linkableTasks = tasksData?.data ?? [];

  const updateFocus = useUpdateMonthlyFocus(year, month);
  const createSection = useCreateMonthlySection(year, month);
  const deleteSection = useDeleteMonthlySection(year, month);
  const createGoal = useCreateMonthlyGoal(year, month);
  const updateGoal = useUpdateMonthlyGoal(year, month);
  const deleteGoal = useDeleteMonthlyGoal(year, month);
  const createChecklist = useCreateMonthlyChecklist(year, month);
  const updateChecklist = useUpdateMonthlyChecklist(year, month);
  const deleteChecklist = useDeleteMonthlyChecklist(year, month);
  const convertToTask = useConvertChecklistToTask(year, month);
  const linkToTask = useLinkChecklistToTask(year, month);

  const [focusText, setFocusText] = useState('');
  const [newSectionTitle, setNewSectionTitle] = useState('');
  const [newChecklistTitles, setNewChecklistTitles] = useState<Record<string, string>>({});

  // Create / Edit Goal modal
  const [goalModalOpen, setGoalModalOpen] = useState(false);
  const [editingGoal, setEditingGoal] = useState<MonthlyGoalDTO | null>(null);
  const [goalTitle, setGoalTitle] = useState('');
  const [goalSectionId, setGoalSectionId] = useState('none');
  const [goalGlobalId, setGoalGlobalId] = useState('none');
  const [goalTargetDate, setGoalTargetDate] = useState('');
  const [goalNotes, setGoalNotes] = useState('');

  // Carry forward & Link task modals
  const [carryTarget, setCarryTarget] = useState<MonthlyGoalDTO | null>(null);
  const [linkTargetItem, setLinkTargetItem] = useState<MonthlyChecklistItemDTO | null>(null);
  const [selectedLinkTaskId, setSelectedLinkTaskId] = useState('none');
  const [deleteGoalTarget, setDeleteGoalTarget] = useState<MonthlyGoalDTO | null>(null);

  useEffect(() => {
    setFocusText(plan?.main_focus ?? '');
  }, [plan?.main_focus, year, month]);

  const handleSaveFocus = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await updateFocus.mutateAsync(focusText.trim() || null);
      toast.success('Fokus utama bulan disimpan');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan fokus bulan');
    }
  };

  const handleAddSection = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newSectionTitle.trim();
    if (!title) return;
    try {
      await createSection.mutateAsync({ title });
      setNewSectionTitle('');
      toast.success('Seksi ditambahkan');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menambah seksi');
    }
  };

  const openGoalModal = (presetSectionId = 'none', goal?: MonthlyGoalDTO) => {
    if (goal) {
      setEditingGoal(goal);
      setGoalTitle(goal.title);
      setGoalSectionId(goal.section_id ?? 'none');
      setGoalGlobalId(goal.global_goal_id ?? 'none');
      setGoalTargetDate(goal.target_date ?? '');
      setGoalNotes(goal.notes ?? '');
    } else {
      setEditingGoal(null);
      setGoalTitle('');
      setGoalSectionId(presetSectionId);
      setGoalGlobalId('none');
      setGoalTargetDate('');
      setGoalNotes('');
    }
    setGoalModalOpen(true);
  };

  const handleSaveGoal = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = goalTitle.trim();
    if (!title) {
      toast.error('Judul goal bulanan wajib diisi');
      return;
    }

    const payload = {
      title,
      section_id: goalSectionId === 'none' ? null : goalSectionId,
      global_goal_id: goalGlobalId === 'none' ? null : goalGlobalId,
      target_date: goalTargetDate || null,
      notes: goalNotes.trim() || null,
    };

    try {
      if (editingGoal) {
        await updateGoal.mutateAsync({ id: editingGoal.id, data: payload });
        toast.success('Goal bulanan diperbarui');
      } else {
        await createGoal.mutateAsync(payload);
        toast.success('Goal bulanan ditambahkan');
      }
      setGoalModalOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan goal bulanan');
    }
  };

  const handleAddChecklist = async (goalId: string) => {
    const title = (newChecklistTitles[goalId] ?? '').trim();
    if (!title) return;
    try {
      await createChecklist.mutateAsync({ goalId, title });
      setNewChecklistTitles((prev) => ({ ...prev, [goalId]: '' }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menambah checklist');
    }
  };

  const handleCycleChecklist = async (item: MonthlyChecklistItemDTO) => {
    const order: MonthlyChecklistStatus[] = ['pending', 'in_progress', 'completed'];
    const idx = order.indexOf(item.status);
    const next = order[(idx + 1) % order.length] ?? 'pending';
    try {
      await updateChecklist.mutateAsync({ id: item.id, data: { status: next } });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mengubah status checklist');
    }
  };

  const handleConvertToTask = async (item: MonthlyChecklistItemDTO) => {
    try {
      const res = await convertToTask.mutateAsync(item.id);
      toast.success('Berhasil dijadikan Task aktif', {
        action: (
          <Link
            to={`/tasks/${res.task_id}`}
            className="rounded-md bg-burgundy px-2.5 py-1 text-xs font-medium text-[#FFFDF9]"
          >
            Buka Tugas
          </Link>
        ),
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mengonversi ke tugas');
    }
  };

  const handleLinkTaskSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!linkTargetItem) return;
    try {
      await linkToTask.mutateAsync({
        id: linkTargetItem.id,
        task_id: selectedLinkTaskId === 'none' ? null : selectedLinkTaskId,
      });
      setLinkTargetItem(null);
      toast.success('Tautan tugas diperbarui');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menautkan tugas');
    }
  };

  // Group goals by section_id + unsectioned
  const groupedGoals = useMemo(() => {
    if (!plan) return [];
    const groups: { id: string | null; title: string; goals: MonthlyGoalDTO[] }[] = [];

    for (const sec of plan.sections) {
      groups.push({
        id: sec.id,
        title: sec.title,
        goals: plan.goals.filter((g) => g.section_id === sec.id),
      });
    }

    const unsectioned = plan.goals.filter(
      (g) => !g.section_id || !plan.sections.some((s) => s.id === g.section_id),
    );
    if (unsectioned.length > 0 || groups.length === 0) {
      groups.unshift({
        id: null,
        title: groups.length === 0 ? 'Daftar Goal Bulanan' : 'Umum / Tanpa Seksi',
        goals: unsectioned,
      });
    }
    return groups;
  }, [plan]);

  const renderMonthlyGoalCard = (goal: MonthlyGoalDTO) => {
    const hasProgress = goal.progress_percent !== null;
    const pct = hasProgress ? Math.min(100, Math.max(0, Math.round(goal.progress_percent!))) : 0;

    return (
      <Card key={goal.id} className="transition-colors duration-150">
        <CardHeader className="pb-3">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <CardTitle className="text-base">{goal.title}</CardTitle>
                {goal.origin_monthly_goal_id && (
                  <Badge variant="gold" className="text-[11px]">
                    Carry Forward
                  </Badge>
                )}
                {goal.global_goal_id && goal.global_goal_title && (
                  <Link to={`/goals/${goal.global_goal_id}`} className="inline-flex">
                    <Badge variant="outline" className="text-[11px] hover:border-burgundy/50">
                      Goal: {goal.global_goal_title}
                    </Badge>
                  </Link>
                )}
              </div>
              {goal.notes && <CardDescription>{goal.notes}</CardDescription>}
              {goal.target_date && (
                <p className="font-mono text-xs tabular-nums text-ink-secondary">
                  Target: {goal.target_date}
                </p>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-1.5">
              <Select
                value={goal.status}
                onValueChange={(val: MonthlyGoalStatus) =>
                  void updateGoal.mutateAsync({ id: goal.id, data: { status: val } })
                }
              >
                <SelectTrigger className="h-8 w-32 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="active">Aktif</SelectItem>
                  <SelectItem value="completed">Selesai</SelectItem>
                  <SelectItem value="archived">Diarsipkan</SelectItem>
                  <SelectItem value="cancelled">Dibatalkan</SelectItem>
                </SelectContent>
              </Select>

              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => setCarryTarget(goal)}
              >
                <Forward className="mr-1 h-3.5 w-3.5" />
                Carry Forward
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() => openGoalModal(goal.section_id ?? 'none', goal)}
              >
                Edit
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                className="text-danger hover:text-danger"
                onClick={() => setDeleteGoalTarget(goal)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          {/* Checklist Progress (shows N/A when 0 active items) */}
          <div className="space-y-1.5 pt-2">
            <div className="flex items-center justify-between text-xs">
              <span className="font-mono tabular-nums text-ink-secondary">
                Checklist aktif: {goal.completed_active}/{goal.active_total}
              </span>
              <span className="font-mono font-semibold tabular-nums text-ink">
                {hasProgress ? `${pct}%` : 'N/A'}
              </span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-elevated">
              <div
                className={cn(
                  'h-full rounded-full transition-all duration-500 ease-out',
                  !hasProgress ? 'w-0' : pct >= 100 ? 'bg-sage' : 'bg-burgundy',
                )}
                style={hasProgress ? { width: `${pct}%` } : undefined}
              />
            </div>
          </div>
        </CardHeader>

        <CardContent className="space-y-3 border-t border-subtle pt-4">
          {goal.checklist_items.length > 0 && (
            <div className="space-y-2">
              {goal.checklist_items.map((item) => {
                const isExcluded = item.status === 'cancelled' || item.status === 'archived';
                return (
                  <div
                    key={item.id}
                    className={cn(
                      'flex flex-col gap-2 rounded-lg border border-subtle bg-surface px-3 py-2 sm:flex-row sm:items-center sm:justify-between',
                      isExcluded && 'opacity-65',
                    )}
                  >
                    <div className="flex min-w-0 items-start gap-2.5">
                      <button
                        type="button"
                        onClick={() => void handleCycleChecklist(item)}
                        className="mt-0.5 shrink-0 text-ink-secondary hover:text-burgundy"
                        aria-label="Ubah status checklist"
                      >
                        {item.status === 'completed' ? (
                          <CheckCircle2 className="h-4 w-4 text-sage" strokeWidth={2} />
                        ) : item.status === 'in_progress' ? (
                          <Clock className="h-4 w-4 text-gold" strokeWidth={2} />
                        ) : (
                          <Circle className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>

                      <div className="min-w-0 space-y-1">
                        <p
                          className={cn(
                            'text-sm font-medium',
                            item.status === 'completed'
                              ? 'text-ink-secondary line-through'
                              : 'text-ink',
                          )}
                        >
                          {item.title}
                        </p>

                        <div className="flex flex-wrap items-center gap-1.5">
                          <Badge variant="outline" className="text-[11px]">
                            {CHECKLIST_STATUS_LABELS[item.status]}
                          </Badge>

                          {item.linked_task_id ? (
                            <Link to={`/tasks/${item.linked_task_id}`} className="inline-flex">
                              <Badge variant="secondary" className="gap-1 text-[11px] hover:opacity-90">
                                <Link2 className="h-3 w-3" />
                                <span className="max-w-[180px] truncate">
                                  Task: {item.linked_task_title ?? 'Terhubung'}
                                </span>
                                <ArrowUpRight className="h-3 w-3" />
                              </Badge>
                            </Link>
                          ) : item.unlinked_reason ? (
                            <Badge variant="warning" className="gap-1 text-[11px]">
                              <AlertTriangle className="h-3 w-3" />
                              <span>Tugas tertaut dibatalkan/dihapus</span>
                            </Badge>
                          ) : null}
                        </div>
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center gap-1 sm:shrink-0">
                      <Select
                        value={item.status}
                        onValueChange={(val: MonthlyChecklistStatus) =>
                          void updateChecklist.mutateAsync({
                            id: item.id,
                            data: { status: val },
                          })
                        }
                      >
                        <SelectTrigger className="h-7 w-28 text-xs">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="pending">Belum</SelectItem>
                          <SelectItem value="in_progress">Berjalan</SelectItem>
                          <SelectItem value="completed">Selesai</SelectItem>
                          <SelectItem value="cancelled">Dibatalkan</SelectItem>
                          <SelectItem value="archived">Diarsipkan</SelectItem>
                        </SelectContent>
                      </Select>

                      {!item.linked_task_id && (
                        <>
                          <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            className="h-7 px-2 text-xs"
                            disabled={convertToTask.isPending}
                            onClick={() => void handleConvertToTask(item)}
                          >
                            Jadikan Tugas
                          </Button>
                          <Button
                            type="button"
                            size="sm"
                            variant="ghost"
                            className="h-7 px-2 text-xs"
                            onClick={() => {
                              setLinkTargetItem(item);
                              setSelectedLinkTaskId('none');
                            }}
                          >
                            <Link2 className="mr-1 h-3 w-3" />
                            Tautkan
                          </Button>
                        </>
                      )}

                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        className="h-7 px-2 text-danger hover:text-danger"
                        onClick={() => void deleteChecklist.mutateAsync(item.id)}
                        aria-label="Hapus item checklist"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}

          {/* Add Checklist Item */}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void handleAddChecklist(goal.id);
            }}
            className="flex gap-2"
          >
            <Input
              value={newChecklistTitles[goal.id] ?? ''}
              onChange={(e) =>
                setNewChecklistTitles((prev) => ({ ...prev, [goal.id]: e.target.value }))
              }
              placeholder="Tambah item checklist..."
              className="h-8 text-sm"
            />
            <Button type="submit" size="sm" variant="outline" className="h-8">
              <Plus className="mr-1 h-3.5 w-3.5" />
              Item
            </Button>
          </form>
        </CardContent>
      </Card>
    );
  };

  return (
    <div className={cn(embedded ? 'space-y-6' : 'mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6')}>
      {/* Header & Month Navigator */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          {embedded ? (
            <h2 className="font-display text-2xl text-ink">Rencana Bulanan</h2>
          ) : (
            <h1 className="font-display text-3xl text-ink">Rencana Bulanan</h1>
          )}
          <p className="mt-1 text-sm text-ink-secondary">
            Lazy Creation menjaga bulan kosong tetap bersih. Hubungkan item checklist ke tugas atau teruskan ke bulan depan lewat Carry Forward.
          </p>
        </div>

        <div className="flex items-center gap-1.5 rounded-lg border border-subtle bg-surface p-1">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => stepMonth(-1)}
            aria-label="Bulan sebelumnya"
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <span className="min-w-[140px] text-center font-mono text-sm font-semibold tabular-nums text-ink">
            {MONTH_NAMES[month - 1]} {year}
          </span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => stepMonth(1)}
            aria-label="Bulan berikutnya"
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
          {(year !== currentYear || month !== currentMonth) && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => goToPeriod(currentYear, currentMonth)}
            >
              Bulan Ini
            </Button>
          )}
        </div>
      </div>

      {isLoading || !plan ? (
        <div className="space-y-4">
          <Skeleton className="h-32 w-full rounded-xl" />
          <Skeleton className="h-48 w-full rounded-xl" />
        </div>
      ) : (
        <>
          {/* Lazy Creation Empty Notice when month has not been persisted yet */}
          {!plan.exists && (
            <Card className="border-dashed bg-elevated/30">
              <CardContent className="flex flex-col items-start justify-between gap-4 p-5 sm:flex-row sm:items-center">
                <div className="flex items-start gap-3">
                  <CalendarRange className="mt-0.5 h-5 w-5 shrink-0 text-burgundy" />
                  <div>
                    <p className="text-sm font-semibold text-ink">
                      Belum ada rencana untuk {MONTH_NAMES[month - 1]} {year}
                    </p>
                    <p className="mt-0.5 text-xs text-ink-secondary">
                      Dokumen rencana baru akan dibuat otomatis saat Anda menyimpan fokus utama, membuat seksi, atau menambah goal pertama.
                    </p>
                  </div>
                </div>
                <Button size="sm" onClick={() => openGoalModal()}>
                  <Plus className="mr-1.5 h-4 w-4" />
                  Buat Goal Bulanan
                </Button>
              </CardContent>
            </Card>
          )}

          {/* Main Focus Editor */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-base">
                <Sparkles className="h-4 w-4 text-gold" strokeWidth={1.75} />
                <span>Fokus Utama — {MONTH_NAMES[month - 1]} {year}</span>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <form onSubmit={(e) => void handleSaveFocus(e)} className="space-y-3">
                <Textarea
                  rows={2}
                  value={focusText}
                  onChange={(e) => setFocusText(e.target.value)}
                  placeholder="Tuliskan prioritas atau tema utama bulan ini..."
                />
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-xs text-ink-secondary">
                    {plan.exists ? 'Tersimpan di rencana bulan ini' : 'Akan dibuat otomatis saat disimpan'}
                  </span>
                  <Button type="submit" size="sm" disabled={updateFocus.isPending}>
                    <Save className="mr-1.5 h-3.5 w-3.5" />
                    Simpan Fokus
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>

          {/* Sections & Action Bar */}
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <form onSubmit={(e) => void handleAddSection(e)} className="flex flex-1 gap-2 sm:max-w-sm">
              <Input
                value={newSectionTitle}
                onChange={(e) => setNewSectionTitle(e.target.value)}
                placeholder="Tambah seksi (mis. Kuliah, Karir)..."
                className="h-9"
              />
              <Button type="submit" size="sm" variant="outline" disabled={createSection.isPending}>
                <FolderPlus className="mr-1.5 h-4 w-4" />
                Seksi
              </Button>
            </form>

            <Button onClick={() => openGoalModal()} size="sm">
              <Plus className="mr-1.5 h-4 w-4" />
              Goal Bulanan Baru
            </Button>
          </div>

          {/* Sections + Goals */}
          <div className="space-y-6">
            {groupedGoals.map((group) => (
              <section key={group.id ?? 'unsectioned'} className="space-y-3">
                <div className="flex items-center justify-between border-b border-subtle pb-2">
                  <div className="flex items-center gap-2">
                    <h3 className="text-sm font-semibold uppercase tracking-wider text-ink">
                      {group.title}
                    </h3>
                    <span className="font-mono text-xs tabular-nums text-ink-secondary">
                      ({group.goals.length})
                    </span>
                  </div>
                  <div className="flex items-center gap-1.5">
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      onClick={() => openGoalModal(group.id ?? 'none')}
                    >
                      <Plus className="mr-1 h-3.5 w-3.5" />
                      Tambah Goal
                    </Button>
                    {group.id && (
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        className="text-danger hover:text-danger"
                        onClick={() => void deleteSection.mutateAsync(group.id!)}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    )}
                  </div>
                </div>

                {group.goals.length === 0 ? (
                  <p className="py-3 text-sm text-ink-secondary">
                    Belum ada goal pada kelompok ini.
                  </p>
                ) : (
                  <div className="space-y-3">
                    {group.goals.map((goal) => renderMonthlyGoalCard(goal))}
                  </div>
                )}
              </section>
            ))}
          </div>
        </>
      )}

      {/* Create / Edit Monthly Goal Modal */}
      <Dialog open={goalModalOpen} onOpenChange={setGoalModalOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {editingGoal ? 'Edit Goal Bulanan' : 'Goal Bulanan Baru'}
            </DialogTitle>
            <DialogDescription>
              Kelompokkan ke dalam seksi dan opsional hubungkan ke Goal Jangka Panjang.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={(e) => void handleSaveGoal(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="mg-title">
                Judul Goal <span className="text-danger">*</span>
              </Label>
              <Input
                id="mg-title"
                value={goalTitle}
                onChange={(e) => setGoalTitle(e.target.value)}
                placeholder="Mis. Selesaikan 3 bab draf laporan"
                required
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Seksi</Label>
                <Select value={goalSectionId} onValueChange={setGoalSectionId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Seksi</SelectItem>
                    {plan?.sections.map((sec) => (
                      <SelectItem key={sec.id} value={sec.id}>
                        {sec.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label>Tautkan Goal Global (opsional)</Label>
                <Select value={goalGlobalId} onValueChange={setGoalGlobalId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tidak Ditautkan</SelectItem>
                    {globalGoals.map((g) => (
                      <SelectItem key={g.id} value={g.id}>
                        {g.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="mg-date">Target Tanggal (opsional)</Label>
              <Input
                id="mg-date"
                type="date"
                value={goalTargetDate}
                onChange={(e) => setGoalTargetDate(e.target.value)}
                className="font-mono tabular-nums"
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="mg-notes">Catatan (opsional)</Label>
              <Textarea
                id="mg-notes"
                rows={2}
                value={goalNotes}
                onChange={(e) => setGoalNotes(e.target.value)}
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setGoalModalOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createGoal.isPending || updateGoal.isPending}>
                {editingGoal ? 'Simpan' : 'Tambah Goal'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Link Existing Task Modal */}
      <Dialog
        open={Boolean(linkTargetItem)}
        onOpenChange={(open) => {
          if (!open) setLinkTargetItem(null);
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">Tautkan ke Tugas Aktif</DialogTitle>
            <DialogDescription>
              Status item checklist akan mengikuti status tugas tertaut secara otomatis.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={(e) => void handleLinkTaskSubmit(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label>Pilih Tugas</Label>
              <Select value={selectedLinkTaskId} onValueChange={setSelectedLinkTaskId}>
                <SelectTrigger>
                  <SelectValue placeholder="Pilih tugas" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Lepas Tautan</SelectItem>
                  {linkableTasks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>
                      {t.title} ({t.status})
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setLinkTargetItem(null)}>
                Batal
              </Button>
              <Button type="submit" disabled={linkToTask.isPending}>
                Simpan Tautan
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Carry Forward Modal */}
      <CarryForwardModal
        open={Boolean(carryTarget)}
        onOpenChange={(open) => {
          if (!open) setCarryTarget(null);
        }}
        sourceYear={year}
        sourceMonth={month}
        goal={carryTarget}
      />

      {/* Delete Goal Confirmation */}
      <ConfirmDialog
        open={Boolean(deleteGoalTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteGoalTarget(null);
        }}
        title="Hapus Goal Bulanan?"
        description={`Goal "${deleteGoalTarget?.title ?? ''}" beserta daftar checklist-nya akan dihapus dari bulan ini.`}
        confirmLabel="Hapus Goal"
        destructive
        loading={deleteGoal.isPending}
        onConfirm={async () => {
          if (!deleteGoalTarget) return;
          try {
            await deleteGoal.mutateAsync(deleteGoalTarget.id);
            toast.success('Goal bulanan dihapus');
            setDeleteGoalTarget(null);
          } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus goal bulanan');
          }
        }}
      />
    </div>
  );
}
