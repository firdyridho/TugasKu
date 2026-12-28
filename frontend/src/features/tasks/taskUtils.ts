import type { TaskDTO, TaskStatus } from '@/lib/api/tasks';

export interface UrgencyInfo {
  label: string;
  tone: 'destructive' | 'warning' | 'gold' | 'secondary' | 'success';
  isOverdue: boolean;
}

export function formatLocalDateISO(date: Date): string {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export function getWeekStartDate(anchor: Date, weekStart: 'monday' | 'sunday'): Date {
  const copy = new Date(anchor.getFullYear(), anchor.getMonth(), anchor.getDate());
  const day = copy.getDay(); // 0=Sun..6=Sat
  const diff = weekStart === 'sunday' ? day : day === 0 ? 6 : day - 1;
  copy.setDate(copy.getDate() - diff);
  return copy;
}

export interface WeekDayCell {
  iso: string;
  shortDay: string;
  dayNum: string;
  isToday: boolean;
}

const DAY_NAMES_ID = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];

export function buildWeekDays(anchor: Date, weekStart: 'monday' | 'sunday'): WeekDayCell[] {
  const start = getWeekStartDate(anchor, weekStart);
  const todayIso = formatLocalDateISO(new Date());
  const out: WeekDayCell[] = [];
  for (let i = 0; i < 7; i++) {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
    const iso = formatLocalDateISO(d);
    out.push({
      iso,
      shortDay: DAY_NAMES_ID[d.getDay()] ?? '',
      dayNum: String(d.getDate()),
      isToday: iso === todayIso,
    });
  }
  return out;
}

export function getTaskEffectiveDateISO(task: Pick<TaskDTO, 'due_date' | 'due_at'>): string | null {
  if (task.due_date) return task.due_date;
  if (task.due_at) return formatLocalDateISO(new Date(task.due_at));
  return null;
}

export function getDeadlineUrgency(
  dueDate: string | null,
  dueAt: string | null,
  status: TaskStatus,
): UrgencyInfo | null {
  if (!dueDate && !dueAt) return null;

  const now = new Date();
  const todayStart = new Date(now.getFullYear(), now.getMonth(), now.getDate());

  if (dueAt) {
    const target = new Date(dueAt);
    const targetDay = new Date(target.getFullYear(), target.getMonth(), target.getDate());
    const diffDays = Math.round((targetDay.getTime() - todayStart.getTime()) / 86_400_000);
    const hhmm = new Intl.DateTimeFormat('id-ID', {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }).format(target);

    if (status !== 'completed' && status !== 'cancelled' && target.getTime() < now.getTime()) {
      return { label: `Terlewat (${hhmm})`, tone: 'destructive', isOverdue: true };
    }
    if (diffDays === 0) {
      return { label: `Hari Ini (${hhmm})`, tone: 'warning', isOverdue: false };
    }
    if (diffDays === 1) {
      return { label: `Besok (${hhmm})`, tone: 'gold', isOverdue: false };
    }
    if (diffDays > 1 && diffDays <= 7) {
      return { label: `${diffDays} hari lagi`, tone: 'secondary', isOverdue: false };
    }
    const formatted = new Intl.DateTimeFormat('id-ID', {
      day: 'numeric',
      month: 'short',
    }).format(target);
    return { label: `${formatted} (${hhmm})`, tone: 'secondary', isOverdue: false };
  }

  if (dueDate) {
    const [y, m, d] = dueDate.split('-').map(Number);
    const targetDay = new Date(y, (m || 1) - 1, d || 1);
    const diffDays = Math.round((targetDay.getTime() - todayStart.getTime()) / 86_400_000);

    if (status !== 'completed' && status !== 'cancelled' && diffDays < 0) {
      return { label: 'Terlewat', tone: 'destructive', isOverdue: true };
    }
    if (diffDays === 0) {
      return { label: 'Hari Ini', tone: 'warning', isOverdue: false };
    }
    if (diffDays === 1) {
      return { label: 'Besok', tone: 'gold', isOverdue: false };
    }
    if (diffDays > 1 && diffDays <= 7) {
      return { label: `${diffDays} hari lagi`, tone: 'secondary', isOverdue: false };
    }
    const formatted = new Intl.DateTimeFormat('id-ID', {
      day: 'numeric',
      month: 'short',
    }).format(targetDay);
    return { label: formatted, tone: 'secondary', isOverdue: false };
  }

  return null;
}

// PRD 3.4: Only show Soft Incomplete Badge when non-inbox task has BOTH empty deadline and empty category.
export function isSoftIncompleteTask(task: Pick<TaskDTO, 'status' | 'due_date' | 'due_at' | 'category_id'>): boolean {
  if (task.status === 'inbox') return false;
  return !task.due_date && !task.due_at && !task.category_id;
}

export function extractValidHttpUrl(raw: string | null | undefined): string | null {
  if (!raw) return null;
  const trimmed = raw.trim();
  if (!trimmed) return null;

  const urlCandidate = /^https?:\/\//i.test(trimmed)
    ? trimmed
    : /^www\./i.test(trimmed)
      ? `https://${trimmed}`
      : null;

  if (!urlCandidate) {
    const match = trimmed.match(/https?:\/\/[^\s]+/i);
    if (!match) return null;
    try {
      const parsed = new URL(match[0]);
      return parsed.href;
    } catch {
      return null;
    }
  }

  try {
    const parsed = new URL(urlCandidate);
    return parsed.href;
  } catch {
    return null;
  }
}

export function getNextQuickCycleStatus(status: TaskStatus): 'todo' | 'in_progress' | 'completed' {
  if (status === 'todo' || status === 'inbox') return 'in_progress';
  if (status === 'in_progress') return 'completed';
  return 'todo';
}

export function getStatusLabel(status: TaskStatus): string {
  switch (status) {
    case 'inbox':
      return 'Inbox';
    case 'todo':
      return 'Belum Mulai';
    case 'in_progress':
      return 'Sedang Jalan';
    case 'completed':
      return 'Selesai';
    case 'cancelled':
      return 'Dibatalkan';
  }
}

export function getPriorityLabel(priority: TaskDTO['priority']): string {
  switch (priority) {
    case 'high':
      return 'Tinggi';
    case 'medium':
      return 'Sedang';
    case 'low':
      return 'Rendah';
  }
}

export function toDatetimeLocalValue(iso: string | null | undefined): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mm = String(d.getMinutes()).padStart(2, '0');
  return `${y}-${m}-${day}T${hh}:${mm}`;
}
