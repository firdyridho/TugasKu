import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import { DASHBOARD_QUERY_KEY } from './dashboard';
import type { RecurrenceRuleDTO, RecurrenceRuleInput } from './recurrence';

export type CalendarViewMode = 'day' | 'week' | 'month';

export type CalendarSourceType =
  | 'task'
  | 'habit'
  | 'weekly_routine'
  | 'goal'
  | 'academic'
  | 'org_agenda'
  | 'personal_event';

export type CalendarActivityType =
  | 'work_session'
  | 'deadline_marker'
  | 'habit_occurrence'
  | 'weekly_routine'
  | 'milestone'
  | 'class_session'
  | 'exam'
  | 'org_agenda'
  | 'personal_event';

export const SOURCE_TYPE_OPTIONS: { value: CalendarSourceType; label: string }[] = [
  { value: 'task', label: 'Tugas' },
  { value: 'academic', label: 'Kuliah & Ujian' },
  { value: 'org_agenda', label: 'Agenda Organisasi' },
  { value: 'habit', label: 'Habits' },
  { value: 'weekly_routine', label: 'Rutinitas Mingguan' },
  { value: 'goal', label: 'Goals & Milestone' },
  { value: 'personal_event', label: 'Acara Pribadi' },
];

export const ACTIVITY_TYPE_OPTIONS: { value: CalendarActivityType; label: string }[] = [
  { value: 'class_session', label: 'Jadwal Kuliah' },
  { value: 'exam', label: 'Ujian UTS / UAS' },
  { value: 'work_session', label: 'Work Session' },
  { value: 'deadline_marker', label: 'Deadline Tugas' },
  { value: 'org_agenda', label: 'Agenda Organisasi' },
  { value: 'weekly_routine', label: 'Rutinitas Mingguan' },
  { value: 'habit_occurrence', label: 'Kebiasaan Terjadwal' },
  { value: 'milestone', label: 'Target Goal / Milestone' },
  { value: 'personal_event', label: 'Acara Pribadi' },
];

export const CALENDAR_STATUS_OPTIONS: { value: string; label: string }[] = [
  { value: 'planned', label: 'Terjadwal' },
  { value: 'todo', label: 'Todo' },
  { value: 'in_progress', label: 'Dikerjakan' },
  { value: 'pending', label: 'Menunggu' },
  { value: 'completed', label: 'Selesai' },
  { value: 'rest_day', label: 'Rest Day' },
  { value: 'skip_day', label: 'Skip Day' },
];

export interface CalendarFilters {
  category_ids?: string[];
  source_types?: string[];
  activity_types?: string[];
  statuses?: string[];
}

export interface CalendarItemDTO {
  id: string;
  source_id: string;
  source_type: CalendarSourceType;
  activity_type: CalendarActivityType;
  title: string;
  subtitle?: string | null;
  description?: string | null;
  location?: string | null;
  date: string;
  start_at?: string | null;
  end_at?: string | null;
  start_time?: string | null;
  end_time?: string | null;
  is_all_day: boolean;
  status: string;
  category_id?: string | null;
  category_name?: string | null;
  color_hex: string;
  href: string;
  is_recurring?: boolean;
  recurrence_rule_id?: string | null;
  occurrence_date?: string | null;
}

export interface CalendarPreferencesDTO {
  default_view_mobile: CalendarViewMode;
  default_view_desktop: CalendarViewMode;
  saved_filters: CalendarFilters;
  updated_at: string;
}

export interface PersonalEventDTO {
  id: string;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  title: string;
  description: string | null;
  location: string | null;
  is_all_day: boolean;
  event_date: string | null;
  start_at: string | null;
  end_at: string | null;
  created_at: string;
  updated_at: string;
  recurrence_rule?: RecurrenceRuleDTO | null;
}

export interface CreatePersonalEventPayload {
  title: string;
  category_id?: string | null;
  description?: string | null;
  location?: string | null;
  is_all_day: boolean;
  event_date?: string | null;
  start_at?: string | null;
  end_at?: string | null;
  recurrence?: RecurrenceRuleInput | null;
}

export type UpdatePersonalEventPayload = Partial<CreatePersonalEventPayload> & {
  clear_category?: boolean;
};

export const CALENDAR_QUERY_KEY = ['calendar'] as const;
export const CALENDAR_PREFS_QUERY_KEY = ['calendar', 'preferences'] as const;
export const PERSONAL_EVENTS_QUERY_KEY = ['personal-events'] as const;

export function useCalendarItems(
  start: string,
  end: string,
  filters: CalendarFilters,
) {
  return useQuery<CalendarItemDTO[]>({
    queryKey: [...CALENDAR_QUERY_KEY, { start, end, filters }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (start) sp.set('start', start);
      if (end) sp.set('end', end);
      if (filters.category_ids?.length) {
        sp.set('category_id', filters.category_ids.join(','));
      }
      if (filters.source_types?.length) {
        sp.set('source_type', filters.source_types.join(','));
      }
      if (filters.activity_types?.length) {
        sp.set('activity_type', filters.activity_types.join(','));
      }
      if (filters.statuses?.length) {
        sp.set('status', filters.statuses.join(','));
      }
      return apiRequest<CalendarItemDTO[]>(`/calendar?${sp.toString()}`);
    },
    enabled: Boolean(start && end),
  });
}

export function useCalendarPreferences() {
  return useQuery<CalendarPreferencesDTO>({
    queryKey: CALENDAR_PREFS_QUERY_KEY,
    queryFn: () => apiRequest<CalendarPreferencesDTO>('/calendar/preferences'),
    staleTime: 60_000,
  });
}

export function useUpdateCalendarPreferences() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      default_view_mobile?: CalendarViewMode;
      default_view_desktop?: CalendarViewMode;
      saved_filters?: CalendarFilters;
    }) =>
      apiRequest<CalendarPreferencesDTO>('/calendar/preferences', {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }),
    onSuccess: (updated) => {
      qc.setQueryData(CALENDAR_PREFS_QUERY_KEY, updated);
    },
  });
}

export function usePersonalEvents(start?: string, end?: string) {
  return useQuery<PersonalEventDTO[]>({
    queryKey: [...PERSONAL_EVENTS_QUERY_KEY, { start, end }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (start) sp.set('start', start);
      if (end) sp.set('end', end);
      const qs = sp.toString();
      return apiRequest<PersonalEventDTO[]>(`/personal-events${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useCreatePersonalEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreatePersonalEventPayload) =>
      apiRequest<PersonalEventDTO>('/personal-events', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}

export function useUpdatePersonalEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdatePersonalEventPayload }) =>
      apiRequest<PersonalEventDTO>(`/personal-events/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}

export function useDeletePersonalEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/personal-events/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}
