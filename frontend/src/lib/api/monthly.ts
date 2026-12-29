import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import { TASKS_QUERY_KEY } from './tasks';

export type MonthlyGoalStatus = 'active' | 'completed' | 'archived' | 'cancelled';
export type MonthlyChecklistStatus =
  | 'pending'
  | 'in_progress'
  | 'completed'
  | 'cancelled'
  | 'archived';

export interface MonthlyChecklistItemDTO {
  id: string;
  monthly_goal_id: string;
  linked_task_id: string | null;
  linked_task_title: string | null;
  linked_task_status: string | null;
  title: string;
  status: MonthlyChecklistStatus;
  unlinked_reason: string | null;
  position: number;
  created_at: string;
  updated_at: string;
}

export interface MonthlyGoalDTO {
  id: string;
  monthly_plan_id: string;
  section_id: string | null;
  global_goal_id: string | null;
  global_goal_title: string | null;
  origin_monthly_goal_id: string | null;
  title: string;
  notes: string | null;
  target_date: string | null;
  status: MonthlyGoalStatus;
  active_total: number;
  completed_active: number;
  progress_percent: number | null;
  checklist_items: MonthlyChecklistItemDTO[];
  created_at: string;
  updated_at: string;
}

export interface MonthlySectionDTO {
  id: string;
  monthly_plan_id: string;
  title: string;
  position: number;
}

export interface MonthlyPlanDTO {
  id: string;
  year: number;
  month: number;
  main_focus: string | null;
  exists: boolean;
  sections: MonthlySectionDTO[];
  goals: MonthlyGoalDTO[];
  created_at: string | null;
  updated_at: string | null;
}

export const MONTHLY_QUERY_KEY = ['monthly-plans'] as const;

export function useMonthlyPlan(year: number, month: number) {
  return useQuery<MonthlyPlanDTO>({
    queryKey: [...MONTHLY_QUERY_KEY, year, month],
    queryFn: () => apiRequest<MonthlyPlanDTO>(`/monthly-plans/${year}/${month}`),
    enabled: year >= 2000 && month >= 1 && month <= 12,
  });
}

export function useUpdateMonthlyFocus(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (main_focus: string | null) =>
      apiRequest<MonthlyPlanDTO>(`/monthly-plans/${year}/${month}`, {
        method: 'PATCH',
        body: JSON.stringify({ main_focus }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useCreateMonthlySection(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ title, position }: { title: string; position?: number }) =>
      apiRequest<MonthlySectionDTO>(`/monthly-plans/${year}/${month}/sections`, {
        method: 'POST',
        body: JSON.stringify({ title, position }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useDeleteMonthlySection(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (sectionId: string) =>
      apiRequest<{ deleted: boolean }>(`/monthly-sections/${sectionId}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useCreateMonthlyGoal(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      title: string;
      section_id?: string | null;
      global_goal_id?: string | null;
      notes?: string | null;
      target_date?: string | null;
    }) =>
      apiRequest<MonthlyGoalDTO>(`/monthly-plans/${year}/${month}/goals`, {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useUpdateMonthlyGoal(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: string;
      data: {
        title?: string;
        section_id?: string | null;
        global_goal_id?: string | null;
        notes?: string | null;
        target_date?: string | null;
        status?: MonthlyGoalStatus;
      };
    }) =>
      apiRequest<MonthlyGoalDTO>(`/monthly-goals/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useDeleteMonthlyGoal(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/monthly-goals/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useCarryForwardMonthlyGoal(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      target_year,
      target_month,
      title,
      checklist_item_ids,
    }: {
      id: string;
      target_year: number;
      target_month: number;
      title?: string;
      checklist_item_ids: string[];
    }) =>
      apiRequest<MonthlyGoalDTO>(`/monthly-goals/${id}/carry-forward`, {
        method: 'POST',
        body: JSON.stringify({ target_year, target_month, title, checklist_item_ids }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
      void qc.invalidateQueries({
        queryKey: [...MONTHLY_QUERY_KEY, vars.target_year, vars.target_month],
      });
    },
  });
}

export function useCreateMonthlyChecklist(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ goalId, title }: { goalId: string; title: string }) =>
      apiRequest<MonthlyChecklistItemDTO>(`/monthly-goals/${goalId}/checklists`, {
        method: 'POST',
        body: JSON.stringify({ title }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useUpdateMonthlyChecklist(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: string;
      data: { title?: string; status?: MonthlyChecklistStatus; position?: number };
    }) =>
      apiRequest<MonthlyChecklistItemDTO>(`/monthly-checklists/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useDeleteMonthlyChecklist(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/monthly-checklists/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
    },
  });
}

export function useConvertChecklistToTask(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (checklistId: string) =>
      apiRequest<{ checklist_item: MonthlyChecklistItemDTO; task_id: string; task_title: string }>(
        `/monthly-checklists/${checklistId}/convert-to-task`,
        { method: 'POST' },
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useLinkChecklistToTask(year: number, month: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, task_id }: { id: string; task_id: string | null }) =>
      apiRequest<MonthlyChecklistItemDTO>(`/monthly-checklists/${id}/link-task`, {
        method: 'POST',
        body: JSON.stringify({ task_id }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [...MONTHLY_QUERY_KEY, year, month] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}
