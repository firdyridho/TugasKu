import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest, apiRequestWithMeta, type ApiMeta } from './client';

export type ReflectionPeriodType = 'daily' | 'weekly' | 'monthly' | 'freeform';

export const REFLECTION_PERIOD_OPTIONS: { value: ReflectionPeriodType; label: string }[] = [
  { value: 'daily', label: 'Harian' },
  { value: 'weekly', label: 'Mingguan' },
  { value: 'monthly', label: 'Bulanan' },
  { value: 'freeform', label: 'Bebas' },
];

export const PERIOD_LABEL_MAP: Record<ReflectionPeriodType, string> = {
  daily: 'Harian',
  weekly: 'Mingguan',
  monthly: 'Bulanan',
  freeform: 'Bebas',
};

export interface ReflectionPromptItem {
  key: string;
  label: string;
  placeholder: string;
}

export interface ReflectionTemplateDTO {
  id: string;
  user_id: string | null;
  title: string;
  slug: string | null;
  description: string | null;
  prompts: ReflectionPromptItem[];
  is_system: boolean;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface ReflectionEntryDTO {
  id: string;
  template_id: string | null;
  template_title: string | null;
  template_slug: string | null;
  template_prompts: ReflectionPromptItem[];
  template_is_system: boolean | null;
  title: string;
  entry_date: string;
  period_type: ReflectionPeriodType;
  responses: Record<string, string>;
  is_draft: boolean;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateReflectionTemplatePayload {
  title: string;
  description?: string | null;
  prompts: ReflectionPromptItem[];
}

export interface UpdateReflectionTemplatePayload {
  title?: string;
  description?: string | null;
  prompts?: ReflectionPromptItem[];
}

export interface ReflectionListFilter {
  page?: number;
  per_page?: number;
  archived?: 'active' | 'archived' | 'all';
  template_id?: string;
  period_type?: string;
  start_date?: string;
  end_date?: string;
  q?: string;
}

export interface CreateReflectionPayload {
  template_id?: string | null;
  title: string;
  entry_date: string;
  period_type?: ReflectionPeriodType;
  responses?: Record<string, string>;
  is_draft?: boolean;
}

export interface UpdateReflectionPayload {
  title?: string;
  entry_date?: string;
  period_type?: ReflectionPeriodType;
  responses?: Record<string, string>;
  is_draft?: boolean;
}

export const REFLECTION_TEMPLATES_QUERY_KEY = ['reflection-templates'] as const;
export const REFLECTIONS_QUERY_KEY = ['reflections'] as const;

export function useReflectionTemplates(includeArchived = false) {
  return useQuery<ReflectionTemplateDTO[]>({
    queryKey: [...REFLECTION_TEMPLATES_QUERY_KEY, { includeArchived }],
    queryFn: () =>
      apiRequest<ReflectionTemplateDTO[]>(
        `/reflection-templates${includeArchived ? '?include_archived=true' : ''}`,
      ),
  });
}

export function useCreateReflectionTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateReflectionTemplatePayload) =>
      apiRequest<ReflectionTemplateDTO>('/reflection-templates', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTION_TEMPLATES_QUERY_KEY });
    },
  });
}

export function useUpdateReflectionTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateReflectionTemplatePayload }) =>
      apiRequest<ReflectionTemplateDTO>(`/reflection-templates/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTION_TEMPLATES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: REFLECTIONS_QUERY_KEY });
    },
  });
}

export function useArchiveReflectionTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<ReflectionTemplateDTO>(`/reflection-templates/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTION_TEMPLATES_QUERY_KEY });
    },
  });
}

export function useDeleteReflectionTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/reflection-templates/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTION_TEMPLATES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: REFLECTIONS_QUERY_KEY });
    },
  });
}

export function useReflections(filter: ReflectionListFilter = {}) {
  return useQuery<{ data: ReflectionEntryDTO[]; meta: ApiMeta }>({
    queryKey: [...REFLECTIONS_QUERY_KEY, filter],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (filter.page && filter.page > 1) sp.set('page', String(filter.page));
      if (filter.per_page) sp.set('per_page', String(filter.per_page));
      if (filter.archived && filter.archived !== 'active') sp.set('archived', filter.archived);
      if (filter.template_id && filter.template_id !== 'all') sp.set('template_id', filter.template_id);
      if (filter.period_type && filter.period_type !== 'all') sp.set('period_type', filter.period_type);
      if (filter.start_date) sp.set('start_date', filter.start_date);
      if (filter.end_date) sp.set('end_date', filter.end_date);
      if (filter.q && filter.q.trim()) sp.set('q', filter.q.trim());
      const qs = sp.toString();
      return apiRequestWithMeta<ReflectionEntryDTO[]>(`/reflections${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useReflectionDetail(id: string | undefined) {
  return useQuery<ReflectionEntryDTO>({
    queryKey: [...REFLECTIONS_QUERY_KEY, 'detail', id],
    queryFn: () => apiRequest<ReflectionEntryDTO>(`/reflections/${id}`),
    enabled: Boolean(id),
  });
}

export function useCreateReflection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateReflectionPayload) =>
      apiRequest<ReflectionEntryDTO>('/reflections', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTIONS_QUERY_KEY });
    },
  });
}

export function useUpdateReflection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateReflectionPayload }) =>
      apiRequest<ReflectionEntryDTO>(`/reflections/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (updated, vars) => {
      qc.setQueryData([...REFLECTIONS_QUERY_KEY, 'detail', vars.id], updated);
      void qc.invalidateQueries({
        queryKey: REFLECTIONS_QUERY_KEY,
        predicate: (q) => q.queryKey[1] !== 'detail',
      });
    },
  });
}

export function useArchiveReflection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<ReflectionEntryDTO>(`/reflections/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: (updated, vars) => {
      qc.setQueryData([...REFLECTIONS_QUERY_KEY, 'detail', vars.id], updated);
      void qc.invalidateQueries({
        queryKey: REFLECTIONS_QUERY_KEY,
        predicate: (q) => q.queryKey[1] !== 'detail',
      });
    },
  });
}

export function useDeleteReflection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/reflections/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: REFLECTIONS_QUERY_KEY });
    },
  });
}
