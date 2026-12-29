import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import type { DayOfWeek } from './courses';
import { TASKS_QUERY_KEY } from './tasks';

export type RoutineType = 'personal' | 'activity' | 'other';

export const ROUTINE_TYPE_OPTIONS: { value: RoutineType; label: string }[] = [
  { value: 'personal', label: 'Personal' },
  { value: 'activity', label: 'Aktivitas / Olahraga' },
  { value: 'other', label: 'Lainnya' },
];

export interface WeeklyRoutineDTO {
  id: string;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  title: string;
  description: string | null;
  day_of_week: DayOfWeek;
  start_time: string;
  end_time: string;
  location: string | null;
  routine_type: RoutineType;
  color_hex: string;
  created_at: string;
  updated_at: string;
}

export interface CreateRoutinePayload {
  title: string;
  category_id?: string | null;
  description?: string | null;
  day_of_week: DayOfWeek;
  start_time: string;
  end_time: string;
  location?: string | null;
  routine_type?: RoutineType;
  color_hex?: string;
}

export type UpdateRoutinePayload = Partial<CreateRoutinePayload>;

export const ROUTINES_QUERY_KEY = ['weekly-routines'] as const;

export function useRoutines(dayOfWeek = 'all', routineType = 'all') {
  return useQuery<WeeklyRoutineDTO[]>({
    queryKey: [...ROUTINES_QUERY_KEY, { dayOfWeek, routineType }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (dayOfWeek && dayOfWeek !== 'all') sp.set('day_of_week', dayOfWeek);
      if (routineType && routineType !== 'all') sp.set('routine_type', routineType);
      const qs = sp.toString();
      return apiRequest<WeeklyRoutineDTO[]>(`/weekly-routines${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useCreateRoutine() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateRoutinePayload) =>
      apiRequest<WeeklyRoutineDTO>('/weekly-routines', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ROUTINES_QUERY_KEY });
    },
  });
}

export function useUpdateRoutine() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateRoutinePayload }) =>
      apiRequest<WeeklyRoutineDTO>(`/weekly-routines/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ROUTINES_QUERY_KEY });
    },
  });
}

export function useDeleteRoutine() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/weekly-routines/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ROUTINES_QUERY_KEY });
    },
  });
}

export function useCopyRoutineToTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, due_date }: { id: string; due_date?: string }) =>
      apiRequest<{ id: string; title: string; due_date: string | null }>(
        `/weekly-routines/${id}/copy-to-task`,
        {
          method: 'POST',
          body: JSON.stringify({ due_date }),
        },
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}
