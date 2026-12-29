import * as React from 'react';
import { Link } from 'react-router-dom';
import { CalendarDays, CheckCircle2, Circle, Clock3, Repeat } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  formatLocalDateISO,
  getDeadlineUrgency,
  getPriorityLabel,
  getStatusLabel,
} from '@/features/tasks/taskUtils';
import type { TaskDTO } from '@/lib/api/tasks';
import { cn } from '@/lib/utils';

interface TasksTimelineViewProps {
  tasks: TaskDTO[];
  onQuickCycle: (task: TaskDTO) => Promise<void> | void;
}

interface TimelineGroup {
  key: string;
  label: string;
  isOverdue?: boolean;
  items: TaskDTO[];
}

function getTaskDueDayISO(t: TaskDTO): string | null {
  if (t.due_date) return t.due_date;
  if (t.due_at) {
    const d = new Date(t.due_at);
    if (!Number.isNaN(d.getTime())) {
      return formatLocalDateISO(d);
    }
  }
  return null;
}

function formatTimeHM(dueAt: string | null): string | null {
  if (!dueAt) return null;
  const d = new Date(dueAt);
  if (Number.isNaN(d.getTime())) return null;
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(d);
}

function formatHeadingDate(iso: string): string {
  const dt = new Date(`${iso}T00:00:00`);
  if (Number.isNaN(dt.getTime())) return iso;
  return dt.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

export function TasksTimelineView({ tasks, onQuickCycle }: TasksTimelineViewProps) {
  const groups = React.useMemo<TimelineGroup[]>(() => {
    const today = new Date();
    const todayISO = formatLocalDateISO(today);
    const tmrw = new Date(today.getFullYear(), today.getMonth(), today.getDate() + 1);
    const tomorrowISO = formatLocalDateISO(tmrw);

    const overdue: TaskDTO[] = [];
    const byDate = new Map<string, TaskDTO[]>();
    const noDate: TaskDTO[] = [];

    for (const task of tasks) {
      const dayISO = getTaskDueDayISO(task);
      if (!dayISO) {
        noDate.push(task);
        continue;
      }
      if (dayISO < todayISO && task.status !== 'completed' && task.status !== 'cancelled') {
        overdue.push(task);
        continue;
      }
      const list = byDate.get(dayISO) ?? [];
      list.push(task);
      byDate.set(dayISO, list);
    }

    const out: TimelineGroup[] = [];
    if (overdue.length > 0) {
      out.push({ key: 'overdue', label: 'Terlewat', isOverdue: true, items: overdue });
    }

    const sortedDates = Array.from(byDate.keys()).sort();
    for (const iso of sortedDates) {
      let label = formatHeadingDate(iso);
      if (iso === todayISO) label = `Hari Ini — ${label}`;
      else if (iso === tomorrowISO) label = `Besok — ${label}`;
      out.push({ key: iso, label, items: byDate.get(iso) ?? [] });
    }

    if (noDate.length > 0) {
      out.push({ key: 'no-date', label: 'Tanpa Tenggat', items: noDate });
    }
    return out;
  }, [tasks]);

  return (
    <div className="space-y-6">
      {groups.map((grp) => (
        <section key={grp.key} className="space-y-3">
          <div className="flex items-center gap-2">
            <CalendarDays
              className={cn('h-4 w-4', grp.isOverdue ? 'text-danger' : 'text-burgundy')}
              strokeWidth={1.75}
            />
            <h3
              className={cn(
                'text-sm font-semibold',
                grp.isOverdue ? 'text-danger' : 'text-ink',
              )}
            >
              {grp.label}
            </h3>
            <span className="font-mono text-xs tabular-nums text-ink-secondary">
              ({grp.items.length})
            </span>
          </div>

          <div className="ml-2 space-y-2.5 border-l-2 border-subtle pl-4">
            {grp.items.map((task) => {
              const urgency = getDeadlineUrgency(task.due_date, task.due_at, task.status);
              const hm = formatTimeHM(task.due_at);
              const isCompleted = task.status === 'completed';

              return (
                <div
                  key={task.id}
                  className="relative flex flex-col justify-between gap-3 rounded-lg border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center"
                >
                  <div className="flex min-w-0 items-start gap-3">
                    <button
                      type="button"
                      onClick={() => void onQuickCycle(task)}
                      title={`Status: ${getStatusLabel(task.status)}`}
                      className="mt-0.5 shrink-0 text-ink-secondary hover:text-burgundy"
                    >
                      {isCompleted ? (
                        <CheckCircle2 className="h-5 w-5 text-success" strokeWidth={1.75} />
                      ) : task.status === 'in_progress' ? (
                        <Clock3 className="h-5 w-5 text-gold" strokeWidth={1.75} />
                      ) : (
                        <Circle className="h-5 w-5 text-ink-secondary" strokeWidth={1.75} />
                      )}
                    </button>

                    <div className="min-w-0 space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        {hm && (
                          <span className="rounded bg-canvas px-1.5 py-0.5 font-mono text-xs font-semibold tabular-nums text-burgundy">
                            {hm}
                          </span>
                        )}
                        <Link
                          to={`/tasks/${task.id}`}
                          className={cn(
                            'text-sm font-semibold hover:text-burgundy hover:underline',
                            isCompleted ? 'text-ink-secondary line-through' : 'text-ink',
                          )}
                        >
                          {task.title}
                        </Link>
                      </div>

                      <div className="flex flex-wrap items-center gap-1.5 text-xs">
                        {task.category_name && (
                          <span className="inline-flex items-center gap-1 rounded border border-subtle bg-canvas px-2 py-0.5 text-ink-secondary">
                            <span
                              className="h-2 w-2 rounded-full"
                              style={{ backgroundColor: task.category_color_hex ?? '#A9824C' }}
                            />
                            {task.category_name}
                          </span>
                        )}
                        <Badge variant="outline" className="text-[11px]">
                          {getPriorityLabel(task.priority)}
                        </Badge>
                        {urgency && (
                          <Badge variant={urgency.tone} className="font-mono text-[11px] tabular-nums">
                            {urgency.label}
                          </Badge>
                        )}
                        {task.recurrence_rule && (
                          <Badge variant="outline" className="gap-1 text-[11px] text-burgundy">
                            <Repeat className="h-3 w-3" strokeWidth={1.75} />
                            Berulang
                          </Badge>
                        )}
                      </div>
                    </div>
                  </div>

                  <Button asChild variant="outline" size="sm" className="h-8 shrink-0 px-2.5 text-xs">
                    <Link to={`/tasks/${task.id}`}>Detail</Link>
                  </Button>
                </div>
              );
            })}
          </div>
        </section>
      ))}
    </div>
  );
}
