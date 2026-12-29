import * as React from 'react';
import { Link } from 'react-router-dom';
import { ArrowRight, CheckCircle2, Circle, Clock3, GripVertical, Repeat } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { getDeadlineUrgency, getPriorityLabel } from '@/features/tasks/taskUtils';
import type { TaskDTO, TaskStatus } from '@/lib/api/tasks';
import { cn } from '@/lib/utils';

interface TasksKanbanViewProps {
  tasks: TaskDTO[];
  onChangeStatus: (task: TaskDTO, targetStatus: TaskStatus) => Promise<void> | void;
}

const KANBAN_COLUMNS: {
  status: Extract<TaskStatus, 'todo' | 'in_progress' | 'completed'>;
  title: string;
  accentClass: string;
  icon: typeof Circle;
}[] = [
  {
    status: 'todo',
    title: 'Belum Mulai',
    accentClass: 'border-t-ink-secondary/40',
    icon: Circle,
  },
  {
    status: 'in_progress',
    title: 'Sedang Jalan',
    accentClass: 'border-t-gold',
    icon: Clock3,
  },
  {
    status: 'completed',
    title: 'Selesai',
    accentClass: 'border-t-success',
    icon: CheckCircle2,
  },
];

export function TasksKanbanView({ tasks, onChangeStatus }: TasksKanbanViewProps) {
  const [draggingId, setDraggingId] = React.useState<string | null>(null);
  const [dropTarget, setDropTarget] = React.useState<TaskStatus | null>(null);

  const grouped = React.useMemo(() => {
    const map: Record<'todo' | 'in_progress' | 'completed', TaskDTO[]> = {
      todo: [],
      in_progress: [],
      completed: [],
    };
    for (const t of tasks) {
      if (t.status === 'todo' || t.status === 'in_progress' || t.status === 'completed') {
        map[t.status].push(t);
      }
    }
    return map;
  }, [tasks]);

  const handleDropOnColumn = (colStatus: TaskStatus) => {
    setDropTarget(null);
    if (!draggingId) return;
    const task = tasks.find((t) => t.id === draggingId);
    setDraggingId(null);
    if (!task || task.status === colStatus) return;
    void onChangeStatus(task, colStatus);
  };

  return (
    <div className="grid gap-4 lg:grid-cols-3">
      {KANBAN_COLUMNS.map((col) => {
        const ColIcon = col.icon;
        const colTasks = grouped[col.status];
        const isOver = dropTarget === col.status;

        return (
          <div
            key={col.status}
            onDragOver={(e) => {
              e.preventDefault();
              if (dropTarget !== col.status) setDropTarget(col.status);
            }}
            onDragLeave={() => {
              if (dropTarget === col.status) setDropTarget(null);
            }}
            onDrop={(e) => {
              e.preventDefault();
              handleDropOnColumn(col.status);
            }}
            className={cn(
              'flex min-h-[260px] flex-col rounded-xl border border-t-4 border-subtle bg-surface/70 p-3 transition-colors',
              col.accentClass,
              isOver && 'border-burgundy bg-burgundy/[0.04]',
            )}
          >
            <div className="mb-3 flex items-center justify-between px-1">
              <div className="flex items-center gap-2">
                <ColIcon className="h-4 w-4 text-ink-secondary" strokeWidth={1.75} />
                <h3 className="text-sm font-semibold text-ink">{col.title}</h3>
              </div>
              <span className="rounded-full bg-canvas px-2 py-0.5 font-mono text-xs font-semibold tabular-nums text-ink-secondary">
                {colTasks.length}
              </span>
            </div>

            {colTasks.length === 0 ? (
              <div className="flex flex-1 items-center justify-center rounded-lg border border-dashed border-subtle p-4 text-center text-xs text-ink-secondary">
                Belum ada tugas di kolom ini.
              </div>
            ) : (
              <div className="space-y-2.5">
                {colTasks.map((task) => {
                  const urgency = getDeadlineUrgency(task.due_date, task.due_at, task.status);
                  return (
                    <div
                      key={task.id}
                      draggable
                      onDragStart={() => setDraggingId(task.id)}
                      onDragEnd={() => {
                        setDraggingId(null);
                        setDropTarget(null);
                      }}
                      className={cn(
                        'space-y-2.5 rounded-lg border border-subtle bg-canvas/70 p-3 transition-colors hover:border-burgundy/40',
                        draggingId === task.id && 'opacity-50',
                      )}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <Link
                          to={`/tasks/${task.id}`}
                          className={cn(
                            'text-sm font-semibold hover:text-burgundy hover:underline',
                            task.status === 'completed' ? 'text-ink-secondary line-through' : 'text-ink',
                          )}
                        >
                          {task.title}
                        </Link>
                        <GripVertical
                          className="hidden h-4 w-4 shrink-0 cursor-grab text-ink-secondary/60 lg:block"
                          strokeWidth={1.75}
                        />
                      </div>

                      <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                        {task.category_name && (
                          <span className="inline-flex items-center gap-1 rounded border border-subtle bg-surface px-1.5 py-0.5 text-ink-secondary">
                            <span
                              className="h-1.5 w-1.5 rounded-full"
                              style={{ backgroundColor: task.category_color_hex ?? '#A9824C' }}
                            />
                            {task.category_name}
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
                          className="text-[10px]"
                        >
                          {getPriorityLabel(task.priority)}
                        </Badge>
                        {urgency && (
                          <Badge variant={urgency.tone} className="font-mono text-[10px] tabular-nums">
                            {urgency.label}
                          </Badge>
                        )}
                        {task.recurrence_rule && (
                          <Badge variant="outline" className="gap-1 text-[10px] text-burgundy">
                            <Repeat className="h-2.5 w-2.5" strokeWidth={1.75} />
                            Berulang
                          </Badge>
                        )}
                      </div>

                      {/* Quick Move Actions (Essential for Mobile + Accessible Desktop) */}
                      <div className="flex flex-wrap items-center justify-between gap-1.5 border-t border-subtle pt-2">
                        <div className="flex flex-wrap items-center gap-1">
                          {col.status !== 'todo' && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="h-7 px-2 text-[11px]"
                              onClick={() => void onChangeStatus(task, 'todo')}
                            >
                              Todo
                            </Button>
                          )}
                          {col.status !== 'in_progress' && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="h-7 px-2 text-[11px] text-gold"
                              onClick={() => void onChangeStatus(task, 'in_progress')}
                            >
                              Kerjakan
                            </Button>
                          )}
                          {col.status !== 'completed' && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="h-7 px-2 text-[11px] text-success"
                              onClick={() => void onChangeStatus(task, 'completed')}
                            >
                              Selesai
                            </Button>
                          )}
                        </div>
                        <Link
                          to={`/tasks/${task.id}`}
                          className="inline-flex items-center gap-0.5 text-[11px] font-semibold text-burgundy hover:underline"
                        >
                          <span>Buka</span>
                          <ArrowRight className="h-3 w-3" strokeWidth={1.75} />
                        </Link>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
