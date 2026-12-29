import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';

export type DayOfWeek =
  | 'monday'
  | 'tuesday'
  | 'wednesday'
  | 'thursday'
  | 'friday'
  | 'saturday'
  | 'sunday';

export const DAY_OF_WEEK_OPTIONS: { value: DayOfWeek; label: string; short: string }[] = [
  { value: 'monday', label: 'Senin', short: 'Sen' },
  { value: 'tuesday', label: 'Selasa', short: 'Sel' },
  { value: 'wednesday', label: 'Rabu', short: 'Rab' },
  { value: 'thursday', label: 'Kamis', short: 'Kam' },
  { value: 'friday', label: 'Jumat', short: 'Jum' },
  { value: 'saturday', label: 'Sabtu', short: 'Sab' },
  { value: 'sunday', label: 'Minggu', short: 'Min' },
];

export function getDayOfWeekLabel(day: string): string {
  return DAY_OF_WEEK_OPTIONS.find((d) => d.value === day)?.label ?? day;
}

export interface CourseDTO {
  id: string;
  title: string;
  lecturer: string | null;
  day_of_week: DayOfWeek;
  start_time: string;
  end_time: string;
  room: string | null;
  class_code: string | null;
  notes: string | null;
  color_hex: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  active_tasks_count: number;
  upload_count: number;
  question_count: number;
  uts_exam_at: string | null;
  uas_exam_at: string | null;
}

export interface CourseExamDTO {
  id: string;
  course_id: string;
  exam_type: 'uts' | 'uas';
  title: string;
  exam_at: string | null;
  description: string | null;
  created_at: string;
  updated_at: string;
}

export interface CourseDetailDTO extends CourseDTO {
  exams: CourseExamDTO[];
}

export interface CreateCoursePayload {
  title: string;
  lecturer?: string | null;
  day_of_week: DayOfWeek;
  start_time: string;
  end_time: string;
  room?: string | null;
  class_code?: string | null;
  notes?: string | null;
  color_hex?: string | null;
}

export type UpdateCoursePayload = Partial<CreateCoursePayload>;

export interface UpsertExamPayload {
  title: string;
  exam_at?: string | null;
  description?: string | null;
}

export const COURSES_QUERY_KEY = ['courses'] as const;

export function useCourses(includeArchived = false, search = '') {
  return useQuery<CourseDTO[]>({
    queryKey: [...COURSES_QUERY_KEY, { includeArchived, search }],
    queryFn: () => {
      const sp = new URLSearchParams();
      if (includeArchived) sp.set('archived', 'all');
      if (search.trim()) sp.set('search', search.trim());
      const qs = sp.toString();
      return apiRequest<CourseDTO[]>(`/courses${qs ? `?${qs}` : ''}`);
    },
  });
}

export function useCourseDetail(courseId: string | undefined) {
  return useQuery<CourseDetailDTO>({
    queryKey: [...COURSES_QUERY_KEY, 'detail', courseId],
    queryFn: () => apiRequest<CourseDetailDTO>(`/courses/${courseId}`),
    enabled: Boolean(courseId),
  });
}

export function useCreateCourse() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateCoursePayload) =>
      apiRequest<CourseDTO>('/courses', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: COURSES_QUERY_KEY });
    },
  });
}

export function useUpdateCourse() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateCoursePayload }) =>
      apiRequest<CourseDTO>(`/courses/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: COURSES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...COURSES_QUERY_KEY, 'detail', vars.id] });
    },
  });
}

export function useArchiveCourse() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, archived }: { id: string; archived: boolean }) =>
      apiRequest<CourseDTO>(`/courses/${id}/archive`, {
        method: 'PATCH',
        body: JSON.stringify({ archived }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: COURSES_QUERY_KEY });
    },
  });
}

export function useDeleteCourse() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      apiRequest<{ deleted: boolean }>(`/courses/${id}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: COURSES_QUERY_KEY });
    },
  });
}

export function useUpsertCourseExam() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      courseId,
      examType,
      data,
    }: {
      courseId: string;
      examType: 'uts' | 'uas';
      data: UpsertExamPayload;
    }) =>
      apiRequest<CourseExamDTO>(`/courses/${courseId}/exams/${examType}`, {
        method: 'PUT',
        body: JSON.stringify(data),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: COURSES_QUERY_KEY });
      void qc.invalidateQueries({ queryKey: [...COURSES_QUERY_KEY, 'detail', vars.courseId] });
      void qc.invalidateQueries({ queryKey: ['uploads'] });
      void qc.invalidateQueries({ queryKey: ['questions'] });
    },
  });
}

export function useModifyExamLinks() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      examId,
      action,
      upload_ids,
      question_ids,
    }: {
      examId: string;
      courseId: string;
      action: 'link' | 'unlink';
      upload_ids?: string[];
      question_ids?: string[];
    }) =>
      apiRequest<{ exam_id: string }>(`/exams/${examId}/links`, {
        method: action === 'link' ? 'POST' : 'DELETE',
        body: JSON.stringify({
          upload_ids: upload_ids ?? [],
          question_ids: question_ids ?? [],
        }),
      }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: [...COURSES_QUERY_KEY, 'detail', vars.courseId] });
      void qc.invalidateQueries({ queryKey: ['uploads'] });
      void qc.invalidateQueries({ queryKey: ['questions'] });
    },
  });
}
