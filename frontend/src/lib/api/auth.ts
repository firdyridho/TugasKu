import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiRequest, ApiError } from './client';
import type { ThemeMode } from '@/components/common/ThemeProvider';

export interface UserDTO {
  id: string;
  full_name: string;
  email: string;
  student_id: string | null;
  major: string | null;
  cohort_year: number | null;
  created_at: string;
}

export interface UserPreferencesDTO {
  timezone: string;
  theme: ThemeMode;
  week_start: 'monday' | 'sunday';
  show_academic_space: boolean;
  show_org_space: boolean;
  updated_at: string;
}

export interface AuthPayload {
  user: UserDTO;
  preferences: UserPreferencesDTO;
}

export interface RegisterPayload {
  full_name: string;
  email: string;
  password: string;
  student_id?: string | null;
  major?: string | null;
  cohort_year?: number | null;
  remember_me: boolean;
}

export interface LoginPayload {
  email: string;
  password: string;
  remember_me: boolean;
}

export const AUTH_QUERY_KEY = ['auth', 'me'] as const;

export function useAuthMe() {
  return useQuery<AuthPayload | null>({
    queryKey: AUTH_QUERY_KEY,
    queryFn: async () => {
      try {
        return await apiRequest<AuthPayload>('/auth/me');
      } catch (err) {
        if (err instanceof ApiError && err.status === 401) {
          return null;
        }
        throw err;
      }
    },
    retry: false,
    staleTime: 60_000,
  });
}

export function useLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: LoginPayload) =>
      apiRequest<AuthPayload>('/auth/login', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: (data) => {
      queryClient.setQueryData(AUTH_QUERY_KEY, data);
    },
  });
}

export function useDemoLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () =>
      apiRequest<AuthPayload>('/auth/demo', {
        method: 'POST',
      }),
    onSuccess: (data) => {
      queryClient.setQueryData(AUTH_QUERY_KEY, data);
    },
  });
}

export function useRegister() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: RegisterPayload) =>
      apiRequest<AuthPayload>('/auth/register', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: (data) => {
      queryClient.setQueryData(AUTH_QUERY_KEY, data);
    },
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () =>
      apiRequest<{ status: string }>('/auth/logout', {
        method: 'POST',
      }),
    onSuccess: () => {
      queryClient.setQueryData(AUTH_QUERY_KEY, null);
      queryClient.clear();
    },
  });
}
