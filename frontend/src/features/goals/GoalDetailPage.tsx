import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CheckCircle2,
  Circle,
  Flag,
  FolderGit2,
  Plus,
  Save,
  Trash2,
  XCircle,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import {
  GOAL_STATUS_OPTIONS,
  GOAL_TYPE_OPTIONS,
  type GoalStatus,
  type MilestoneStatus,
  PROGRESS_MODE_OPTIONS,
  useArchiveGoal,
  useCreateGoal,
  useCreateMilestone,
  useDeleteGoal,
  useDeleteMilestone,
  useGoalDetail,
  useUpdateGoal,
  useUpdateMilestone,
} from '@/lib/api/goals';
import { cn } from '@/lib/utils';

export function GoalDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: goal, isLoading, isError } = useGoalDetail(id);
  const updateGoal = useUpdateGoal();
  const archiveGoal = useArchiveGoal();
  const deleteGoal = useDeleteGoal();
  const createChildGoal = useCreateGoal();

  const createMilestone = useCreateMilestone();
  const updateMilestone = useUpdateMilestone();
  const deleteMilestone = useDeleteMilestone();

  const [numericVal, setNumericVal] = useState('0');
  const [manualPct, setManualPct] = useState('0');
  const [newMilestoneTitle, setNewMilestoneTitle] = useState('');
  const [newMilestoneDate, setNewMilestoneDate] = useState('');
  const [newChildTitle, setNewChildTitle] = useState('');
  const [deleteOpen, setDeleteOpen] = useState(false);

  useEffect(() => {
    if (!goal) return;
    setNumericVal(String(goal.current_value ?? 0));
    setManualPct(String(goal.manual_progress ?? 0));
  }, [goal]);

  if (isLoading) {
    return (
      <div className="mx-auto max-w-5xl space-y-4 px-4 py-6 sm:px-6">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-36 w-full rounded-xl" />
        <Skeleton className="h-56 w-full rounded-xl" />
      </div>
    );
  }

  if (isError || !goal) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-12 text-center">
        <p className="text-base font-medium text-ink">Goal tidak ditemukan</p>
        <Button asChild variant="outline" className="mt-4">
          <Link to="/goals">Kembali ke Daftar Goal</Link>
        </Button>
      </div>
    );
  }

  const pct = Math.min(100, Math.max(0, Math.round(goal.progress_percent)));
  const modeLabel =
    PROGRESS_MODE_OPTIONS.find((m) => m.value === goal.progress_mode)?.label ?? goal.progress_mode;
  const typeLabel =
    GOAL_TYPE_OPTIONS.find((t) => t.value === goal.goal_type)?.label ?? goal.goal_type;

  const handleStatusChange = async (status: GoalStatus) => {
    try {
      await updateGoal.mutateAsync({ id: goal.id, data: { status } });
      toast.success('Status goal diperbarui');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal memperbarui status');
    }
  };

  const handleSaveNumeric = async (e: React.FormEvent) => {
    e.preventDefault();
    const val = Number(numericVal);
    if (!Number.isFinite(val) || val < 0) {
      toast.error('Nilai progres harus berupa angka >= 0');
      return;
    }
    try {
      await updateGoal.mutateAsync({ id: goal.id, data: { current_value: val } });
      toast.success('Progres numerik diperbarui');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan progres');
    }
  };

  const handleSaveManual = async (e: React.FormEvent) => {
    e.preventDefault();
    const pctNum = Number(manualPct);
    if (!Number.isFinite(pctNum) || pctNum < 0 || pctNum > 100) {
      toast.error('Persentase harus antara 0 hingga 100');
      return;
    }
    try {
      await updateGoal.mutateAsync({ id: goal.id, data: { manual_progress: pctNum } });
      toast.success('Progres manual diperbarui');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan progres');
    }
  };

  const handleAddMilestone = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newMilestoneTitle.trim();
    if (!title) {
      toast.error('Judul milestone wajib diisi');
      return;
    }
    try {
      await createMilestone.mutateAsync({
        goalId: goal.id,
        title,
        target_date: newMilestoneDate || null,
      });
      setNewMilestoneTitle('');
      setNewMilestoneDate('');
      toast.success('Milestone ditambahkan');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menambah milestone');
    }
  };

  const handleCycleMilestoneStatus = async (milestoneId: string, current: MilestoneStatus) => {
    const next: MilestoneStatus = current === 'completed' ? 'pending' : 'completed';
    try {
      await updateMilestone.mutateAsync({
        id: milestoneId,
        goalId: goal.id,
        data: { status: next },
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal memperbarui milestone');
    }
  };

  const handleAddChildGoal = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newChildTitle.trim();
    if (!title) return;
    try {
      await createChildGoal.mutateAsync({
        title,
        parent_goal_id: goal.id,
        progress_mode: 'milestone',
        goal_type: goal.goal_type,
      });
      setNewChildTitle('');
      toast.success('Sub-goal ditambahkan');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menambah sub-goal');
    }
  };

  return (
    <div className="mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6">
      {/* Breadcrumb */}
      <div className="flex flex-wrap items-center gap-2 text-sm text-ink-secondary">
        <Link to="/goals" className="inline-flex items-center gap-1 hover:text-ink">
          <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
          <span>Tujuan</span>
        </Link>
        {goal.parent_goal_id && goal.parent_goal_title && (
          <>
            <span>/</span>
            <Link to={`/goals/${goal.parent_goal_id}`} className="hover:text-ink hover:underline">
              {goal.parent_goal_title}
            </Link>
          </>
        )}
        <span>/</span>
        <span className="truncate font-medium text-ink">{goal.title}</span>
      </div>

      {/* Main Header Card */}
      <Card>
        <CardContent className="space-y-4 p-5 sm:p-6">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
            <div className="space-y-2">
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="secondary">{typeLabel}</Badge>
                <Badge variant="outline">{modeLabel}</Badge>
                {goal.category_name && (
                  <Badge variant="outline" className="gap-1.5">
                    <span
                      className="h-2 w-2 rounded-full"
                      style={{ backgroundColor: goal.category_color_hex ?? '#738C78' }}
                    />
                    {goal.category_name}
                  </Badge>
                )}
                <SoftIncompleteBadge show={!goal.target_date} label="Target tanggal kosong" />
              </div>
              <h1 className="font-display text-3xl text-ink">{goal.title}</h1>
              {goal.description && (
                <p className="max-w-2xl text-sm text-ink-secondary">{goal.description}</p>
              )}
              <div className="flex flex-wrap gap-4 font-mono text-xs tabular-nums text-ink-secondary">
                {goal.start_date && <span>Mulai: {goal.start_date}</span>}
                {goal.target_date && <span>Target: {goal.target_date}</span>}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <Select
                value={goal.status}
                onValueChange={(val: GoalStatus) => void handleStatusChange(val)}
              >
                <SelectTrigger className="w-40">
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

              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() =>
                  void archiveGoal.mutateAsync({
                    id: goal.id,
                    archived: !goal.archived_at,
                  })
                }
              >
                {goal.archived_at ? (
                  <>
                    <ArchiveRestore className="mr-1.5 h-3.5 w-3.5" />
                    Pulihkan
                  </>
                ) : (
                  <>
                    <Archive className="mr-1.5 h-3.5 w-3.5" />
                    Arsipkan
                  </>
                )}
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="text-danger hover:text-danger"
                onClick={() => setDeleteOpen(true)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          {/* Progress Bar */}
          <div className="space-y-2 border-t border-subtle pt-4">
            <div className="flex items-center justify-between text-sm">
              <span className="font-medium text-ink">Progres Keseluruhan</span>
              <span className="font-mono text-base font-semibold tabular-nums text-ink">
                {pct}%
              </span>
            </div>
            <div className="h-2.5 w-full overflow-hidden rounded-full bg-elevated">
              <div
                className={cn(
                  'h-full rounded-full transition-all duration-300',
                  pct >= 100 ? 'bg-sage' : 'bg-burgundy',
                )}
                style={{ width: `${pct}%` }}
              />
            </div>

            {goal.progress_mode === 'numeric' && (
              <form onSubmit={(e) => void handleSaveNumeric(e)} className="flex flex-wrap items-end gap-3 pt-2">
                <div className="space-y-1">
                  <Label htmlFor="detail-numeric" className="text-xs">
                    Nilai Saat Ini (Target:{' '}
                    <span className="font-mono tabular-nums">{goal.target_value ?? 0}</span>)
                  </Label>
                  <Input
                    id="detail-numeric"
                    type="number"
                    step="any"
                    min="0"
                    value={numericVal}
                    onChange={(e) => setNumericVal(e.target.value)}
                    className="w-36 font-mono tabular-nums"
                  />
                </div>
                <Button type="submit" size="sm" disabled={updateGoal.isPending}>
                  <Save className="mr-1.5 h-3.5 w-3.5" />
                  Simpan Nilai
                </Button>
              </form>
            )}

            {goal.progress_mode === 'manual' && (
              <form onSubmit={(e) => void handleSaveManual(e)} className="flex flex-wrap items-end gap-3 pt-2">
                <div className="space-y-1">
                  <Label htmlFor="detail-manual" className="text-xs">
                    Persentase Manual (0–100%)
                  </Label>
                  <div className="flex items-center gap-3">
                    <input
                      type="range"
                      min={0}
                      max={100}
                      value={Number(manualPct) || 0}
                      onChange={(e) => setManualPct(e.target.value)}
                      className="w-44 accent-burgundy"
                    />
                    <Input
                      id="detail-manual"
                      type="number"
                      min={0}
                      max={100}
                      value={manualPct}
                      onChange={(e) => setManualPct(e.target.value)}
                      className="w-20 font-mono tabular-nums"
                    />
                  </div>
                </div>
                <Button type="submit" size="sm" disabled={updateGoal.isPending}>
                  <Save className="mr-1.5 h-3.5 w-3.5" />
                  Simpan Progres
                </Button>
              </form>
            )}
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        {/* Milestones Card */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Flag className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
              <span>Milestone ({goal.milestones.length})</span>
            </CardTitle>
            <CardDescription>
              Tonggak capaian kecil yang dapat dihubungkan langsung ke tugas.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <form onSubmit={(e) => void handleAddMilestone(e)} className="flex flex-col gap-2 sm:flex-row">
              <Input
                value={newMilestoneTitle}
                onChange={(e) => setNewMilestoneTitle(e.target.value)}
                placeholder="Tambah milestone baru..."
                className="flex-1"
              />
              <Input
                type="date"
                value={newMilestoneDate}
                onChange={(e) => setNewMilestoneDate(e.target.value)}
                className="w-full font-mono text-xs tabular-nums sm:w-36"
              />
              <Button type="submit" size="sm" disabled={createMilestone.isPending}>
                <Plus className="h-4 w-4" />
              </Button>
            </form>

            {goal.milestones.length === 0 ? (
              <p className="py-4 text-center text-sm text-ink-secondary">Belum ada milestone.</p>
            ) : (
              <div className="space-y-2">
                {goal.milestones.map((m) => (
                  <div
                    key={m.id}
                    className="flex items-center justify-between gap-2 rounded-lg border border-subtle bg-surface px-3 py-2"
                  >
                    <div className="flex min-w-0 items-center gap-2.5">
                      <button
                        type="button"
                        onClick={() => void handleCycleMilestoneStatus(m.id, m.status)}
                        className="shrink-0 text-ink-secondary hover:text-burgundy"
                        aria-label="Ubah status milestone"
                      >
                        {m.status === 'completed' ? (
                          <CheckCircle2 className="h-4 w-4 text-sage" strokeWidth={2} />
                        ) : m.status === 'cancelled' ? (
                          <XCircle className="h-4 w-4 text-danger" strokeWidth={1.75} />
                        ) : (
                          <Circle className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>
                      <div className="min-w-0">
                        <p
                          className={cn(
                            'truncate text-sm font-medium',
                            m.status === 'completed'
                              ? 'text-ink-secondary line-through'
                              : 'text-ink',
                          )}
                        >
                          {m.title}
                        </p>
                        {m.target_date && (
                          <p className="font-mono text-[11px] tabular-nums text-ink-secondary">
                            Target: {m.target_date}
                          </p>
                        )}
                      </div>
                    </div>
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      className="h-7 px-2 text-danger hover:text-danger"
                      onClick={() =>
                        void deleteMilestone.mutateAsync({ id: m.id, goalId: goal.id })
                      }
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Linked Tasks Card */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base">
              Tugas Tertaut ({goal.linked_tasks.length})
            </CardTitle>
            <CardDescription>
              Tugas yang terhubung ke goal ini atau salah satu milestone-nya.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {goal.linked_tasks.length === 0 ? (
              <p className="py-4 text-center text-sm text-ink-secondary">
                Belum ada tugas yang ditautkan ke goal ini.
              </p>
            ) : (
              goal.linked_tasks.map((task) => (
                <Link
                  key={task.id}
                  to={`/tasks/${task.id}`}
                  className="flex items-center justify-between gap-2 rounded-lg border border-subtle bg-surface px-3 py-2.5 transition-colors hover:bg-elevated/60"
                >
                  <div className="min-w-0">
                    <p
                      className={cn(
                        'truncate text-sm font-medium',
                        task.status === 'completed'
                          ? 'text-ink-secondary line-through'
                          : 'text-ink',
                      )}
                    >
                      {task.title}
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                      {task.milestone_title && (
                        <Badge variant="outline" className="text-[11px]">
                          {task.milestone_title}
                        </Badge>
                      )}
                      {task.due_date && (
                        <span className="font-mono tabular-nums">{task.due_date}</span>
                      )}
                    </div>
                  </div>
                  <Badge variant="secondary" className="shrink-0 capitalize">
                    {task.status.replace('_', ' ')}
                  </Badge>
                </Link>
              ))
            )}
          </CardContent>
        </Card>
      </div>

      {/* Child Goals (Only on root goals — max 2 levels) */}
      {!goal.parent_goal_id && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <FolderGit2 className="h-4 w-4 text-gold" strokeWidth={1.75} />
              <span>Sub-Goal ({goal.child_goals.length})</span>
            </CardTitle>
            <CardDescription>
              Pecah goal utama menjadi sub-goal terfokus (maksimal 2 tingkat).
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <form onSubmit={(e) => void handleAddChildGoal(e)} className="flex gap-2">
              <Input
                value={newChildTitle}
                onChange={(e) => setNewChildTitle(e.target.value)}
                placeholder="Tambah sub-goal cepat..."
              />
              <Button type="submit" size="sm" disabled={createChildGoal.isPending}>
                <Plus className="mr-1 h-4 w-4" />
                Tambah
              </Button>
            </form>

            {goal.child_goals.length > 0 && (
              <div className="grid gap-3 sm:grid-cols-2">
                {goal.child_goals.map((child) => {
                  const childPct = Math.min(100, Math.max(0, Math.round(child.progress_percent)));
                  return (
                    <Link
                      key={child.id}
                      to={`/goals/${child.id}`}
                      className="block rounded-lg border border-subtle bg-surface p-3.5 transition-colors hover:border-burgundy/40"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate font-medium text-ink">{child.title}</span>
                        <span className="font-mono text-xs font-semibold tabular-nums text-ink">
                          {childPct}%
                        </span>
                      </div>
                      <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-elevated">
                        <div
                          className="h-full rounded-full bg-burgundy"
                          style={{ width: `${childPct}%` }}
                        />
                      </div>
                    </Link>
                  );
                })}
              </div>
            )}
          </CardContent>
        </Card>
      )}

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Hapus Goal?"
        description={`Goal "${goal.title}" akan dihapus. Sub-goal dan tugas tertaut tetap aman.`}
        confirmLabel="Hapus Goal"
        destructive
        loading={deleteGoal.isPending}
        onConfirm={async () => {
          try {
            await deleteGoal.mutateAsync(goal.id);
            toast.success('Goal dihapus');
            navigate('/goals');
          } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus goal');
          }
        }}
      />
    </div>
  );
}
