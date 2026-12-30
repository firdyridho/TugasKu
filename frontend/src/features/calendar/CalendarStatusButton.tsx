import type * as React from 'react';
import { CheckCircle2, Circle, Clock3 } from 'lucide-react';
import { toast } from 'sonner';
import type { CalendarItemDTO } from '@/lib/api/calendar';
import { ApiError } from '@/lib/api/client';
import { type HabitDailyStatus, useSetHabitDailyStatus } from '@/lib/api/habits';
import { useOccurrenceAction } from '@/lib/api/recurrence';
import { useCompleteTask, useReopenTask, useUpdateTask } from '@/lib/api/tasks';
import { cn } from '@/lib/utils';

interface CalendarStatusButtonProps {
  item: CalendarItemDTO;
  compact?: boolean;
}

const STATUS_LABELS: Record<string, string> = {
  pending: 'Belum',
  todo: 'Belum',
  inbox: 'Belum',
  in_progress: 'Sedang',
  completed: 'Selesai',
  rest_day: 'Rest Day',
  skip_day: 'Skip Day',
};

function getNextStatus(current: string): 'pending' | 'in_progress' | 'completed' {
  if (current === 'in_progress') return 'completed';
  if (current === 'completed') return 'pending';
  return 'in_progress';
}

export function CalendarStatusButton({ item, compact = false }: CalendarStatusButtonProps) {
  const setHabitStatus = useSetHabitDailyStatus();
  const completeTask = useCompleteTask();
  const reopenTask = useReopenTask();
  const updateTask = useUpdateTask();
  const recurrenceAction = useOccurrenceAction();

  const isHabit = item.activity_type === 'habit_occurrence';
  const isTaskDeadline = item.source_type === 'task' && item.activity_type === 'deadline_marker';

  if (!isHabit && !isTaskDeadline) {
    return null;
  }

  const isLockedException = item.status === 'rest_day' || item.status === 'skip_day';
  const isCompleted = item.status === 'completed';
  const isInProgress = item.status === 'in_progress';
  const pendingMutation =
    setHabitStatus.isPending ||
    completeTask.isPending ||
    reopenTask.isPending ||
    updateTask.isPending ||
    recurrenceAction.isPending;

  const handleCycle = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();

    if (pendingMutation) return;
    if (isLockedException) {
      toast.info('Hari ini ditandai sebagai Rest/Skip Day pada pelacak kebiasaan.');
      return;
    }

    const next = getNextStatus(item.status);
    const label = STATUS_LABELS[next] ?? 'Selesai';

    try {
      if (isHabit) {
        await setHabitStatus.mutateAsync({
          habitId: item.source_id,
          date: item.date,
          status: next as HabitDailyStatus,
        });
        toast.success(`"${item.title}" ditandai ${label}.`);
        return;
      }

      const taskStatus = next === 'pending' ? 'todo' : next;
      if (item.is_recurring && item.recurrence_rule_id && item.occurrence_date) {
        await recurrenceAction.mutateAsync({
          ruleId: item.recurrence_rule_id,
          date: item.occurrence_date,
          payload: {
            scope: 'this_only',
            action: taskStatus === 'completed' ? 'complete' : 'modify',
            override: { status: taskStatus },
          },
        });
        toast.success(`"${item.title}" ditandai ${label}.`);
        return;
      }

      if (taskStatus === 'completed') {
        await completeTask.mutateAsync(item.source_id);
      } else if (item.status === 'completed') {
        await reopenTask.mutateAsync({ id: item.source_id, status: taskStatus });
      } else {
        await updateTask.mutateAsync({ id: item.source_id, data: { status: taskStatus } });
      }
      toast.success(`"${item.title}" ditandai ${label}.`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui status.');
    }
  };

  const Icon = isCompleted ? CheckCircle2 : isInProgress ? Clock3 : Circle;

  if (compact) {
    return (
      <button
        type="button"
        onClick={(e) => void handleCycle(e)}
        disabled={pendingMutation}
        title={`Klik untuk ubah status (${STATUS_LABELS[item.status] ?? item.status})`}
        aria-label={`Ubah status ${item.title}`}
        className={cn(
          'inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full transition-transform active:scale-95',
          isCompleted
            ? 'text-sage'
            : isInProgress
              ? 'text-gold'
              : 'text-ink-secondary hover:text-burgundy',
        )}
      >
        <Icon className="h-3.5 w-3.5" strokeWidth={2} />
      </button>
    );
  }

  return (
    <button
      type="button"
      onClick={(e) => void handleCycle(e)}
      disabled={pendingMutation}
      title="Klik untuk ubah status: Belum → Sedang → Selesai"
      className={cn(
        'inline-flex shrink-0 items-center gap-1 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors',
        isCompleted
          ? 'border-sage/30 bg-sage/10 text-sage'
          : isInProgress
            ? 'border-gold/40 bg-gold/10 text-gold'
            : 'border-subtle bg-surface text-ink-secondary hover:border-burgundy/40 hover:text-ink',
      )}
    >
      <Icon className="h-3.5 w-3.5" strokeWidth={1.9} />
      <span>{STATUS_LABELS[item.status] ?? item.status}</span>
    </button>
  );
}
