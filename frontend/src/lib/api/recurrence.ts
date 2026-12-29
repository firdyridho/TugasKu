import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import { CALENDAR_QUERY_KEY, PERSONAL_EVENTS_QUERY_KEY } from './calendar';
import { DASHBOARD_QUERY_KEY } from './dashboard';

export type RecurrenceFrequency = 'daily' | 'weekly' | 'monthly';
export type RecurrenceEndType = 'never' | 'until_date' | 'count';
export type RecurrenceWeekday =
  | 'monday'
  | 'tuesday'
  | 'wednesday'
  | 'thursday'
  | 'friday'
  | 'saturday'
  | 'sunday';

export interface RecurrenceRuleInput {
  frequency: RecurrenceFrequency;
  interval_count: number;
  weekdays?: RecurrenceWeekday[];
  day_of_month?: number | null;
  end_type: RecurrenceEndType;
  until_date?: string | null;
  max_occurrences?: number | null;
}

export const DEFAULT_RECURRENCE_INPUT: RecurrenceRuleInput = {
  frequency: 'weekly',
  interval_count: 1,
  weekdays: ['monday'],
  day_of_month: null,
  end_type: 'never',
  until_date: null,
  max_occurrences: null,
};

export interface RecurrenceRuleDTO extends RecurrenceRuleInput {
  id: string;
  task_id?: string | null;
  personal_event_id?: string | null;
  weekdays: RecurrenceWeekday[];
  created_at: string;
  updated_at: string;
}

export type OccurrenceActionScope = 'this_only' | 'this_and_following';
export type OccurrenceActionKind = 'skip' | 'complete' | 'modify';

export interface OccurrenceOverridePayload {
  title?: string;
  date?: string;
  start_at?: string;
  end_at?: string;
  status?: 'todo' | 'in_progress' | 'completed' | 'cancelled';
  notes?: string;
}

export interface OccurrenceActionPayload {
  scope: OccurrenceActionScope;
  action: OccurrenceActionKind;
  override?: OccurrenceOverridePayload;
}

export interface OccurrenceActionResultDTO {
  scope: OccurrenceActionScope;
  action: OccurrenceActionKind;
  occurrence_date: string;
  truncated_rule_id?: string;
  new_rule_id?: string;
  new_entity_id?: string;
}

const WEEKDAY_SHORT_ID: Record<string, string> = {
  monday: 'Sen',
  tuesday: 'Sel',
  wednesday: 'Rab',
  thursday: 'Kam',
  friday: 'Jum',
  saturday: 'Sab',
  sunday: 'Min',
};

export function formatRecurrenceSummary(rule: RecurrenceRuleDTO | RecurrenceRuleInput | null | undefined): string {
  if (!rule) return '';
  const every = rule.interval_count > 1 ? `Setiap ${rule.interval_count} ` : 'Setiap ';
  let base = '';
  switch (rule.frequency) {
    case 'daily':
      base = `${every}hari`;
      break;
    case 'weekly': {
      const days = (rule.weekdays ?? [])
        .map((d) => WEEKDAY_SHORT_ID[d] ?? d)
        .filter(Boolean);
      base = `${every}minggu${days.length > 0 ? ` (${days.join(', ')})` : ''}`;
      break;
    }
    case 'monthly':
      base = `${every}bulan${rule.day_of_month ? ` tgl ${rule.day_of_month}` : ''}`;
      break;
  }
  if (rule.end_type === 'until_date' && rule.until_date) {
    return `${base} s.d. ${rule.until_date}`;
  }
  if (rule.end_type === 'count' && rule.max_occurrences) {
    return `${base} (${rule.max_occurrences}x)`;
  }
  return base;
}

export function useUpdateRecurrenceRule() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: RecurrenceRuleInput }) =>
      apiRequest<RecurrenceRuleDTO>(`/recurrence-rules/${id}`, {
        method: 'PUT',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}

export function useDeleteRecurrenceRule() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/recurrence-rules/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}

export function useOccurrenceAction() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      ruleId,
      date,
      payload,
    }: {
      ruleId: string;
      date: string;
      payload: OccurrenceActionPayload;
    }) =>
      apiRequest<OccurrenceActionResultDTO>(
        `/recurrence-rules/${ruleId}/occurrences/${date}/action`,
        {
          method: 'POST',
          body: JSON.stringify(payload),
        },
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['tasks'] });
      void qc.invalidateQueries({ queryKey: CALENDAR_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: PERSONAL_EVENTS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: DASHBOARD_QUERY_KEY });
    },
  });
}
