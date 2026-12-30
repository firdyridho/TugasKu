import * as React from 'react';
import { Inbox, ListTodo, Plus } from 'lucide-react';
import { toast } from 'sonner';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { RecurrenceFields } from '@/components/common/RecurrenceFields';
import { useCategories } from '@/lib/api/categories';
import { useGoalDetail, useGoals } from '@/lib/api/goals';
import { useHabits } from '@/lib/api/habits';
import { DEFAULT_RECURRENCE_INPUT, type RecurrenceRuleInput } from '@/lib/api/recurrence';
import { useCreateTask, type TaskPriority } from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';

interface QuickAddDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  defaultMode?: 'inbox' | 'todo';
  defaultDueDate?: string;
}

type DeadlineMode = 'none' | 'date' | 'datetime';

export function QuickAddDialog({
  open,
  onOpenChange,
  defaultMode = 'inbox',
  defaultDueDate = '',
}: QuickAddDialogProps) {
  const { data: categories = [] } = useCategories(false);
  const { data: goals = [] } = useGoals({ includeArchived: false });
  const { data: habits = [] } = useHabits(false);
  const createTask = useCreateTask();

  const [mode, setMode] = React.useState<'inbox' | 'todo'>(defaultMode);
  const [title, setTitle] = React.useState('');
  const [categoryId, setCategoryId] = React.useState<string>('none');
  const [goalId, setGoalId] = React.useState<string>('none');
  const [milestoneId, setMilestoneId] = React.useState<string>('none');
  const [habitId, setHabitId] = React.useState<string>('none');
  const [priority, setPriority] = React.useState<TaskPriority>('medium');
  const [deadlineMode, setDeadlineMode] = React.useState<DeadlineMode>(
    defaultDueDate ? 'date' : 'none',
  );
  const [dueDate, setDueDate] = React.useState(defaultDueDate);
  const [dueDatetime, setDueDatetime] = React.useState('');
  const [startTime, setStartTime] = React.useState('');
  const [endTime, setEndTime] = React.useState('');
  const [submissionLocation, setSubmissionLocation] = React.useState('');
  const [description, setDescription] = React.useState('');
  const [recurrenceEnabled, setRecurrenceEnabled] = React.useState(false);
  const [recurrenceInput, setRecurrenceInput] = React.useState<RecurrenceRuleInput>(DEFAULT_RECURRENCE_INPUT);

  const { data: selectedGoalDetail } = useGoalDetail(
    goalId !== 'none' ? goalId : undefined,
  );
  const availableMilestones = selectedGoalDetail?.milestones ?? [];

  React.useEffect(() => {
    if (open) {
      setMode(defaultMode);
      setTitle('');
      setCategoryId('none');
      setGoalId('none');
      setMilestoneId('none');
      setHabitId('none');
      setPriority('medium');
      setDeadlineMode(defaultDueDate ? 'date' : 'none');
      setDueDate(defaultDueDate);
      setDueDatetime('');
      setStartTime('');
      setEndTime('');
      setSubmissionLocation('');
      setDescription('');
      setRecurrenceEnabled(false);
      setRecurrenceInput(DEFAULT_RECURRENCE_INPUT);
    }
  }, [open, defaultMode, defaultDueDate]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmedTitle = title.trim();
    if (!trimmedTitle) return;

    let parsedDueDate: string | null = null;
    let parsedDueAt: string | null = null;
    if (deadlineMode === 'date' && dueDate) {
      parsedDueDate = dueDate;
    } else if (deadlineMode === 'datetime' && dueDatetime) {
      parsedDueAt = new Date(dueDatetime).toISOString();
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
      await createTask.mutateAsync({
        title: trimmedTitle,
        status: mode,
        category_id: categoryId !== 'none' ? categoryId : null,
        goal_id: goalId !== 'none' ? goalId : null,
        milestone_id: goalId !== 'none' && milestoneId !== 'none' ? milestoneId : null,
        habit_id: mode === 'todo' && habitId !== 'none' ? habitId : null,
        priority,
        due_date: parsedDueDate,
        due_at: parsedDueAt,
        start_time: startTime || null,
        end_time: endTime || null,
        submission_location: submissionLocation.trim() || null,
        description: description.trim() || null,
        recurrence:
          mode === 'todo' && recurrenceEnabled && (parsedDueDate || parsedDueAt)
            ? recurrenceInput
            : null,
      });
      toast.success(
        mode === 'inbox'
          ? 'Tersimpan ke Inbox untuk dirapikan nanti.'
          : 'Tugas baru berhasil ditambahkan.',
      );
      onOpenChange(false);
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal menyimpan tugas.');
      }
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Catat Cepat</DialogTitle>
          <DialogDescription>
            Cukup isi judul untuk langsung menyimpan. Detail lain bersifat opsional dan dapat
            dilengkapi kapan saja.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Capture target toggle */}
          <div className="grid grid-cols-2 gap-2 rounded-lg border border-subtle bg-canvas p-1">
            <button
              type="button"
              onClick={() => setMode('inbox')}
              className={`inline-flex items-center justify-center gap-2 rounded-md px-3 py-2 text-xs font-semibold transition-colors ${
                mode === 'inbox'
                  ? 'bg-burgundy text-[#FFFDF9]'
                  : 'text-ink-secondary hover:text-ink'
              }`}
            >
              <Inbox className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Simpan ke Inbox</span>
            </button>
            <button
              type="button"
              onClick={() => setMode('todo')}
              className={`inline-flex items-center justify-center gap-2 rounded-md px-3 py-2 text-xs font-semibold transition-colors ${
                mode === 'todo'
                  ? 'bg-burgundy text-[#FFFDF9]'
                  : 'text-ink-secondary hover:text-ink'
              }`}
            >
              <ListTodo className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Langsung ke Tasks</span>
            </button>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="quick_task_title">
              Judul Tugas <span className="text-danger">*</span>
            </Label>
            <Input
              id="quick_task_title"
              autoFocus
              placeholder="Contoh: Revisi Bab 2 Makalah Etika TI"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label>Kategori (Opsional)</Label>
              <Select value={categoryId} onValueChange={setCategoryId}>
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
              <Select value={priority} onValueChange={(v: TaskPriority) => setPriority(v)}>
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
          </div>

          <div className="space-y-2">
            <Label>Deadline (Opsional, pilih salah satu)</Label>
            <div className="grid grid-cols-3 gap-2">
              {[
                { id: 'none' as const, label: 'Tanpa' },
                { id: 'date' as const, label: 'Tanggal Saja' },
                { id: 'datetime' as const, label: 'Tanggal & Jam' },
              ].map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => setDeadlineMode(opt.id)}
                  className={`rounded-md border px-2.5 py-1.5 text-xs font-medium transition-colors ${
                    deadlineMode === opt.id
                      ? 'border-burgundy bg-burgundy/10 text-burgundy'
                      : 'border-subtle bg-canvas text-ink-secondary hover:text-ink'
                  }`}
                >
                  {opt.label}
                </button>
              ))}
            </div>

            {deadlineMode === 'date' && (
              <Input
                type="date"
                value={dueDate}
                onChange={(e) => setDueDate(e.target.value)}
              />
            )}

            {deadlineMode === 'datetime' && (
              <Input
                type="datetime-local"
                value={dueDatetime}
                onChange={(e) => setDueDatetime(e.target.value)}
              />
            )}

            <div className="grid gap-3 pt-1 sm:grid-cols-2">
              <div className="space-y-1">
                <Label htmlFor="quick_start_time" className="text-xs text-ink-secondary">
                  Jam Mulai (Opsional)
                </Label>
                <Input
                  id="quick_start_time"
                  type="time"
                  value={startTime}
                  onChange={(e) => setStartTime(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="quick_end_time" className="text-xs text-ink-secondary">
                  Jam Selesai (Opsional)
                </Label>
                <Input
                  id="quick_end_time"
                  type="time"
                  value={endTime}
                  onChange={(e) => setEndTime(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
            </div>
            <p className="text-[11px] text-ink-secondary">
              Punya jam → masuk grid jam Kalender; tanpa jam → masuk baris Seharian.
            </p>
          </div>

          {mode === 'todo' && (
            <>
              <div className="space-y-1.5">
                <Label>Tautkan ke Habit (Opsional)</Label>
                <Select value={habitId} onValueChange={setHabitId}>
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
              </div>
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label>Tautkan Goal (Opsional)</Label>
                  <Select
                    value={goalId}
                    onValueChange={(val) => {
                      setGoalId(val);
                      setMilestoneId('none');
                    }}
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

                {goalId !== 'none' && (
                  <div className="space-y-1.5">
                    <Label>Milestone (Opsional)</Label>
                    <Select value={milestoneId} onValueChange={setMilestoneId}>
                      <SelectTrigger>
                        <SelectValue placeholder="Pilih milestone" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="none">Tanpa Milestone</SelectItem>
                        {availableMilestones.map((m) => (
                          <SelectItem key={m.id} value={m.id}>
                            {m.title}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                )}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="quick_submission">Portal / Lokasi Pengumpulan (Opsional)</Label>
                <Input
                  id="quick_submission"
                  placeholder="https://spada.kampus.ac.id/... atau Ruang Lab"
                  value={submissionLocation}
                  onChange={(e) => setSubmissionLocation(e.target.value)}
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="quick_desc">Instruksi Singkat (Opsional)</Label>
                <Textarea
                  id="quick_desc"
                  rows={2}
                  placeholder="Catatan konteks atau link referensi..."
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                />
              </div>

              <RecurrenceFields
                enabled={recurrenceEnabled}
                onToggle={setRecurrenceEnabled}
                value={recurrenceInput}
                onChange={setRecurrenceInput}
                disabled={deadlineMode === 'none' || (deadlineMode === 'date' ? !dueDate : !dueDatetime)}
                disabledHint="Pilih tanggal atau waktu deadline di atas untuk mengaktifkan pengulangan."
              />
            </>
          )}

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <Button type="submit" disabled={!title.trim() || createTask.isPending}>
              <Plus className="h-4 w-4" strokeWidth={1.75} />
              <span>
                {createTask.isPending
                  ? 'Menyimpan...'
                  : mode === 'inbox'
                    ? 'Simpan ke Inbox'
                    : 'Simpan Tugas'}
              </span>
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
