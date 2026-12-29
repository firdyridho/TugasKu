import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest, apiRequestWithMeta, type ApiMeta } from './client';

export type ReminderSourceType = 'task' | 'exam' | 'org_agenda' | 'personal_event';
export type ReminderStatus = 'scheduled' | 'sent' | 'cancelled' | 'failed';
export type NotificationSourceType = ReminderSourceType | 'system';

export interface ReminderDTO {
  id: string;
  source_type: ReminderSourceType;
  source_id: string | null;
  task_id: string | null;
  exam_id: string | null;
  org_agenda_id: string | null;
  personal_event_id: string | null;
  title: string;
  message: string | null;
  remind_at: string;
  offset_minutes: number | null;
  status: ReminderStatus;
  sent_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface NotificationDTO {
  id: string;
  reminder_id: string | null;
  source_type: NotificationSourceType;
  source_id: string | null;
  title: string;
  body: string;
  action_url: string | null;
  is_read: boolean;
  read_at: string | null;
  created_at: string;
}

export interface ReminderPreferencesDTO {
  in_app_enabled: boolean;
  default_offset_minutes: number;
  remind_tasks: boolean;
  remind_exams: boolean;
  remind_org_agendas: boolean;
  remind_personal_events: boolean;
  updated_at: string;
}

export interface ListRemindersFilter {
  page?: number;
  per_page?: number;
  status?: ReminderStatus | 'all';
  source_type?: ReminderSourceType;
  source_id?: string;
}

export interface CreateReminderPayload {
  task_id?: string;
  exam_id?: string;
  org_agenda_id?: string;
  personal_event_id?: string;
  title?: string;
  message?: string | null;
  remind_at?: string;
  offset_minutes?: number;
}

export interface UpdateReminderPayload {
  title?: string;
  message?: string | null;
  clear_message?: boolean;
  remind_at?: string;
  offset_minutes?: number;
  status?: 'scheduled' | 'cancelled';
}

export interface UpdateReminderPreferencesPayload {
  in_app_enabled?: boolean;
  default_offset_minutes?: number;
  remind_tasks?: boolean;
  remind_exams?: boolean;
  remind_org_agendas?: boolean;
  remind_personal_events?: boolean;
}

export const REMINDERS_QUERY_KEY = ['reminders'] as const;
export const NOTIFICATIONS_QUERY_KEY = ['notifications'] as const;
export const UNREAD_COUNT_QUERY_KEY = ['notifications-unread-count'] as const;
export const REMINDER_PREFS_QUERY_KEY = ['notification-preferences'] as const;

export function useReminders(filter: ListRemindersFilter = {}, enabled = true) {
  const qs = new URLSearchParams();
  if (filter.page) qs.set('page', String(filter.page));
  if (filter.per_page) qs.set('per_page', String(filter.per_page));
  if (filter.status && filter.status !== 'all') qs.set('status', filter.status);
  if (filter.source_type) qs.set('source_type', filter.source_type);
  if (filter.source_id) qs.set('source_id', filter.source_id);

  const query = qs.toString();
  const path = query ? `/reminders?${query}` : '/reminders';

  return useQuery<{ items: ReminderDTO[]; meta: ApiMeta | null }>({
    queryKey: [...REMINDERS_QUERY_KEY, filter],
    queryFn: async () => {
      const res = await apiRequestWithMeta<ReminderDTO[]>(path);
      return { items: res.data, meta: res.meta };
    },
    enabled,
  });
}

export function useCreateReminder() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateReminderPayload) =>
      apiRequest<ReminderDTO>('/reminders', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REMINDERS_QUERY_KEY });
    },
  });
}

export function useUpdateReminder() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateReminderPayload }) =>
      apiRequest<ReminderDTO>(`/reminders/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REMINDERS_QUERY_KEY });
    },
  });
}

export function useDeleteReminder() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/reminders/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REMINDERS_QUERY_KEY });
    },
  });
}

export function useNotifications(
  opts: { page?: number; per_page?: number; unread?: boolean } = {},
  enabled = true,
) {
  const qs = new URLSearchParams();
  if (opts.page) qs.set('page', String(opts.page));
  if (opts.per_page) qs.set('per_page', String(opts.per_page));
  if (opts.unread) qs.set('unread', 'true');
  const query = qs.toString();
  const path = query ? `/notifications?${query}` : '/notifications';

  return useQuery<{ items: NotificationDTO[]; meta: ApiMeta | null }>({
    queryKey: [...NOTIFICATIONS_QUERY_KEY, opts],
    queryFn: async () => {
      const res = await apiRequestWithMeta<NotificationDTO[]>(path);
      return { items: res.data, meta: res.meta };
    },
    enabled,
  });
}

export function useUnreadNotificationCount(enabled = true) {
  return useQuery<{ unread_count: number }>({
    queryKey: UNREAD_COUNT_QUERY_KEY,
    queryFn: () => apiRequest<{ unread_count: number }>('/notifications/unread-count'),
    enabled,
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
    staleTime: 25_000,
  });
}

export function useMarkNotificationRead() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<NotificationDTO>(`/notifications/${id}/read`, {
        method: 'PATCH',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: NOTIFICATIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: UNREAD_COUNT_QUERY_KEY });
    },
  });
}

export function useMarkAllNotificationsRead() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      apiRequest<{ updated_count: number }>('/notifications/read-all', {
        method: 'POST',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: NOTIFICATIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: UNREAD_COUNT_QUERY_KEY });
    },
  });
}

export function useDeleteNotification() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/notifications/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: NOTIFICATIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: UNREAD_COUNT_QUERY_KEY });
    },
  });
}

export function useReminderPreferences(enabled = true) {
  return useQuery<ReminderPreferencesDTO>({
    queryKey: REMINDER_PREFS_QUERY_KEY,
    queryFn: () => apiRequest<ReminderPreferencesDTO>('/notifications/preferences'),
    enabled,
  });
}

export function useUpdateReminderPreferences() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpdateReminderPreferencesPayload) =>
      apiRequest<ReminderPreferencesDTO>('/notifications/preferences', {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }),
    onSuccess: (updated) => {
      qc.setQueryData(REMINDER_PREFS_QUERY_KEY, updated);
    },
  });
}
