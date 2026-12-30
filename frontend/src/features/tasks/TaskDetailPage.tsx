import * as React from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  AlertTriangle,
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CalendarClock,
  Check,
  CheckCircle2,
  Circle,
  Clock3,
  Copy,
  ExternalLink,
  Link2,
  Plus,
  Save,
  Target,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { EntityReminderCard } from '@/components/common/EntityReminderCard';
import { RecurrenceFields } from '@/components/common/RecurrenceFields';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { TaskAttachmentsPanel } from '@/features/tasks/TaskAttachmentsPanel';
import {
  extractValidHttpUrl,
  getDeadlineUrgency,
  getNextQuickCycleStatus,
  getStatusLabel,
  isSoftIncompleteTask,
  toDatetimeLocalValue,
} from '@/features/tasks/taskUtils';
import { useCategories } from '@/lib/api/categories';
import { useGoalDetail, useGoals } from '@/lib/api/goals';
import { useHabits } from '@/lib/api/habits';
import {
  DEFAULT_RECURRENCE_INPUT,
  formatRecurrenceSummary,
  type RecurrenceRuleInput,
} from '@/lib/api/recurrence';
import {
  useArchiveTask,
  useCompleteTask,
  useConvertTaskToGoal,
  useCreateChecklistItem,
  useCreateWorkSession,
  useDeleteChecklistItem,
  useDeleteTask,
  useDeleteWorkSession,
  useReopenTask,
  useTaskDetail,
  useUpdateChecklistItem,
  useUpdateTask,
  useUpdateWorkSession,
  type OverlapWarningDTO,
  type TaskPriority,
} from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';
import { cn } from '@/lib/utils';

type DeadlineMode = 'none' | 'date' | 'datetime';

export function TaskDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: task, isLoading, isError } = useTaskDetail(id);
  const { data: categories = [] } = useCategories(false);
  const { data: goals = [] } = useGoals({ includeArchived: false });
  const { data: habits = [] } = useHabits(false);
  const { data: linkedGoalDetail } = useGoalDetail(task?.goal_id ?? undefined);
  const goalMilestones = linkedGoalDetail?.milestones ?? [];

  const updateTask = useUpdateTask();
  const archiveTask = useArchiveTask();
  const deleteTask = useDeleteTask();
  const completeTask = useCompleteTask();
  const reopenTask = useReopenTask();
  const convertToGoal = useConvertTaskToGoal();

  const createChecklist = useCreateChecklistItem();
  const updateChecklist = useUpdateChecklistItem();
  const deleteChecklist = useDeleteChecklistItem();

  const createSession = useCreateWorkSession();
  const updateSession = useUpdateWorkSession();
  const deleteSession = useDeleteWorkSession();

  // Form states synchronized from loaded task
  const [title, setTitle] = React.useState('');
  const [description, setDescription] = React.useState('');
  const [notes, setNotes] = React.useState('');
  const [submissionLocation, setSubmissionLocation] = React.useState('');
  const [deadlineMode, setDeadlineMode] = React.useState<DeadlineMode>('none');
  const [dueDate, setDueDate] = React.useState('');
  const [dueDatetime, setDueDatetime] = React.useState('');
  const [startTime, setStartTime] = React.useState('');
  const [endTime, setEndTime] = React.useState('');

  const [newSubtask, setNewSubtask] = React.useState('');
  const [sessionStart, setSessionStart] = React.useState('');
  const [sessionEnd, setSessionEnd] = React.useState('');
  const [sessionNotes, setSessionNotes] = React.useState('');
  const [overlapWarnings, setOverlapWarnings] = React.useState<OverlapWarningDTO[]>([]);
  const [recurrenceEnabled, setRecurrenceEnabled] = React.useState(false);
  const [recurrenceInput, setRecurrenceInput] = React.useState<RecurrenceRuleInput>(DEFAULT_RECURRENCE_INPUT);
  const [deleteOpen, setDeleteOpen] = React.useState(false);

  React.useEffect(() => {
    if (!task) return;
    setTitle(task.title);
    setDescription(task.description ?? '');
    setNotes(task.notes ?? '');
    setSubmissionLocation(task.submission_location ?? '');

    if (task.due_at) {
      setDeadlineMode('datetime');
      setDueDatetime(toDatetimeLocalValue(task.due_at));
      setDueDate('');
    } else if (task.due_date) {
      setDeadlineMode('date');
      setDueDate(task.due_date);
      setDueDatetime('');
    } else {
      setDeadlineMode('none');
      setDueDate('');
      setDueDatetime('');
    }
    setStartTime(task.start_time ?? '');
    setEndTime(task.end_time ?? '');

    if (task.recurrence_rule) {
      setRecurrenceEnabled(true);
      setRecurrenceInput({
        frequency: task.recurrence_rule.frequency,
        interval_count: task.recurrence_rule.interval_count,
        weekdays: task.recurrence_rule.weekdays,
        day_of_month: task.recurrence_rule.day_of_month ?? null,
        end_type: task.recurrence_rule.end_type,
        until_date: task.recurrence_rule.until_date ?? null,
        max_occurrences: task.recurrence_rule.max_occurrences ?? null,
      });
    } else {
      setRecurrenceEnabled(false);
      setRecurrenceInput(DEFAULT_RECURRENCE_INPUT);
    }
  }, [task]);

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-32 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (isError || !task) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Tugas tidak ditemukan</CardTitle>
          <CardDescription>
            Tugas mungkin sudah dihapus atau Anda tidak memiliki akses ke item ini.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Button asChild variant="outline">
            <Link to="/tasks">
              <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
              <span>Kembali ke Daftar Tugas</span>
            </Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  const urgency = getDeadlineUrgency(task.due_date, task.due_at, task.status);
  const portalUrl = extractValidHttpUrl(submissionLocation);
  const isCompleted = task.status === 'completed';

  const handleQuickCycle = async () => {
    const next = getNextQuickCycleStatus(task.status);
    try {
      if (next === 'completed') {
        const res = await completeTask.mutateAsync(task.id);
        if (res.cancelled_future_sessions > 0) {
          toast.success(
            `Tugas selesai. ${res.cancelled_future_sessions} sesi kerja mendatang otomatis dibatalkan.`,
          );
        } else {
          toast.success('Tugas selesai.');
        }
      } else if (task.status === 'completed') {
        await reopenTask.mutateAsync({ id: task.id, status: next });
        toast.success(`Tugas dibuka kembali (${getStatusLabel(next)}).`);
      } else {
        await updateTask.mutateAsync({ id: task.id, data: { status: next } });
        toast.success(`Status diubah menjadi ${getStatusLabel(next)}.`);
      }
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal memperbarui status.');
    }
  };

  const handleSaveCoreInfo = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) {
      toast.error('Judul tugas wajib diisi.');
      return;
    }
    try {
      await updateTask.mutateAsync({
        id: task.id,
        data: {
          title: title.trim(),
          description: description.trim() || null,
        },
      });
      toast.success('Judul dan deskripsi diperbarui.');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal menyimpan perubahan.');
    }
  };

  const handleSaveNotes = async () => {
    try {
      await updateTask.mutateAsync({
        id: task.id,
        data: { notes: notes.trim() || null },
      });
      toast.success('Catatan pribadi tersimpan.');
    } catch {
      toast.error('Gagal menyimpan catatan pribadi.');
    }
  };

  const handleSavePortal = async () => {
    try {
      await updateTask.mutateAsync({
        id: task.id,
        data: { submission_location: submissionLocation.trim() || null },
      });
      toast.success('Lokasi / portal pengumpulan disimpan.');
    } catch {
      toast.error('Gagal menyimpan portal pengumpulan.');
    }
  };

  const handleSaveDeadline = async () => {
    let payloadDate: string | null = null;
    let payloadAt: string | null = null;

    if (deadlineMode === 'date') {
      if (!dueDate) {
        toast.error('Pilih tanggal deadline terlebih dahulu.');
        return;
      }
      payloadDate = dueDate;
    } else if (deadlineMode === 'datetime') {
      if (!dueDatetime) {
        toast.error('Pilih tanggal dan jam deadline terlebih dahulu.');
        return;
      }
      payloadAt = new Date(dueDatetime).toISOString();
    }

    if ((startTime && !endTime) || (!startTime && endTime)) {
      toast.error('Isi jam mulai dan jam selesai secara berpasangan.');
      return;
    }
    if (startTime && endTime && endTime <= startTime) {
      toast.error('Jam selesai harus lebih akhir dari jam mulai.');
      return;
    }

    try {
      await updateTask.mutateAsync({
        id: task.id,
        data: {
          due_date: payloadDate,
          due_at: payloadAt,
          start_time: startTime || null,
          end_time: endTime || null,
          recurrence:
            recurrenceEnabled && (payloadDate || payloadAt) ? recurrenceInput : null,
        },
      });
      toast.success('Deadline & jam kalender diperbarui.');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal memperbarui deadline.');
    }
  };

  const handleAddChecklist = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = newSubtask.trim();
    if (!trimmed) return;
    try {
      await createChecklist.mutateAsync({ taskId: task.id, title: trimmed });
      setNewSubtask('');
      toast.success('Subtask ditambahkan.');
    } catch {
      toast.error('Gagal menambah subtask.');
    }
  };

  const handleAddWorkSession = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!sessionStart || !sessionEnd) {
      toast.error('Waktu mulai dan selesai wajib diisi.');
      return;
    }
    const startISO = new Date(sessionStart).toISOString();
    const endISO = new Date(sessionEnd).toISOString();
    if (new Date(endISO) <= new Date(startISO)) {
      toast.error('Waktu selesai harus setelah waktu mulai.');
      return;
    }

    try {
      const res = await createSession.mutateAsync({
        taskId: task.id,
        start_at: startISO,
        end_at: endISO,
        status: 'planned',
        notes: sessionNotes.trim() || null,
      });
      setOverlapWarnings(res.warnings ?? []);
      setSessionStart('');
      setSessionEnd('');
      setSessionNotes('');
      if (res.warnings?.length > 0) {
        toast.warning('Sesi kerja dijadwalkan dengan peringatan tumpang tindih.');
      } else {
        toast.success('Sesi kerja dijadwalkan.');
      }
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message);
      else toast.error('Gagal menjadwalkan sesi kerja.');
    }
  };

  const handleCopyPortal = async () => {
    const val = submissionLocation.trim();
    if (!val) return;
    try {
      await navigator.clipboard.writeText(portalUrl ?? val);
      toast.success('Tautan / lokasi pengumpulan disalin.');
    } catch {
      toast.error('Gagal menyalin ke clipboard.');
    }
  };

  const handleArchiveToggle = async () => {
    const willArchive = !task.archived_at;
    try {
      await archiveTask.mutateAsync({ id: task.id, archived: willArchive });
      toast.success(willArchive ? 'Tugas diarsipkan.' : 'Tugas dipulihkan.');
    } catch {
      toast.error('Gagal mengubah status arsip.');
    }
  };

  const handleDeleteTask = async () => {
    try {
      await deleteTask.mutateAsync(task.id);
      toast.success('Tugas dihapus.');
      navigate('/tasks', { replace: true });
    } catch {
      toast.error('Gagal menghapus tugas.');
    }
  };

  return (
    <div className="space-y-6">
      {/* Breadcrumb */}
      <nav aria-label="Breadcrumb" className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
        <Link to="/tasks" className="inline-flex items-center gap-1 hover:text-ink">
          <ArrowLeft className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>Ruang Tugas</span>
        </Link>
        <span>/</span>
        {task.category_name && (
          <>
            <span className="inline-flex items-center gap-1.5 text-ink">
              <span
                className="h-2 w-2 rounded-full"
                style={{ backgroundColor: task.category_color_hex ?? '#A9824C' }}
              />
              {task.category_name}
            </span>
            <span>/</span>
          </>
        )}
        <span className="truncate font-medium text-ink">{task.title}</span>
      </nav>

      {/* Top Action Header */}
      <div className="flex flex-col justify-between gap-4 border-b border-subtle pb-5 sm:flex-row sm:items-start">
        <div className="space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={isCompleted ? 'success' : task.status === 'in_progress' ? 'gold' : 'secondary'}>
              {getStatusLabel(task.status)}
            </Badge>
            {task.archived_at && <Badge variant="outline">Diarsipkan</Badge>}
            <SoftIncompleteBadge show={isSoftIncompleteTask(task)} />
          </div>
          <h1 className="font-display text-3xl leading-tight text-ink md:text-4xl">
            {task.title}
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" onClick={() => void handleQuickCycle()}>
            {isCompleted ? (
              <CheckCircle2 className="h-4 w-4" strokeWidth={1.75} />
            ) : task.status === 'in_progress' ? (
              <Clock3 className="h-4 w-4" strokeWidth={1.75} />
            ) : (
              <Circle className="h-4 w-4" strokeWidth={1.75} />
            )}
            <span>
              {isCompleted
                ? 'Buka Kembali (Todo)'
                : task.status === 'in_progress'
                  ? 'Tandai Selesai'
                  : 'Mulai Kerjakan'}
            </span>
          </Button>
          <Button type="button" variant="outline" onClick={() => void handleArchiveToggle()}>
            {task.archived_at ? (
              <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
            ) : (
              <Archive className="h-4 w-4" strokeWidth={1.75} />
            )}
            <span>{task.archived_at ? 'Pulihkan' : 'Arsipkan'}</span>
          </Button>
          <Button
            type="button"
            variant="ghost"
            className="text-danger hover:bg-danger/10 hover:text-danger"
            onClick={() => setDeleteOpen(true)}
          >
            <Trash2 className="h-4 w-4" strokeWidth={1.75} />
            <span>Hapus</span>
          </Button>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-12">
        {/* Left Main Column */}
        <div className="space-y-6 lg:col-span-8">
          {/* Edit Title & Instructions */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Instruksi & Detail Tugas</CardTitle>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSaveCoreInfo} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="detail_title">Judul Tugas</Label>
                  <Input
                    id="detail_title"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="detail_desc">Deskripsi / Instruksi</Label>
                  <Textarea
                    id="detail_desc"
                    rows={3}
                    placeholder="Ketik instruksi tugas atau ketentuan pengerjaan..."
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                  />
                </div>
                <div className="flex justify-end">
                  <Button type="submit" size="sm" disabled={updateTask.isPending}>
                    <Save className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>Simpan Info</span>
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>

          {/* Personal Notes */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Catatan Pribadi Pengerjaan</CardTitle>
              <CardDescription>
                Simpan progres sementara, poin penting dosen, atau tautan riset Anda sendiri.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Textarea
                rows={4}
                placeholder="Catatan bebas Anda..."
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
              />
              <div className="flex justify-end">
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={updateTask.isPending}
                  onClick={() => void handleSaveNotes()}
                >
                  <Save className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Simpan Catatan</span>
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* Subtask Checklist */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0">
              <div>
                <CardTitle className="text-base">Checklist Subtask</CardTitle>
                <CardDescription>
                  Pecah tugas besar menjadi langkah kecil. Menyelesaikan semua subtask tidak
                  otomatis menyelesaikan tugas induk.
                </CardDescription>
              </div>
              <span className="font-mono text-xs tabular-nums text-ink-secondary">
                {task.checklist_completed}/{task.checklist_total}
              </span>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleAddChecklist} className="flex gap-2">
                <Input
                  placeholder="Tambah langkah baru..."
                  value={newSubtask}
                  onChange={(e) => setNewSubtask(e.target.value)}
                />
                <Button type="submit" size="sm" disabled={!newSubtask.trim() || createChecklist.isPending}>
                  <Plus className="h-4 w-4" strokeWidth={1.75} />
                  <span>Tambah</span>
                </Button>
              </form>

              {task.checklist_items.length === 0 ? (
                <p className="text-xs text-ink-secondary">Belum ada subtask.</p>
              ) : (
                <div className="space-y-2">
                  {task.checklist_items.map((item) => (
                    <div
                      key={item.id}
                      className="flex items-center justify-between gap-3 rounded-md border border-subtle bg-canvas px-3 py-2"
                    >
                      <button
                        type="button"
                        onClick={() =>
                          void updateChecklist.mutateAsync({
                            itemId: item.id,
                            taskId: task.id,
                            data: { is_completed: !item.is_completed },
                          })
                        }
                        className="flex min-w-0 flex-1 items-center gap-3 text-left"
                      >
                        <span
                          className={cn(
                            'flex h-4 w-4 shrink-0 items-center justify-center rounded border',
                            item.is_completed
                              ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                              : 'border-subtle bg-surface',
                          )}
                        >
                          {item.is_completed && <Check className="h-3 w-3" strokeWidth={2.5} />}
                        </span>
                        <span
                          className={cn(
                            'truncate text-sm',
                            item.is_completed ? 'text-ink-secondary line-through' : 'text-ink',
                          )}
                        >
                          {item.title}
                        </span>
                      </button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-ink-secondary hover:text-danger"
                        aria-label="Hapus subtask"
                        onClick={() =>
                          void deleteChecklist.mutateAsync({ itemId: item.id, taskId: task.id })
                        }
                      >
                        <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          {/* Work Sessions Scheduler */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <CalendarClock className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <span>Jadwal Sesi Kerja (Work Sessions)</span>
              </CardTitle>
              <CardDescription>
                Alokasikan blok waktu nyata untuk mencicil tugas ini. Sesi masa depan bertipe
                planned akan otomatis dibatalkan saat tugas ditandai selesai.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {overlapWarnings.length > 0 && (
                <div className="space-y-1.5 rounded-lg border border-warning/40 bg-warning/10 p-3 text-xs text-ink">
                  <div className="flex items-center gap-2 font-semibold text-warning">
                    <AlertTriangle className="h-4 w-4 shrink-0" strokeWidth={1.75} />
                    <span>Peringatan Tumpang Tindih Jadwal (Tetap Tersimpan)</span>
                  </div>
                  {overlapWarnings.map((w) => (
                    <p key={w.session_id} className="text-ink-secondary">
                      {w.message}
                    </p>
                  ))}
                </div>
              )}

              <form onSubmit={handleAddWorkSession} className="space-y-3 rounded-lg border border-subtle bg-canvas p-4">
                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor="ws_start">Mulai</Label>
                    <Input
                      id="ws_start"
                      type="datetime-local"
                      value={sessionStart}
                      onChange={(e) => setSessionStart(e.target.value)}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="ws_end">Selesai</Label>
                    <Input
                      id="ws_end"
                      type="datetime-local"
                      value={sessionEnd}
                      onChange={(e) => setSessionEnd(e.target.value)}
                    />
                  </div>
                </div>
                <div className="flex flex-col gap-2 sm:flex-row">
                  <Input
                    placeholder="Fokus sesi ini (opsional, misal: Kerjakan Bab 1)"
                    value={sessionNotes}
                    onChange={(e) => setSessionNotes(e.target.value)}
                  />
                  <Button type="submit" size="sm" disabled={createSession.isPending} className="shrink-0">
                    <Plus className="h-4 w-4" strokeWidth={1.75} />
                    <span>Jadwalkan Sesi</span>
                  </Button>
                </div>
              </form>

              {task.work_sessions.length === 0 ? (
                <p className="text-xs text-ink-secondary">Belum ada sesi kerja terjadwal.</p>
              ) : (
                <div className="space-y-2">
                  {task.work_sessions.map((ws) => {
                    const startFormatted = new Intl.DateTimeFormat('id-ID', {
                      day: 'numeric',
                      month: 'short',
                      hour: '2-digit',
                      minute: '2-digit',
                      hour12: false,
                    }).format(new Date(ws.start_at));
                    const endFormatted = new Intl.DateTimeFormat('id-ID', {
                      hour: '2-digit',
                      minute: '2-digit',
                      hour12: false,
                    }).format(new Date(ws.end_at));

                    return (
                      <div
                        key={ws.id}
                        className="flex flex-col justify-between gap-2 rounded-md border border-subtle bg-canvas px-3.5 py-2.5 sm:flex-row sm:items-center"
                      >
                        <div className="space-y-0.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-mono text-xs font-medium tabular-nums text-ink">
                              {startFormatted} – {endFormatted}
                            </span>
                            <Badge
                              variant={
                                ws.status === 'completed'
                                  ? 'success'
                                  : ws.status === 'cancelled'
                                    ? 'outline'
                                    : 'gold'
                              }
                            >
                              {ws.status === 'planned'
                                ? 'Terjadwal'
                                : ws.status === 'completed'
                                  ? 'Selesai'
                                  : 'Dibatalkan'}
                            </Badge>
                          </div>
                          {ws.notes && <p className="text-xs text-ink-secondary">{ws.notes}</p>}
                        </div>

                        <div className="flex items-center gap-1">
                          {ws.status === 'planned' && (
                            <Button
                              type="button"
                              size="sm"
                              variant="outline"
                              className="h-7 px-2 text-xs"
                              onClick={() =>
                                void updateSession.mutateAsync({
                                  sessionId: ws.id,
                                  taskId: task.id,
                                  data: { status: 'completed' },
                                })
                              }
                            >
                              Selesai
                            </Button>
                          )}
                          <Button
                            type="button"
                            size="icon"
                            variant="ghost"
                            className="h-7 w-7 text-ink-secondary hover:text-danger"
                            aria-label="Hapus sesi kerja"
                            onClick={() =>
                              void deleteSession.mutateAsync({ sessionId: ws.id, taskId: task.id })
                            }
                          >
                            <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                          </Button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </CardContent>
          </Card>

          {/* Bank Soal & Berkas Tertaut (Sprint 3) */}
          <TaskAttachmentsPanel task={task} />
        </div>

        {/* Right Metadata Column */}
        <div className="space-y-6 lg:col-span-4">
          {/* Deadline & Urgency Card */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between gap-2">
                <CardTitle className="text-base">Deadline & Urgensi</CardTitle>
                {urgency && (
                  <Badge variant={urgency.tone} className="font-mono tabular-nums">
                    {urgency.label}
                  </Badge>
                )}
              </div>
              <CardDescription>
                Pilih batas tanggal saja atau tanggal beserta jam spesifik (saling eksklusif).
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="grid grid-cols-3 gap-1.5">
                {[
                  { id: 'none' as const, label: 'Kosong' },
                  { id: 'date' as const, label: 'Tanggal' },
                  { id: 'datetime' as const, label: 'Tgl + Jam' },
                ].map((opt) => (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => setDeadlineMode(opt.id)}
                    className={cn(
                      'rounded-md border px-2 py-1.5 text-xs font-medium transition-colors',
                      deadlineMode === opt.id
                        ? 'border-burgundy bg-burgundy/10 text-burgundy'
                        : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                    )}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>

              {deadlineMode === 'date' && (
                <Input type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
              )}
              {deadlineMode === 'datetime' && (
                <Input
                  type="datetime-local"
                  value={dueDatetime}
                  onChange={(e) => setDueDatetime(e.target.value)}
                />
              )}

              <div className="grid grid-cols-2 gap-2 pt-1">
                <div className="space-y-1">
                  <Label htmlFor="detail-start-time" className="text-xs text-ink-secondary">
                    Jam Mulai
                  </Label>
                  <Input
                    id="detail-start-time"
                    type="time"
                    value={startTime}
                    onChange={(e) => setStartTime(e.target.value)}
                    className="font-mono text-xs tabular-nums"
                  />
                </div>
                <div className="space-y-1">
                  <Label htmlFor="detail-end-time" className="text-xs text-ink-secondary">
                    Jam Selesai
                  </Label>
                  <Input
                    id="detail-end-time"
                    type="time"
                    value={endTime}
                    onChange={(e) => setEndTime(e.target.value)}
                    className="font-mono text-xs tabular-nums"
                  />
                </div>
              </div>
              <p className="text-[11px] text-ink-secondary">
                Punya jam → tampil di grid jam Kalender Mingguan; kosong → masuk baris Seharian.
              </p>

              <RecurrenceFields
                enabled={recurrenceEnabled}
                onToggle={setRecurrenceEnabled}
                value={recurrenceInput}
                onChange={setRecurrenceInput}
                disabled={deadlineMode === 'none' || (deadlineMode === 'date' ? !dueDate : !dueDatetime)}
                disabledHint="Atur tanggal/waktu deadline di atas agar pengulangan dapat disimpan."
              />

              {task.recurrence_rule && (
                <p className="font-mono text-[11px] tabular-nums text-burgundy">
                  Aktif: {formatRecurrenceSummary(task.recurrence_rule)}
                </p>
              )}

              <Button
                type="button"
                size="sm"
                className="w-full"
                disabled={updateTask.isPending}
                onClick={() => void handleSaveDeadline()}
              >
                <Save className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Simpan Deadline &amp; Pengulangan</span>
              </Button>
            </CardContent>
          </Card>

          {/* Portal Pengumpulan Card */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Link2 className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <span>Portal Pengumpulan</span>
              </CardTitle>
              <CardDescription>
                Simpan tautan LMS (SPADA, Google Classroom, GitHub) atau lokasi pengumpulan fisik.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Input
                placeholder="https://spada.kampus.ac.id/... atau R.Lab"
                value={submissionLocation}
                onChange={(e) => setSubmissionLocation(e.target.value)}
              />
              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={updateTask.isPending}
                  onClick={() => void handleSavePortal()}
                >
                  <Save className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Simpan</span>
                </Button>
                {submissionLocation.trim() && (
                  <Button type="button" size="sm" variant="outline" onClick={() => void handleCopyPortal()}>
                    <Copy className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>Salin</span>
                  </Button>
                )}
                {portalUrl && (
                  <Button asChild size="sm">
                    <a href={portalUrl} target="_blank" rel="noopener noreferrer">
                      <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                      <span>Buka Tautan</span>
                    </a>
                  </Button>
                )}
              </div>
            </CardContent>
          </Card>

          {/* Goal & Milestone Card */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center justify-between text-base">
                <span className="flex items-center gap-2">
                  <Target className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                  <span>Goal &amp; Milestone</span>
                </span>
                {task.goal_id && (
                  <Link
                    to={`/goals/${task.goal_id}`}
                    className="text-xs font-medium text-burgundy hover:underline"
                  >
                    Buka Goal
                  </Link>
                )}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-1.5">
                <Label>Goal Tertaut (Maks. 1)</Label>
                <Select
                  value={task.goal_id ?? 'none'}
                  onValueChange={(val) =>
                    void updateTask
                      .mutateAsync({
                        id: task.id,
                        data: {
                          goal_id: val === 'none' ? null : val,
                          milestone_id: null,
                        },
                      })
                      .then(() => toast.success('Tautan goal diperbarui'))
                      .catch((err) =>
                        toast.error(err instanceof ApiError ? err.message : 'Gagal menautkan goal'),
                      )
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih goal" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Goal</SelectItem>
                    {goals.map((g) => (
                      <SelectItem key={g.id} value={g.id}>
                        {g.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              {task.goal_id && (
                <div className="space-y-1.5">
                  <Label>Milestone (Opsional)</Label>
                  <Select
                    value={task.milestone_id ?? 'none'}
                    onValueChange={(val) =>
                      void updateTask
                        .mutateAsync({
                          id: task.id,
                          data: {
                            goal_id: task.goal_id,
                            milestone_id: val === 'none' ? null : val,
                          },
                        })
                        .then(() => toast.success('Tautan milestone diperbarui'))
                        .catch((err) =>
                          toast.error(
                            err instanceof ApiError ? err.message : 'Gagal menautkan milestone',
                          ),
                        )
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Pilih milestone" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="none">Tanpa Milestone</SelectItem>
                      {goalMilestones.map((m) => (
                        <SelectItem key={m.id} value={m.id}>
                          {m.title}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}

              {!task.goal_id && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="w-full"
                  disabled={convertToGoal.isPending}
                  onClick={() =>
                    void convertToGoal
                      .mutateAsync({ taskId: task.id })
                      .then((res) => {
                        toast.success('Tugas dikonversi menjadi Goal baru');
                        navigate(`/goals/${res.goal_id}`);
                      })
                      .catch((err) =>
                        toast.error(
                          err instanceof ApiError ? err.message : 'Gagal mengonversi ke Goal',
                        ),
                      )
                  }
                >
                  <Target className="mr-1.5 h-3.5 w-3.5" strokeWidth={1.75} />
                  Konversi ke Goal
                </Button>
              )}
            </CardContent>
          </Card>

          {/* Category & Priority Card */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Kategori & Prioritas</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-1.5">
                <Label>Kategori</Label>
                <Select
                  value={task.category_id ?? 'none'}
                  onValueChange={(val) =>
                    void updateTask.mutateAsync({
                      id: task.id,
                      data: { category_id: val === 'none' ? null : val },
                    })
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih kategori" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Kategori</SelectItem>
                    {categories.map((cat) => (
                      <SelectItem key={cat.id} value={cat.id}>
                        <span className="inline-flex items-center gap-2">
                          <span
                            className="inline-block h-2.5 w-2.5 rounded-full"
                            style={{ backgroundColor: cat.color_hex }}
                          />
                          <span>{cat.name}</span>
                        </span>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label>Prioritas</Label>
                <Select
                  value={task.priority}
                  onValueChange={(val: TaskPriority) =>
                    void updateTask.mutateAsync({
                      id: task.id,
                      data: { priority: val },
                    })
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="high">Tinggi</SelectItem>
                    <SelectItem value="medium">Sedang</SelectItem>
                    <SelectItem value="low">Rendah</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5 border-t border-subtle pt-3">
                <Label>Tautkan ke Habit (Opsional)</Label>
                <Select
                  value={task.habit_id ?? 'none'}
                  onValueChange={(val) =>
                    void updateTask
                      .mutateAsync({
                        id: task.id,
                        data: { habit_id: val === 'none' ? null : val },
                      })
                      .then(() => toast.success('Tautan kebiasaan diperbarui'))
                      .catch((err) =>
                        toast.error(err instanceof ApiError ? err.message : 'Gagal menautkan kebiasaan'),
                      )
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih kebiasaan" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Habit Tertaut</SelectItem>
                    {habits.map((h) => (
                      <SelectItem key={h.id} value={h.id}>
                        {h.title}
                        {h.start_time && h.end_time ? ` (${h.start_time}–${h.end_time})` : ''}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <p className="text-[11px] text-ink-secondary">
                  Status Belum, Sedang, dan Selesai akan ikut tersinkron dengan kebiasaan terpilih.
                </p>
              </div>
            </CardContent>
          </Card>

          <EntityReminderCard
            sourceType="task"
            sourceId={task.id}
            targetLabel="tugas ini"
            hasAnchorTime={Boolean(task.due_at || task.due_date)}
          />
        </div>
      </div>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Hapus Tugas"
        description={`Apakah Anda yakin ingin menghapus "${task.title}" secara permanen dari daftar aktif?`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteTask.isPending}
        onConfirm={handleDeleteTask}
      />
    </div>
  );
}
