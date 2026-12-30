import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import type { DayOfWeek } from './courses';

export type HabitType = 'binary' | 'measurable';
export type ScheduleType = 'daily' | 'selected_days' | 'weekly_quota';
export type ExceptionType = 'rest_day' | 'skip_day';
export type HabitDailyStatus = 'pending' | 'in_progress' | 'completed';

export interface ScheduleDayDTO {
  day_of_week: DayOfWeek;
  is_rest_day: boolean;
}

export interface HabitExceptionDTO {
  id: string;
  habit_id: string;
  exception_date: string;
  exception_type: ExceptionType;
  notes: string | null;
}

export interface HabitLogDTO {
  id: string;
  habit_id: string;
  log_date: string;
  value: number;
  notes: string | null;
  created_at: string;
}

export interface DailySummaryDTO {
  date: string;
  total_value: number;
  percent: number;
  is_completed: boolean;
  status: HabitDailyStatus;
  is_scheduled: boolean;
  exception_id?: string | null;
  exception_type?: ExceptionType | null;
}

export interface LinkedHabitTaskDTO {
  id: string;
  title: string;
  status: string;
  due_date: string | null;
}

export interface HabitDTO {
  id: string;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  title: string;
  habit_type: HabitType;
  schedule_type: ScheduleType;
  target_value: number | null;
  unit: string | null;
  weekly_quota: number | null;
  start_time: string | null;
  end_time: string | null;
  notes: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  schedule_days: ScheduleDayDTO[];
  linked_tasks: LinkedHabitTaskDTO[];
  daily_streak: number;
  weekly_streak: number;
  week_unique_days: number;
  today_value: number;
  today_percent: number;
  today_completed: boolean;
  today_status: HabitDailyStatus;
  today_scheduled: boolean;
  today_exception: HabitExceptionDTO | null;
}

export interface HabitDetailDTO extends HabitDTO {
  recent_days: DailySummaryDTO[];
  logs: HabitLogDTO[];
  exceptions: HabitExceptionDTO[];
}

export interface CreateHabitPayload {
  title: string;
  category_id?: string | null;
  habit_type: HabitType;
  schedule_type: ScheduleType;
  target_value?: number | null;
  unit?: string | null;
  weekly_quota?: number | null;
  start_time?: string | null;
  end_time?: string | null;
  linked_task_id?: string | null;
  notes?: string | null;
  schedule_days?: ScheduleDayDTO[];
}

export type UpdateHabitPayload = Partial<CreateHabitPayload>;

export const HABITS_QUERY_KEY = ['habits'] as const;

export function useHabits(includeArchived = false, search = '') {
  return useQuery<HabitDTO[]>({
    queryKey: [...HABITS_QUERY_KEY, { includeArchived, search }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (includeArchived) sp.set('archived', 'all');
      if (search.trim()) sp.set('search', search.trim());
      const qs = sp.toString();
      return apiRequest<HabitDTO[]>(`/habits${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useHabitDetail(habitId: string | undefined) {
  return useQuery<HabitDetailDTO>({
    queryKey: [...HABITS_QUERY_KEY, 'detail', habitId],
    queryFn: () => apiRequest<HabitDetailDTO>(`/habits/${habitId}`),
    enabled: Boolean(habitId),
  });
}

export function useCreateHabit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateHabitPayload) =>
      apiRequest<HabitDetailDTO>('/habits', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useUpdateHabit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateHabitPayload }) =>
      apiRequest<HabitDetailDTO>(`/habits/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.id] });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useArchiveHabit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<HabitDetailDTO>(`/habits/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useDeleteHabit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/habits/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useSetHabitDailyStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      habitId,
      date,
      status,
    }: {
      habitId: string;
      date?: string;
      status: HabitDailyStatus;
    }) =>
      apiRequest<{ habit_id: string; date: string; status: HabitDailyStatus }>(
        `/habits/${habitId}/status`,
        {
          method: 'PUT',
          body: JSON.stringify({ date, status }),
        },
      ),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.habitId] });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useCreateHabitLog() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      habitId,
      log_date,
      value,
      notes,
    }: {
      habitId: string;
      log_date?: string;
      value?: number;
      notes?: string;
    }) =>
      apiRequest<HabitLogDTO>(`/habits/${habitId}/logs`, {
        method: 'POST',
        body: JSON.stringify({ log_date, value, notes }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.habitId] });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useDeleteHabitLog() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ logId }: { logId: string; habitId: string }) =>
      apiRequest<{ deleted: boolean }>(`/habit-logs/${logId}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.habitId] });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useUpsertHabitException() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      habitId,
      exception_date,
      exception_type,
      notes,
    }: {
      habitId: string;
      exception_date: string;
      exception_type: ExceptionType;
      notes?: string;
    }) =>
      apiRequest<HabitExceptionDTO>(`/habits/${habitId}/exceptions`, {
        method: 'POST',
        body: JSON.stringify({ exception_date, exception_type, notes }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.habitId] });
    },
  });
}

export function useDeleteHabitException() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ exceptionId }: { exceptionId: string; habitId: string }) =>
      apiRequest<{ deleted: boolean }>(`/habit-exceptions/${exceptionId}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: HABITS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...HABITS_QUERY_KEY, 'detail', vars.habitId] });
    },
  });
}
