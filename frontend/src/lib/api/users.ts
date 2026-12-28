import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiRequest } from './client';
import { AUTH_QUERY_KEY, type AuthPayload, type UserDTO, type UserPreferencesDTO } from './auth';

export interface UpdateProfilePayload {
  full_name: string;
  student_id?: string | null;
  major?: string | null;
  cohort_year?: number | null;
}

export interface ChangePasswordPayload {
  old_password: string;
  new_password: string;
  confirm_password: string;
}

export interface UpdatePreferencesPayload {
  timezone: string;
  theme: 'light' | 'dark' | 'system';
  week_start: 'monday' | 'sunday';
  show_academic_space: boolean;
  show_org_space: boolean;
}

export function useUpdateProfile() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpdateProfilePayload) =>
      apiRequest<{ user: UserDTO }>('/users/profile', {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }),
    onSuccess: (res) => {
      queryClient.setQueryData<AuthPayload | null>(AUTH_QUERY_KEY, (prev) =>
        prev ? { ...prev, user: res.user } : prev,
      );
    },
  });
}

export function useChangePassword() {
  return useMutation({
    mutationFn: (payload: ChangePasswordPayload) =>
      apiRequest<{ status: string }>('/users/password', {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }),
  });
}

export function useUpdatePreferences() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpdatePreferencesPayload) =>
      apiRequest<{ preferences: UserPreferencesDTO }>('/users/preferences', {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }),
    onSuccess: (res) => {
      queryClient.setQueryData<AuthPayload | null>(AUTH_QUERY_KEY, (prev) =>
        prev ? { ...prev, preferences: res.preferences } : prev,
      );
    },
  });
}
