import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  apiRequest,
  apiRequestWithMeta,
  getApiBaseUrl,
  uploadWithProgress,
  type ApiMeta,
} from './client';
import { TASKS_QUERY_KEY } from './tasks';

export type QuestionDifficulty = 'easy' | 'medium' | 'hard';
export type QuestionScope = 'all' | 'task_linked' | 'self_practice' | 'uts' | 'uas';

export interface StudyQuestionDTO {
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
  title: string;
  question_text: string | null;
  has_question_file: boolean;
  question_file_name: string | null;
  question_link: string | null;
  question_link_label: string | null;
  answer_text: string | null;
  has_answer_file: boolean;
  answer_file_name: string | null;
  answer_link: string | null;
  answer_link_label: string | null;
  notes: string | null;
  source_ref: string | null;
  difficulty: QuestionDifficulty;
  created_at: string;
  updated_at: string;
}

export interface ListQuestionsParams {
  page?: number;
  per_page?: number;
  course_id?: string;
  org_id?: string;
  task_id?: string;
  exam_id?: string;
  scope?: QuestionScope;
  difficulty?: QuestionDifficulty | 'all';
  search?: string;
}

export interface SaveQuestionPayload {
  course_id?: string | null;
  org_id?: string | null;
  task_id?: string | null;
  exam_id?: string | null;
  title: string;
  question_text?: string | null;
  question_link?: string | null;
  answer_text?: string | null;
  answer_link?: string | null;
  notes?: string | null;
  source_ref?: string | null;
  difficulty?: QuestionDifficulty;
  question_file?: File | null;
  answer_file?: File | null;
  remove_question_file?: boolean;
  remove_answer_file?: boolean;
}

export const QUESTIONS_QUERY_KEY = ['questions'] as const;

export function getQuestionFileStreamUrl(
  questionId: string,
  side: 'question' | 'answer',
  disposition: 'inline' | 'attachment' = 'inline',
): string {
  return `${getApiBaseUrl()}/questions/${questionId}/files/${side}/stream?disposition=${disposition}`;
}

function buildQuestionsQuery(params: ListQuestionsParams): string {
  const sp = new URLSearchParams();
  if (params.page) sp.set('page', String(params.page));
  if (params.per_page) sp.set('per_page', String(params.per_page));
  if (params.course_id) sp.set('course_id', params.course_id);
  if (params.org_id) sp.set('org_id', params.org_id);
  if (params.task_id) sp.set('task_id', params.task_id);
  if (params.exam_id) sp.set('exam_id', params.exam_id);
  if (params.scope && params.scope !== 'all') sp.set('scope', params.scope);
  if (params.difficulty && params.difficulty !== 'all') sp.set('difficulty', params.difficulty);
  if (params.search?.trim()) sp.set('search', params.search.trim());
  const qs = sp.toString();
  return `/questions${qs ? `?${qs}` : ''}`;
}

export function useQuestions(params: ListQuestionsParams = {}, enabled = true) {
  return useQuery<{ data: StudyQuestionDTO[]; meta: ApiMeta }>({
    queryKey: [...QUESTIONS_QUERY_KEY, 'list', params],
    queryFn: () => apiRequestWithMeta<StudyQuestionDTO[]>(buildQuestionsQuery(params)),
    enabled,
  });
}

function buildQuestionFormData(payload: SaveQuestionPayload, isUpdate: boolean): FormData {
  const fd = new FormData();
  if (!isUpdate) {
    if (payload.course_id) fd.append('course_id', payload.course_id);
    if (payload.org_id) fd.append('org_id', payload.org_id);
  }
  if (payload.task_id !== undefined) fd.append('task_id', payload.task_id ?? '');
  if (payload.exam_id !== undefined) fd.append('exam_id', payload.exam_id ?? '');
  fd.append('title', payload.title);
  if (payload.question_text !== undefined) fd.append('question_text', payload.question_text ?? '');
  if (payload.question_link !== undefined) fd.append('question_link', payload.question_link ?? '');
  if (payload.answer_text !== undefined) fd.append('answer_text', payload.answer_text ?? '');
  if (payload.answer_link !== undefined) fd.append('answer_link', payload.answer_link ?? '');
  if (payload.notes !== undefined) fd.append('notes', payload.notes ?? '');
  if (payload.source_ref !== undefined) fd.append('source_ref', payload.source_ref ?? '');
  if (payload.difficulty) fd.append('difficulty', payload.difficulty);
  if (payload.remove_question_file) fd.append('remove_question_file', 'true');
  if (payload.remove_answer_file) fd.append('remove_answer_file', 'true');
  if (payload.question_file) fd.append('question_file', payload.question_file);
  if (payload.answer_file) fd.append('answer_file', payload.answer_file);
  return fd;
}

export function useCreateQuestion() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({
      payload,
      onProgress,
      signal,
    }: {
      payload: SaveQuestionPayload;
      onProgress?: (percent: number) => void;
      signal?: AbortSignal;
    }) => {
      if (payload.question_file || payload.answer_file) {
        const fd = buildQuestionFormData(payload, false);
        return uploadWithProgress<StudyQuestionDTO>('/questions', 'POST', fd, onProgress, signal);
      }
      return apiRequest<StudyQuestionDTO>('/questions', {
        method: 'POST',
        body: JSON.stringify(payload),
        signal,
      });
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: QUESTIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
    },
  });
}

export function useUpdateQuestion() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({
      id,
      payload,
      onProgress,
      signal,
    }: {
      id: string;
      payload: SaveQuestionPayload;
      onProgress?: (percent: number) => void;
      signal?: AbortSignal;
    }) => {
      if (payload.question_file || payload.answer_file || payload.remove_question_file || payload.remove_answer_file) {
        const fd = buildQuestionFormData(payload, true);
        return uploadWithProgress<StudyQuestionDTO>(`/questions/${id}`, 'PATCH', fd, onProgress, signal);
      }
      return apiRequest<StudyQuestionDTO>(`/questions/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(payload),
        signal,
      });
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: QUESTIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useLinkQuestionToTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, task_id }: { id: string; task_id: string | null }) =>
      apiRequest<StudyQuestionDTO>(`/questions/${id}/link-task`, {
        method: 'POST',
        body: JSON.stringify({ task_id }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: QUESTIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
    },
  });
}

export function useDeleteQuestion() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/questions/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: QUESTIONS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: TASKS_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: ['courses'] });
    },
  });
}
