import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ChevronRight,
  Flag,
  FolderGit2,
  Pencil,
  Plus,
  Search,
  Target,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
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
import {
  GOAL_STATUS_OPTIONS,
  GOAL_TYPE_OPTIONS,
  type GoalDTO,
  type GoalStatus,
  type GoalType,
  PROGRESS_MODE_OPTIONS,
  type ProgressMode,
  useArchiveGoal,
  useCreateGoal,
  useDeleteGoal,
  useGoals,
  useUpdateGoal,
} from '@/lib/api/goals';
import { cn } from '@/lib/utils';

interface GoalsPageProps {
  embedded?: boolean;
}

interface GoalFormState {
  title: string;
  parent_goal_id: string;
  category_id: string;
  goal_type: GoalType;
  status: GoalStatus;
  progress_mode: ProgressMode;
  current_value: string;
  target_value: string;
  manual_progress: string;
  start_date: string;
  target_date: string;
  description: string;
}

const DEFAULT_FORM: GoalFormState = {
  title: '',
  parent_goal_id: 'none',
  category_id: 'none',
  goal_type: 'monthly',
  status: 'in_progress',
  progress_mode: 'milestone',
  current_value: '0',
  target_value: '100',
  manual_progress: '0',
  start_date: '',
  target_date: '',
  description: '',
};

function getStatusBadgeVariant(
  status: GoalStatus,
): 'default' | 'secondary' | 'success' | 'warning' | 'destructive' | 'outline' | 'gold' {
  switch (status) {
    case 'completed':
      return 'success';
    case 'in_progress':
      return 'gold';
    case 'on_hold':
      return 'warning';
    case 'cancelled':
      return 'destructive';
    default:
      return 'outline';
  }
}

function getGoalProgressSummary(goal: GoalDTO): string {
  if (goal.progress_mode === 'milestone') {
    return `${goal.milestone_completed_total}/${goal.milestone_active_total} milestone`;
  }
  if (goal.progress_mode === 'numeric') {
    return `${goal.current_value}/${goal.target_value ?? 0}`;
  }
  return `${Math.round(goal.progress_percent)}% manual`;
}

export function GoalsPage({ embedded = false }: GoalsPageProps) {
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('all');
  const [typeFilter, setTypeFilter] = useState('all');
  const [showArchived, setShowArchived] = useState(false);

  const [formOpen, setFormOpen] = useState(false);
  const [editingGoal, setEditingGoal] = useState<GoalDTO | null>(null);
  const [form, setForm] = useState<GoalFormState>(DEFAULT_FORM);
  const [deleteTarget, setDeleteTarget] = useState<GoalDTO | null>(null);

  const { data: goals = [], isLoading } = useGoals({
    includeArchived: showArchived,
    status: statusFilter,
    goalType: typeFilter,
    search,
  });
  const { data: allRootCandidates = [] } = useGoals({ includeArchived: false });
  const { data: categories = [] } = useCategories();

  const createGoal = useCreateGoal();
  const updateGoal = useUpdateGoal();
  const archiveGoal = useArchiveGoal();
  const deleteGoal = useDeleteGoal();

  const rootGoalOptions = useMemo(
    () =>
      allRootCandidates.filter(
        (g) => !g.parent_goal_id && g.id !== editingGoal?.id,
      ),
    [allRootCandidates, editingGoal],
  );

  // Build 2-level hierarchy grouping
  const { roots, childrenByParent, orphanChildren } = useMemo(() => {
    const rootList = goals.filter((g) => !g.parent_goal_id);
    const rootIds = new Set(rootList.map((r) => r.id));
    const map = new Map<string, GoalDTO[]>();
    const orphans: GoalDTO[] = [];

    for (const g of goals) {
      if (!g.parent_goal_id) continue;
      if (rootIds.has(g.parent_goal_id)) {
        const list = map.get(g.parent_goal_id) ?? [];
        list.push(g);
        map.set(g.parent_goal_id, list);
      } else {
        orphans.push(g);
      }
    }
    return { roots: rootList, childrenByParent: map, orphanChildren: orphans };
  }, [goals]);

  const summary = useMemo(() => {
    const active = goals.filter((g) => !g.archived_at && g.status !== 'cancelled');
    const completed = active.filter((g) => g.status === 'completed').length;
    const avg =
      active.length > 0
        ? Math.round(
            active.reduce((sum, g) => sum + g.progress_percent, 0) / active.length,
          )
        : 0;
    return { activeCount: active.length, completed, avg };
  }, [goals]);

  const openCreateModal = (presetParentId?: string) => {
    setEditingGoal(null);
    setForm({
      ...DEFAULT_FORM,
      parent_goal_id: presetParentId ?? 'none',
    });
    setFormOpen(true);
  };

  const openEditModal = (goal: GoalDTO) => {
    setEditingGoal(goal);
    setForm({
      title: goal.title,
      parent_goal_id: goal.parent_goal_id ?? 'none',
      category_id: goal.category_id ?? 'none',
      goal_type: goal.goal_type,
      status: goal.status,
      progress_mode: goal.progress_mode,
      current_value: String(goal.current_value ?? 0),
      target_value: goal.target_value != null ? String(goal.target_value) : '100',
      manual_progress: String(goal.manual_progress ?? 0),
      start_date: goal.start_date ?? '',
      target_date: goal.target_date ?? '',
      description: goal.description ?? '',
    });
    setFormOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = form.title.trim();
    if (!title) {
      toast.error('Judul goal wajib diisi');
      return;
    }

    if (form.progress_mode === 'numeric') {
      const target = Number(form.target_value);
      if (!Number.isFinite(target) || target <= 0) {
        toast.error('Target numerik harus lebih besar dari 0');
        return;
      }
    }

    const manualNum = Number(form.manual_progress);
    if (
      form.progress_mode === 'manual' &&
      (!Number.isFinite(manualNum) || manualNum < 0 || manualNum > 100)
    ) {
      toast.error('Progres manual harus di antara 0 dan 100');
      return;
    }

    const payload = {
      title,
      parent_goal_id: form.parent_goal_id === 'none' ? null : form.parent_goal_id,
      category_id: form.category_id === 'none' ? null : form.category_id,
      goal_type: form.goal_type,
      status: form.status,
      progress_mode: form.progress_mode,
      current_value: form.progress_mode === 'numeric' ? Number(form.current_value) || 0 : undefined,
      target_value: form.progress_mode === 'numeric' ? Number(form.target_value) : null,
      manual_progress: form.progress_mode === 'manual' ? manualNum : undefined,
      start_date: form.start_date || null,
      target_date: form.target_date || null,
      description: form.description.trim() || null,
    };

    try {
      if (editingGoal) {
        await updateGoal.mutateAsync({ id: editingGoal.id, data: payload });
        toast.success('Goal diperbarui');
      } else {
        await createGoal.mutateAsync(payload);
        toast.success('Goal baru dibuat');
      }
      setFormOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan goal');
    }
  };

  const renderGoalCard = (goal: GoalDTO, isChild = false) => {
    const statusLabel =
      GOAL_STATUS_OPTIONS.find((s) => s.value === goal.status)?.label ?? goal.status;
    const typeLabel =
      GOAL_TYPE_OPTIONS.find((t) => t.value === goal.goal_type)?.label ?? goal.goal_type;
    const pct = Math.min(100, Math.max(0, Math.round(goal.progress_percent)));
    const missingTargetDate = !goal.target_date;

    return (
      <Card
        key={goal.id}
        className={cn(
          'transition-colors duration-150',
          isChild && 'border-l-4 border-l-gold bg-surface/80',
          goal.archived_at && 'opacity-75',
        )}
      >
        <CardContent className="p-4 sm:p-5">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
            <div className="min-w-0 flex-1 space-y-2.5">
              <div className="flex flex-wrap items-center gap-2">
                {isChild && goal.parent_goal_title && (
                  <Badge variant="outline" className="gap-1 text-xs">
                    <FolderGit2 className="h-3 w-3" />
                    {goal.parent_goal_title}
                  </Badge>
                )}
                <Link
                  to={`/goals/${goal.id}`}
                  className="text-base font-semibold text-ink hover:text-burgundy hover:underline"
                >
                  {goal.title}
                </Link>
                <Badge variant={getStatusBadgeVariant(goal.status)}>{statusLabel}</Badge>
                <Badge variant="secondary">{typeLabel}</Badge>
                {goal.category_name && (
                  <Badge variant="outline" className="gap-1.5">
                    <span
                      className="h-2 w-2 rounded-full"
                      style={{ backgroundColor: goal.category_color_hex ?? '#738C78' }}
                    />
                    {goal.category_name}
                  </Badge>
                )}
                <SoftIncompleteBadge
                  show={missingTargetDate}
                  label="Target tanggal kosong"
                />
                {goal.archived_at && <Badge variant="outline">Diarsipkan</Badge>}
              </div>

              {goal.description && (
                <p className="line-clamp-2 text-sm text-ink-secondary">{goal.description}</p>
              )}

              {/* Progress Bar */}
              <div className="max-w-lg space-y-1.5 pt-0.5">
                <div className="flex items-center justify-between text-xs">
                  <span className="font-mono tabular-nums text-ink-secondary">
                    {getGoalProgressSummary(goal)}
                  </span>
                  <span className="font-mono font-semibold tabular-nums text-ink">
                    {pct}%
                  </span>
                </div>
                <div className="h-2 w-full overflow-hidden rounded-full bg-elevated">
                  <div
                    className={cn(
                      'h-full rounded-full transition-all duration-500 ease-out',
                      pct >= 100 ? 'bg-sage' : 'bg-burgundy',
                    )}
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>

              {/* Meta */}
              <div className="flex flex-wrap items-center gap-3 font-mono text-xs tabular-nums text-ink-secondary">
                {goal.target_date && <span>Target: {goal.target_date}</span>}
                <span>{goal.linked_tasks_count} tugas tertaut</span>
                {!goal.parent_goal_id && goal.child_count > 0 && (
                  <span>{goal.child_count} sub-goal</span>
                )}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-1.5 lg:shrink-0">
              {!isChild && !goal.parent_goal_id && !goal.archived_at && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => openCreateModal(goal.id)}
                >
                  <Plus className="mr-1 h-3.5 w-3.5" />
                  Sub-Goal
                </Button>
              )}
              <Button asChild size="sm" variant="outline">
                <Link to={`/goals/${goal.id}`}>
                  <span>Detail</span>
                  <ChevronRight className="ml-1 h-3.5 w-3.5" />
                </Link>
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() => openEditModal(goal)}
                aria-label="Edit goal"
              >
                <Pencil className="h-3.5 w-3.5" />
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() =>
                  void archiveGoal.mutateAsync({
                    id: goal.id,
                    archived: !goal.archived_at,
                  })
                }
                aria-label={goal.archived_at ? 'Pulihkan goal' : 'Arsipkan goal'}
              >
                {goal.archived_at ? (
                  <ArchiveRestore className="h-3.5 w-3.5" />
                ) : (
                  <Archive className="h-3.5 w-3.5" />
                )}
              </Button>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                className="text-danger hover:text-danger"
                onClick={() => setDeleteTarget(goal)}
                aria-label="Hapus goal"
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    );
  };

  return (
    <div className={cn(embedded ? 'space-y-6' : 'mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6')}>
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          {embedded ? (
            <h2 className="font-display text-2xl text-ink">Tujuan &amp; Milestone</h2>
          ) : (
            <h1 className="font-display text-3xl text-ink">Tujuan &amp; Milestone</h1>
          )}
          <p className="mt-1 text-sm text-ink-secondary">
            Hierarki tujuan 2 tingkat (Parent Goal &amp; Sub-Goal) dengan mode progres Milestone, Numerik, atau Manual.
          </p>
        </div>
        <Button onClick={() => openCreateModal()} className="shrink-0">
          <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
          Goal Baru
        </Button>
      </div>

      {/* Summary Cards */}
      <div className="grid gap-3 sm:grid-cols-3">
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Goal Aktif
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.activeCount}
              </p>
            </div>
            <Target className="h-5 w-5 text-burgundy" strokeWidth={1.75} />
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Tercapai
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.completed}
              </p>
            </div>
            <Flag className="h-5 w-5 text-sage" strokeWidth={1.75} />
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center justify-between p-4">
            <div>
              <p className="text-xs font-medium uppercase tracking-wider text-ink-secondary">
                Rata-rata Progres
              </p>
              <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-ink">
                {summary.avg}%
              </p>
            </div>
            <FolderGit2 className="h-5 w-5 text-gold" strokeWidth={1.75} />
          </CardContent>
        </Card>
      </div>

      {/* Filter Bar */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative flex-1 sm:max-w-xs">
          <Search
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
            strokeWidth={1.75}
          />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari goal..."
            className="pl-9"
          />
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Select value={statusFilter} onValueChange={setStatusFilter}>
            <SelectTrigger className="w-36">
              <SelectValue placeholder="Status" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Semua Status</SelectItem>
              {GOAL_STATUS_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          <Select value={typeFilter} onValueChange={setTypeFilter}>
            <SelectTrigger className="w-36">
              <SelectValue placeholder="Periode" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Semua Periode</SelectItem>
              {GOAL_TYPE_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          <Button
            type="button"
            variant={showArchived ? 'secondary' : 'outline'}
            size="sm"
            onClick={() => setShowArchived((v) => !v)}
          >
            {showArchived ? 'Menampilkan Arsip' : 'Tampilkan Arsip'}
          </Button>
        </div>
      </div>

      {/* Goals Hierarchy */}
      {isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-32 w-full rounded-xl" />
          <Skeleton className="h-32 w-full rounded-xl" />
        </div>
      ) : goals.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <Target className="h-10 w-10 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-base font-medium text-ink">Belum ada goal</p>
            <p className="mt-1 max-w-sm text-sm text-ink-secondary">
              Tetapkan tujuan semester, bulanan, atau proyek pribadi untuk menghubungkan rencana dan tugas harian.
            </p>
            <Button onClick={() => openCreateModal()} variant="outline" className="mt-4">
              <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
              Buat Goal Pertama
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          {roots.map((root) => {
            const children = childrenByParent.get(root.id) ?? [];
            return (
              <div key={root.id} className="space-y-2">
                {renderGoalCard(root, false)}
                {children.length > 0 && (
                  <div className="space-y-2 pl-4 sm:pl-8">
                    {children.map((child) => renderGoalCard(child, true))}
                  </div>
                )}
              </div>
            );
          })}
          {orphanChildren.map((child) => renderGoalCard(child, true))}
        </div>
      )}

      {/* Create / Edit Goal Modal */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {editingGoal ? 'Edit Goal' : 'Goal Baru'}
            </DialogTitle>
            <DialogDescription>
              Field bertanda <span className="text-danger">*</span> wajib diisi. Mengosongkan target tanggal akan menampilkan badge pengingat halus.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={(e) => void handleSave(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="goal-title">
                Judul Goal <span className="text-danger">*</span>
              </Label>
              <Input
                id="goal-title"
                value={form.title}
                onChange={(e) => setForm((p) => ({ ...p, title: e.target.value }))}
                placeholder="Mis. Lulus Sidang Skripsi Semester Genap"
                required
              />
            </div>

            {(!editingGoal || editingGoal.child_count === 0) && (
              <div className="space-y-1.5">
                <Label>Parent Goal (opsional — maks. 2 tingkat)</Label>
                <Select
                  value={form.parent_goal_id}
                  onValueChange={(val) => setForm((p) => ({ ...p, parent_goal_id: val }))}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih Parent Goal" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Jadikan Goal Utama (Root)</SelectItem>
                    {rootGoalOptions.map((r) => (
                      <SelectItem key={r.id} value={r.id}>
                        {r.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>
                  Mode Progres <span className="text-danger">*</span>
                </Label>
                <Select
                  value={form.progress_mode}
                  onValueChange={(val: ProgressMode) =>
                    setForm((p) => ({ ...p, progress_mode: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {PROGRESS_MODE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label>Periode</Label>
                <Select
                  value={form.goal_type}
                  onValueChange={(val: GoalType) =>
                    setForm((p) => ({ ...p, goal_type: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {GOAL_TYPE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            {form.progress_mode === 'numeric' && (
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="goal-cur-val">Nilai Saat Ini</Label>
                  <Input
                    id="goal-cur-val"
                    type="number"
                    step="any"
                    value={form.current_value}
                    onChange={(e) => setForm((p) => ({ ...p, current_value: e.target.value }))}
                    className="font-mono tabular-nums"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="goal-tar-val">Target Nilai</Label>
                  <Input
                    id="goal-tar-val"
                    type="number"
                    step="any"
                    min="0.1"
                    value={form.target_value}
                    onChange={(e) => setForm((p) => ({ ...p, target_value: e.target.value }))}
                    className="font-mono tabular-nums"
                  />
                </div>
              </div>
            )}

            {form.progress_mode === 'manual' && (
              <div className="space-y-1.5">
                <Label htmlFor="goal-manual">Progres Manual (0–100%)</Label>
                <Input
                  id="goal-manual"
                  type="number"
                  min={0}
                  max={100}
                  value={form.manual_progress}
                  onChange={(e) => setForm((p) => ({ ...p, manual_progress: e.target.value }))}
                  className="font-mono tabular-nums"
                />
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Status</Label>
                <Select
                  value={form.status}
                  onValueChange={(val: GoalStatus) =>
                    setForm((p) => ({ ...p, status: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {GOAL_STATUS_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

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
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="goal-start">Tanggal Mulai (opsional)</Label>
                <Input
                  id="goal-start"
                  type="date"
                  value={form.start_date}
                  onChange={(e) => setForm((p) => ({ ...p, start_date: e.target.value }))}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="goal-target">Target Tanggal (disarankan)</Label>
                <Input
                  id="goal-target"
                  type="date"
                  value={form.target_date}
                  onChange={(e) => setForm((p) => ({ ...p, target_date: e.target.value }))}
                  className="font-mono tabular-nums"
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="goal-desc">Deskripsi (opsional)</Label>
              <Textarea
                id="goal-desc"
                rows={2}
                value={form.description}
                onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
                placeholder="Kriteria keberhasilan atau catatan penting..."
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createGoal.isPending || updateGoal.isPending}
              >
                {editingGoal ? 'Simpan Perubahan' : 'Buat Goal'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation */}
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Hapus Goal?"
        description={`Goal "${deleteTarget?.title ?? ''}" akan dihapus. Sub-goal dan tugas yang pernah tertaut tidak ikut terhapus.`}
        confirmLabel="Hapus Goal"
        destructive
        loading={deleteGoal.isPending}
        onConfirm={async () => {
          if (!deleteTarget) return;
          try {
            await deleteGoal.mutateAsync(deleteTarget.id);
            toast.success('Goal dihapus');
            setDeleteTarget(null);
          } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus goal');
          }
        }}
      />
    </div>
  );
}
