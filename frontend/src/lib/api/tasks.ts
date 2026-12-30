import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest, apiRequestWithMeta, type ApiMeta } from './client';
import type { RecurrenceRuleDTO, RecurrenceRuleInput } from './recurrence';

export type TaskPriority = 'low' | 'medium' | 'high';
export type TaskStatus = 'inbox' | 'todo' | 'in_progress' | 'completed' | 'cancelled';
export type WorkSessionStatus = 'planned' | 'completed' | 'cancelled';

export interface TaskDTO {
  id: string;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  course_id: string | null;
  course_title: string | null;
  course_lecturer: string | null;
  course_class_code: string | null;
  org_id: string | null;
  org_name: string | null;
  goal_id: string | null;
  goal_title: string | null;
  milestone_id: string | null;
  milestone_title: string | null;
  habit_id: string | null;
  habit_title: string | null;
  title: string;
  description: string | null;
  notes: string | null;
  submission_location: string | null;
  priority: TaskPriority;
  status: TaskStatus;
  due_date: string | null;
  due_at: string | null;
  start_time: string | null;
  end_time: string | null;
  completed_at: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  checklist_total: number;
  checklist_completed: number;
  session_count: number;
  upload_count: number;
  question_count: number;
  recurrence_rule?: RecurrenceRuleDTO | null;
}

export interface ChecklistItemDTO {
  id: string;
  task_id: string;
  title: string;
  is_completed: boolean;
  position: number;
  created_at: string;
  updated_at: string;
}

export interface WorkSessionDTO {
  id: string;
  task_id: string;
  start_at: string;
  end_at: string;
  status: WorkSessionStatus;
  notes: string | null;
  created_at: string;
  updated_at: string;
}

export interface OverlapWarningDTO {
  session_id: string;
  task_id: string;
  task_title: string;
  start_at: string;
  end_at: string;
  message: string;
}

export interface TaskDetailDTO extends TaskDTO {
  checklist_items: ChecklistItemDTO[];
  work_sessions: WorkSessionDTO[];
}

export interface CompleteTaskResult {
  task: TaskDTO;
  cancelled_future_sessions: number;
}

export interface WorkSessionResult {
  session: WorkSessionDTO;
  warnings: OverlapWarningDTO[];
}

export interface WeekDaySummaryDTO {
  date: string;
  total_count: number;
  completed_count: number;
}

export interface ListTasksParams {
  page?: number;
  per_page?: number;
  archived?: 'active' | 'archived' | 'all';
  status?: TaskStatus | '';
  category_id?: string;
  course_id?: string;
  org_id?: string;
  goal_id?: string;
  search?: string;
  due_date?: string;
}

export interface CreateTaskPayload {
  title: string;
  category_id?: string | null;
  course_id?: string | null;
  org_id?: string | null;
  goal_id?: string | null;
  milestone_id?: string | null;
  habit_id?: string | null;
  description?: string | null;
  notes?: string | null;
  submission_location?: string | null;
  priority?: TaskPriority;
  status?: TaskStatus;
  due_date?: string | null;
  due_at?: string | null;
  start_time?: string | null;
  end_time?: string | null;
  recurrence?: RecurrenceRuleInput | null;
}

export interface UpdateTaskPayload {
  title?: string;
  category_id?: string | null;
  goal_id?: string | null;
  milestone_id?: string | null;
  habit_id?: string | null;
  description?: string | null;
  notes?: string | null;
  submission_location?: string | null;
  priority?: TaskPriority;
  status?: TaskStatus;
  due_date?: string | null;
  due_at?: string | null;
  start_time?: string | null;
  end_time?: string | null;
  recurrence?: RecurrenceRuleInput | null;
}

export const TASKS_QUERY_KEY = ['tasks'] as const;
export const INBOX_COUNT_KEY = ['tasks', 'inbox-count'] as const;

function buildTasksQuery(params: ListTasksParams): string {
  const sp = new URLSearchParams();
  if (params.page) sp.set('page', String(params.page));
  if (params.per_page) sp.set('per_page', String(params.per_page));
  if (params.archived) sp.set('archived', params.archived);
  if (params.status) sp.set('status', params.status);
  if (params.category_id) sp.set('category_id', params.category_id);
  if (params.course_id) sp.set('course_id', params.course_id);
  if (params.org_id) sp.set('org_id', params.org_id);
  if (params.goal_id) sp.set('goal_id', params.goal_id);
  if (params.search?.trim()) sp.set('search', params.search.trim());
  if (params.due_date) sp.set('due_date', params.due_date);
  const qs = sp.toString();
  return `/tasks${qs ? `?${qs}` : ''}`;
}

export function useTasks(params: ListTasksParams = {}) {
  return useQuery<{ data: TaskDTO[]; meta: ApiMeta }>({
    queryKey: [...TASKS_QUERY_KEY, 'list', params],
    queryFn: () => apiRequestWithMeta<TaskDTO[]>(buildTasksQuery(params)),
  });
}

export function useTaskDetail(taskId: string | undefined) {
  return useQuery<TaskDetailDTO>({
    queryKey: [...TASKS_QUERY_KEY, 'detail', taskId],
    queryFn: () => apiRequest<TaskDetailDTO>(`/tasks/${taskId}`),
    enabled: Boolean(taskId),
  });
}

export function useInboxCount() {
  return useQuery<{ count: number }>({
    queryKey: INBOX_COUNT_KEY,
    queryFn: () => apiRequest<{ count: number }>('/tasks/inbox-count'),
    staleTime: 15_000,
  });
}

export function useWeekSummary(start: string, end: string) {
  return useQuery<{ days: WeekDaySummaryDTO[] }>({
    queryKey: [...TASKS_QUERY_KEY, 'week-summary', start, end],
    queryFn: () => apiRequest<{ days: WeekDaySummaryDTO[] }>(`/tasks/week-summary?start=${start}&end=${end}`),
    enabled: Boolean(start && end),
  });
}

export function useCreateTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateTaskPayload) =>
      apiRequest<TaskDTO>('/tasks', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
      void qc.invalidateQueries({ queryKey: ['organisations'] });
      void qc.invalidateQueries({ queryKey: ['habits'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useUpdateTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateTaskPayload }) =>
      apiRequest<TaskDTO>(`/tasks/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.id] });
      void qc.invalidateQueries({ queryKey: ['goals'] });
      void qc.invalidateQueries({ queryKey: ['monthly-plans'] });
      void qc.invalidateQueries({ queryKey: ['habits'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useConvertTaskToGoal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      taskId,
      goal_type,
      progress_mode,
    }: {
      taskId: string;
      goal_type?: string;
      progress_mode?: string;
    }) =>
      apiRequest<{ goal_id: string; title: string }>(`/tasks/${taskId}/convert-to-goal`, {
        method: 'POST',
        body: JSON.stringify({ goal_type, progress_mode }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['goals'] });
    },
  });
}

export function useArchiveTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<TaskDTO>(`/tasks/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
      void qc.invalidateQueries({ queryKey: ['organisations'] });
    },
  });
}

export function useDeleteTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/tasks/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
      void qc.invalidateQueries({ queryKey: ['organisations'] });
    },
  });
}

export function useCompleteTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<CompleteTaskResult>(`/tasks/${id}/complete`, {
        method: 'POST',
      }),
    onMutate: async (taskId) => {
      await qc.cancelQueries({ queryKey: TASKS_QUERY_KEY });
      const prevLists = qc.getQueriesData<{ data: TaskDTO[]; meta: ApiMeta }>({
        queryKey: [...TASKS_QUERY_KEY, 'list'],
      });
      prevLists.forEach(([key, snapshot]) => {
        if (!snapshot) return;
        qc.setQueryData(key, {
          ...snapshot,
          data: snapshot.data.map((t) =>
            t.id === taskId ? { ...t, status: 'completed' as const } : t,
          ),
        });
      });
      const prevDetail = qc.getQueryData<TaskDetailDTO>([...TASKS_QUERY_KEY, 'detail', taskId]);
      if (prevDetail) {
        qc.setQueryData([...TASKS_QUERY_KEY, 'detail', taskId], {
          ...prevDetail,
          status: 'completed' as const,
        });
      }
      return { prevLists, prevDetail, taskId };
    },
    onError: (_err, _id, ctx) => {
      if (!ctx) return;
      ctx.prevLists.forEach(([key, snapshot]) => {
        qc.setQueryData(key, snapshot);
      });
      if (ctx.prevDetail) {
        qc.setQueryData([...TASKS_QUERY_KEY, 'detail', ctx.taskId], ctx.prevDetail);
      }
    },
    onSettled: (_res, _err, id) => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', id] });
      void qc.invalidateQueries({ queryKey: ['habits'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useReopenTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, status = 'todo' }: { id: string; status?: 'todo' | 'in_progress' }) =>
      apiRequest<TaskDTO>(`/tasks/${id}/reopen`, {
        method: 'POST',
        body: JSON.stringify({ status }),
      }),
    onSettled: (_res, _err, vars) => {
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.id] });
      void qc.invalidateQueries({ queryKey: ['habits'] });
      void qc.invalidateQueries({ queryKey: ['calendar'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

export function useCreateWorkSession() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      taskId,
      start_at,
      end_at,
      status = 'planned',
      notes,
    }: {
      taskId: string;
      start_at: string;
      end_at: string;
      status?: WorkSessionStatus;
      notes?: string | null;
    }) =>
      apiRequest<WorkSessionResult>(`/tasks/${taskId}/sessions`, {
        method: 'POST',
        body: JSON.stringify({ start_at, end_at, status, notes }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useUpdateWorkSession() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      sessionId,
      data,
    }: {
      sessionId: string;
      taskId: string;
      data: Partial<{ start_at: string; end_at: string; status: WorkSessionStatus; notes: string | null }>;
    }) =>
      apiRequest<WorkSessionResult>(`/work-sessions/${sessionId}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
    },
  });
}

export function useDeleteWorkSession() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ sessionId }: { sessionId: string; taskId: string }) =>
      apiRequest<{ status: string }>(`/work-sessions/${sessionId}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useCreateChecklistItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ taskId, title }: { taskId: string; title: string }) =>
      apiRequest<ChecklistItemDTO>(`/tasks/${taskId}/checklists`, {
        method: 'POST',
        body: JSON.stringify({ title }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useUpdateChecklistItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      itemId,
      data,
    }: {
      itemId: string;
      taskId: string;
      data: Partial<{ title: string; is_completed: boolean; position: number }>;
    }) =>
      apiRequest<ChecklistItemDTO>(`/task-checklists/${itemId}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSettled: (_, _err, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useDeleteChecklistItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ itemId }: { itemId: string; taskId: string }) =>
      apiRequest<{ status: string }>(`/task-checklists/${itemId}`, {
        method: 'DELETE',
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...TASKS_QUERY_KEY, 'detail', vars.taskId] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}
