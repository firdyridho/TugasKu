import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import type { TaskStatus, TaskPriority } from './tasks';

export type GoalType = 'yearly' | 'semester' | 'monthly' | 'weekly' | 'custom';
export type GoalStatus = 'not_started' | 'in_progress' | 'completed' | 'on_hold' | 'cancelled';
export type ProgressMode = 'milestone' | 'numeric' | 'manual';
export type MilestoneStatus = 'pending' | 'completed' | 'cancelled' | 'archived';

export const GOAL_TYPE_OPTIONS: { value: GoalType; label: string }[] = [
  { value: 'yearly', label: 'Tahunan' },
  { value: 'semester', label: 'Semester' },
  { value: 'monthly', label: 'Bulanan' },
  { value: 'weekly', label: 'Mingguan' },
  { value: 'custom', label: 'Kustom' },
];

export const GOAL_STATUS_OPTIONS: { value: GoalStatus; label: string }[] = [
  { value: 'not_started', label: 'Belum Mulai' },
  { value: 'in_progress', label: 'Berjalan' },
  { value: 'completed', label: 'Tercapai' },
  { value: 'on_hold', label: 'Ditunda' },
  { value: 'cancelled', label: 'Dibatalkan' },
];

export const PROGRESS_MODE_OPTIONS: { value: ProgressMode; label: string }[] = [
  { value: 'milestone', label: 'Berbasis Milestone' },
  { value: 'numeric', label: 'Target Numerik' },
  { value: 'manual', label: 'Manual (0–100%)' },
];

export interface MilestoneDTO {
  id: string;
  goal_id: string;
  title: string;
  target_date: string | null;
  status: MilestoneStatus;
  position: number;
  created_at: string;
  updated_at: string;
}

export interface GoalLinkedTaskDTO {
  id: string;
  title: string;
  status: TaskStatus;
  priority: TaskPriority;
  milestone_id: string | null;
  milestone_title: string | null;
  due_date: string | null;
  due_at: string | null;
}

export interface GoalDTO {
  id: string;
  parent_goal_id: string | null;
  parent_goal_title: string | null;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  title: string;
  description: string | null;
  goal_type: GoalType;
  start_date: string | null;
  target_date: string | null;
  status: GoalStatus;
  progress_mode: ProgressMode;
  current_value: number;
  target_value: number | null;
  manual_progress: number;
  progress_percent: number;
  child_count: number;
  milestone_active_total: number;
  milestone_completed_total: number;
  linked_tasks_count: number;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface GoalDetailDTO extends GoalDTO {
  milestones: MilestoneDTO[];
  child_goals: GoalDTO[];
  linked_tasks: GoalLinkedTaskDTO[];
}

export interface CreateGoalPayload {
  title: string;
  parent_goal_id?: string | null;
  category_id?: string | null;
  description?: string | null;
  goal_type?: GoalType;
  start_date?: string | null;
  target_date?: string | null;
  status?: GoalStatus;
  progress_mode: ProgressMode;
  current_value?: number;
  target_value?: number | null;
  manual_progress?: number;
}

export type UpdateGoalPayload = Partial<CreateGoalPayload>;

export const GOALS_QUERY_KEY = ['goals'] as const;

export function useGoals(
  {
    includeArchived = false,
    status = 'all',
    goalType = 'all',
    search = '',
  }: {
    includeArchived?: boolean;
    status?: string;
    goalType?: string;
    search?: string;
  } = {},
) {
  return useQuery<GoalDTO[]>({
    queryKey: [...GOALS_QUERY_KEY, { includeArchived, status, goalType, search }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (includeArchived) sp.set('archived', 'all');
      if (status && status !== 'all') sp.set('status', status);
      if (goalType && goalType !== 'all') sp.set('goal_type', goalType);
      if (search.trim()) sp.set('search', search.trim());
      const qs = sp.toString();
      return apiRequest<GoalDTO[]>(`/goals${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useGoalDetail(goalId: string | undefined) {
  return useQuery<GoalDetailDTO>({
    queryKey: [...GOALS_QUERY_KEY, 'detail', goalId],
    queryFn: () => apiRequest<GoalDetailDTO>(`/goals/${goalId}`),
    enabled: Boolean(goalId),
  });
}

export function useCreateGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateGoalPayload) =>
      apiRequest<GoalDTO>('/goals', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
    },
  });
}

export function useUpdateGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateGoalPayload }) =>
      apiRequest<GoalDTO>(`/goals/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...GOALS_QUERY_KEY, 'detail', vars.id] });
    },
  });
}

export function useArchiveGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<GoalDTO>(`/goals/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
    },
  });
}

export function useDeleteGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/goals/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
    },
  });
}

export function useCreateMilestone() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      goalId,
      title,
      target_date,
    }: {
      goalId: string;
      title: string;
      target_date?: string | null;
    }) =>
      apiRequest<MilestoneDTO>(`/goals/${goalId}/milestones`, {
        method: 'POST',
        body: JSON.stringify({ title, target_date }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...GOALS_QUERY_KEY, 'detail', vars.goalId] });
    },
  });
}

export function useUpdateMilestone() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: string;
      goalId: string;
      data: { title?: string; target_date?: string | null; status?: MilestoneStatus; position?: number };
    }) =>
      apiRequest<MilestoneDTO>(`/milestones/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...GOALS_QUERY_KEY, 'detail', vars.goalId] });
    },
  });
}

export function useDeleteMilestone() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string; goalId: string }) =>
      apiRequest<{ deleted: boolean }>(`/milestones/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: GOALS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...GOALS_QUERY_KEY, 'detail', vars.goalId] });
    },
  });
}
