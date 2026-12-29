import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  apiRequest,
  apiRequestWithMeta,
  getApiBaseUrl,
  uploadWithProgress,
  type ApiMeta,
} from './client';
import { TASKS_QUERY_KEY } from './tasks';

export type UploadType = 'material' | 'submission' | 'resource' | 'other';
export type UploadScope = 'all' | 'task_linked' | 'general' | 'uts' | 'uas';

export interface ExtraLinkDTO {
  label: string;
  url: string;
}

export interface UploadDTO {
  id: string;
  course_id: string | null;
  course_title: string | null;
  org_id: string | null;
  org_name: string | null;
  task_id: string | null;
  task_title: string | null;
  exam_id: string | null;
  exam_type: 'uts' | 'uas' | null;
  exam_title: string | null;
  upload_type: UploadType;
  title: string;
  original_filename: string | null;
  has_file: boolean;
  link_url: string | null;
  platform_label: string | null;
  notes: string | null;
  extra_links: ExtraLinkDTO[];
  file_size: number;
  mime_type: string | null;
  created_at: string;
  updated_at: string;
}

export interface ListUploadsParams {
  page?: number;
  per_page?: number;
  course_id?: string;
  org_id?: string;
  task_id?: string;
  exam_id?: string;
  scope?: UploadScope;
  search?: string;
}

export interface CreateUploadPayload {
  course_id?: string | null;
  org_id?: string | null;
  task_id?: string | null;
  exam_id?: string | null;
  upload_type?: UploadType;
  title: string;
  link_url?: string | null;
  notes?: string | null;
  extra_links?: ExtraLinkDTO[];
  file?: File | null;
}

export interface UpdateUploadPayload {
  title?: string;
  upload_type?: UploadType;
  link_url?: string | null;
  notes?: string | null;
  extra_links?: ExtraLinkDTO[];
  task_id?: string | null;
  exam_id?: string | null;
}

export const UPLOADS_QUERY_KEY = ['uploads'] as const;

export function getUploadStreamUrl(
  uploadId: string,
  disposition: 'inline' | 'attachment' = 'inline',
): string {
  return `${getApiBaseUrl()}/uploads/${uploadId}/stream?disposition=${disposition}`;
}

export function detectClientPlatformLabel(rawUrl: string): string | null {
  try {
    const parsed = new URL(rawUrl.trim());
    const host = parsed.hostname.replace(/^www\./, '').toLowerCase();
    const path = parsed.pathname.toLowerCase();
    if (host === 'youtu.be' || host.includes('youtube.com')) return 'Video YouTube';
    if (host.includes('drive.google.com')) return 'Google Drive';
    if (host.includes('loom.com')) return 'Video Loom';
    if (host.includes('docs.google.com')) {
      if (path.includes('/presentation')) return 'Google Slides';
      if (path.includes('/spreadsheets')) return 'Google Sheets';
      return 'Google Docs';
    }
    if (host.includes('canva.com')) return 'Proyek Canva';
    if (host.includes('figma.com')) return 'Desain Figma';
    if (host.includes('github.com')) return 'Repositori GitHub';
    return host ? `Link ${host}` : null;
  } catch {
    return null;
  }
}

export function extractYouTubeVideoId(rawUrl: string | null | undefined): string | null {
  if (!rawUrl) return null;
  try {
    const parsed = new URL(rawUrl);
    const host = parsed.hostname.replace(/^www\./, '').toLowerCase();
    if (host === 'youtu.be') {
      const id = parsed.pathname.replace('/', '').trim();
      return id || null;
    }
    if (host.includes('youtube.com')) {
      const v = parsed.searchParams.get('v');
      if (v) return v;
      if (parsed.pathname.startsWith('/embed/')) {
        return parsed.pathname.replace('/embed/', '').split('/')[0] || null;
      }
      if (parsed.pathname.startsWith('/shorts/')) {
        return parsed.pathname.replace('/shorts/', '').split('/')[0] || null;
      }
    }
    return null;
  } catch {
    return null;
  }
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function buildUploadsQuery(params: ListUploadsParams): string {
  const sp = new URLSearchParams();
  if (params.page) sp.set('page', String(params.page));
  if (params.per_page) sp.set('per_page', String(params.per_page));
  if (params.course_id) sp.set('course_id', params.course_id);
  if (params.org_id) sp.set('org_id', params.org_id);
  if (params.task_id) sp.set('task_id', params.task_id);
  if (params.exam_id) sp.set('exam_id', params.exam_id);
  if (params.scope && params.scope !== 'all') sp.set('scope', params.scope);
  if (params.search?.trim()) sp.set('search', params.search.trim());
  const qs = sp.toString();
  return `/uploads${qs ? `?${qs}` : ''}`;
}

export function useUploads(params: ListUploadsParams = {}, enabled = true) {
  return useQuery<{ data: UploadDTO[]; meta: ApiMeta }>({
    queryKey: [...UPLOADS_QUERY_KEY, 'list', params],
    queryFn: () => apiRequestWithMeta<UploadDTO[]>(buildUploadsQuery(params)),
    enabled,
  });
}

export function useUploadDetail(uploadId: string | undefined) {
  return useQuery<UploadDTO>({
    queryKey: [...UPLOADS_QUERY_KEY, 'detail', uploadId],
    queryFn: () => apiRequest<UploadDTO>(`/uploads/${uploadId}`),
    enabled: Boolean(uploadId),
  });
}

export function useCreateUpload() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({
      payload,
      onProgress,
      signal,
    }: {
      payload: CreateUploadPayload;
      onProgress?: (percent: number) => void;
      signal?: AbortSignal;
    }) => {
      if (payload.file) {
        const fd = new FormData();
        if (payload.course_id) fd.append('course_id', payload.course_id);
        if (payload.org_id) fd.append('org_id', payload.org_id);
        if (payload.task_id) fd.append('task_id', payload.task_id);
        if (payload.exam_id) fd.append('exam_id', payload.exam_id);
        if (payload.upload_type) fd.append('upload_type', payload.upload_type);
        fd.append('title', payload.title);
        if (payload.link_url) fd.append('link_url', payload.link_url);
        if (payload.notes) fd.append('notes', payload.notes);
        if (payload.extra_links && payload.extra_links.length > 0) {
          fd.append('extra_links', JSON.stringify(payload.extra_links));
        }
        fd.append('file', payload.file);
        return uploadWithProgress<UploadDTO>('/uploads', 'POST', fd, onProgress, signal);
      }
      return apiRequest<UploadDTO>('/uploads', {
        method: 'POST',
        body: JSON.stringify(payload),
        signal,
      });
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: UPLOADS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
    },
  });
}

export function useUpdateUpload() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateUploadPayload }) =>
      apiRequest<UploadDTO>(`/uploads/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: UPLOADS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...UPLOADS_QUERY_KEY, 'detail', vars.id] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useLinkUploadToTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, task_id }: { id: string; task_id: string | null }) =>
      apiRequest<UploadDTO>(`/uploads/${id}/link-task`, {
        method: 'POST',
        body: JSON.stringify({ task_id }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: UPLOADS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...UPLOADS_QUERY_KEY, 'detail', vars.id] });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useDeleteUpload() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/uploads/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: UPLOADS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
    },
  });
}
