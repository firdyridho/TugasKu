import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest, apiRequestWithMeta, type ApiMeta } from './client';

export type NoteBlockType =
  | 'heading'
  | 'paragraph'
  | 'bullet_list'
  | 'numbered_list'
  | 'checklist'
  | 'quote'
  | 'code'
  | 'divider';

export interface NoteBlock {
  id: string;
  type: NoteBlockType;
  content: string;
  checked?: boolean;
  language?: string;
}

export interface NoteDTO {
  id: string;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  title: string;
  content_blocks: NoteBlock[];
  is_pinned: boolean;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface NotesFilter {
  page?: number;
  per_page?: number;
  archived?: 'active' | 'archived' | 'all';
  category_id?: string;
  pinned?: 'true' | 'false' | 'all';
  q?: string;
}

export interface CreateNotePayload {
  title: string;
  category_id?: string | null;
  content_blocks?: NoteBlock[];
  is_pinned?: boolean;
}

export interface UpdateNotePayload {
  title?: string;
  category_id?: string | null;
  content_blocks?: NoteBlock[];
  is_pinned?: boolean;
}

export const NOTES_QUERY_KEY = ['personal-notes'] as const;

export function useNotes(filter: NotesFilter = {}) {
  return useQuery<{ data: NoteDTO[]; meta: ApiMeta }>({
    queryKey: [...NOTES_QUERY_KEY, filter],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (filter.page && filter.page > 1) sp.set('page', String(filter.page));
      if (filter.per_page) sp.set('per_page', String(filter.per_page));
      if (filter.archived === 'archived') sp.set('archived', 'true');
      else if (filter.archived === 'all') sp.set('archived', 'all');
      if (filter.category_id && filter.category_id !== 'all') {
        sp.set('category_id', filter.category_id);
      }
      if (filter.pinned && filter.pinned !== 'all') {
        sp.set('pinned', filter.pinned);
      }
      if (filter.q && filter.q.trim()) {
        sp.set('q', filter.q.trim());
      }
      const qs = sp.toString();
      return apiRequestWithMeta<NoteDTO[]>(`/notes${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useNoteDetail(id: string | undefined) {
  return useQuery<NoteDTO>({
    queryKey: [...NOTES_QUERY_KEY, 'detail', id],
    queryFn: () => apiRequest<NoteDTO>(`/notes/${id}`),
    enabled: Boolean(id),
  });
}

export function useCreateNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateNotePayload) =>
      apiRequest<NoteDTO>('/notes', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: NOTES_QUERY_KEY });
    },
  });
}

export function useUpdateNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateNotePayload }) =>
      apiRequest<NoteDTO>(`/notes/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (updated, vars) => {
      qc.setQueryData([...NOTES_QUERY_KEY, 'detail', vars.id], updated);
      void qc.invalidateQueries({
        queryKey: NOTES_QUERY_KEY,
        predicate: (q) => q.queryKey[1] !== 'detail',
      });
    },
  });
}

export function useArchiveNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<NoteDTO>(`/notes/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: (updated, vars) => {
      qc.setQueryData([...NOTES_QUERY_KEY, 'detail', vars.id], updated);
      void qc.invalidateQueries({
        queryKey: NOTES_QUERY_KEY,
        predicate: (q) => q.queryKey[1] !== 'detail',
      });
    },
  });
}

export function useDeleteNote() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ status: string }>(`/notes/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: NOTES_QUERY_KEY });
    },
  });
}
