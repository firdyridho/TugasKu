import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';

export interface CategoryDTO {
  id: string;
  name: string;
  slug: string | null;
  color_hex: string;
  is_default: boolean;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateCategoryInput {
  name: string;
  color_hex: string;
}

export interface UpdateCategoryInput {
  id: string;
  name: string;
  color_hex: string;
}

export const CATEGORY_COLOR_PRESETS = [
  { label: 'Kuliah (Lavender)', hex: '#7773A3' },
  { label: 'Organisasi (Teal)', hex: '#51847C' },
  { label: 'Personal (Sage)', hex: '#738C78' },
  { label: 'Self-Dev (Gold)', hex: '#A9824C' },
  { label: 'Spiritual (Berry)', hex: '#94576D' },
  { label: 'Burgundy', hex: '#5B2633' },
] as const;

export const SPIRITUAL_CATEGORY_PRESET = {
  name: 'Spiritual',
  color_hex: '#94576D',
} as const;

export const CATEGORIES_QUERY_KEY = ['categories'] as const;

export function useCategories(includeArchived = false) {
  return useQuery<CategoryDTO[]>({
    queryKey: [...CATEGORIES_QUERY_KEY, { includeArchived }],
    queryFn: () =>
      apiRequest<CategoryDTO[]>(
        `/categories${includeArchived ? '?archived=true' : ''}`,
      ),
    staleTime: 60_000,
  });
}

export function useCreateCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateCategoryInput) =>
      apiRequest<CategoryDTO>('/categories', {
        method: 'POST',
        body: JSON.stringify(input),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CATEGORIES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
    },
  });
}

export function useUpdateCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, ...body }: UpdateCategoryInput) =>
      apiRequest<CategoryDTO>(`/categories/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(body),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CATEGORIES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
    },
  });
}

export function useArchiveCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<CategoryDTO>(`/categories/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CATEGORIES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
    },
  });
}

export function useDeleteCategory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/categories/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: CATEGORIES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['tasks'] });
    },
  });
}
