import { useQuery } from '@tanstack/react-query';
import { apiRequest } from './client';
import type { CalendarItemDTO } from './calendar';
import type { TaskPriority, TaskStatus } from './tasks';

export interface DashboardStatsDTO {
  active_orgs_count: number;
  incomplete_tasks_count: number;
  active_courses_count: number;
  completed_tasks_count: number;
  total_tracked_tasks: number;
  task_completion_percent: number;
}

export interface WeeklyRhythmDayDTO {
  date: string;
  label: string;
  tasks_completed: number;
  habits_completed: number;
}

export interface CategoryDistributionDTO {
  category_id: string | null;
  category_name: string;
  color_hex: string;
  count: number;
  percent: number;
}

export interface UpcomingDeadlineDTO {
  id: string;
  title: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date: string | null;
  due_at: string | null;
  category_id: string | null;
  category_name: string | null;
  category_color_hex: string | null;
  course_title: string | null;
  org_name: string | null;
}

export interface DashboardSummaryDTO {
  today_date: string;
  timezone: string;
  stats: DashboardStatsDTO;
  weekly_rhythm: WeeklyRhythmDayDTO[];
  category_distribution: CategoryDistributionDTO[];
  today_schedule: CalendarItemDTO[];
  upcoming_deadlines: UpcomingDeadlineDTO[];
}

export const DASHBOARD_QUERY_KEY = ['dashboard', 'summary'] as const;

export function useDashboardSummary() {
  return useQuery<DashboardSummaryDTO>({
    queryKey: DASHBOARD_QUERY_KEY,
    queryFn: () => apiRequest<DashboardSummaryDTO>('/dashboard/summary'),
  });
}
