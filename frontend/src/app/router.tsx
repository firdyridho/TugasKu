import { Navigate, Outlet, createBrowserRouter } from 'react-router-dom';
import { useAuthMe } from '@/lib/api/auth';
import { Skeleton } from '@/components/ui/skeleton';
import { AppShell } from '@/app/AppShell';
import { LandingPage } from '@/features/public/LandingPage';
import { StatusPage } from '@/features/public/StatusPage';
import { ChangelogPage } from '@/features/public/ChangelogPage';
import { PrivacyPage } from '@/features/public/PrivacyPage';
import { AuthPage } from '@/features/auth/AuthPage';
import { SettingsPage } from '@/features/settings/SettingsPage';
import { DashboardPage } from '@/features/dashboard/DashboardPage';
import { AppHubPage } from '@/features/hub/AppHubPage';
import { CalendarPage } from '@/features/calendar/CalendarPage';
import { CalendarDailyDetailPage } from '@/features/calendar/CalendarDailyDetailPage';
import { ExportPage } from '@/features/export/ExportPage';
import { TasksPage } from '@/features/tasks/TasksPage';
import { TaskDetailPage } from '@/features/tasks/TaskDetailPage';
import { PlannerPage } from '@/features/tasks/PlannerPage';
import { CoursesPage } from '@/features/courses/CoursesPage';
import { CourseDetailPage } from '@/features/courses/CourseDetailPage';
import { OrganisationsPage } from '@/features/organisations/OrganisationsPage';
import { OrganisationDetailPage } from '@/features/organisations/OrganisationDetailPage';
import { MaterialDetailPage } from '@/features/materials/MaterialDetailPage';
import { HabitsPage } from '@/features/habits/HabitsPage';
import { RoutinesPage } from '@/features/routines/RoutinesPage';
import { GoalsPage } from '@/features/goals/GoalsPage';
import { GoalDetailPage } from '@/features/goals/GoalDetailPage';
import { MonthlyPlanPage } from '@/features/monthly/MonthlyPlanPage';
import { ReflectionsPage } from '@/features/growth/ReflectionsPage';
import { ReflectionEditorPage } from '@/features/growth/ReflectionEditorPage';
import { NotesPage } from '@/features/growth/NotesPage';
import { NoteEditorPage } from '@/features/growth/NoteEditorPage';

function AuthLoadingScreen() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-canvas p-6">
      <div className="w-full max-w-sm space-y-3">
        <Skeleton className="h-8 w-32" />
        <Skeleton className="h-24 w-full" />
      </div>
    </div>
  );
}

function ProtectedRoute() {
  const { data, isLoading } = useAuthMe();
  if (isLoading) return <AuthLoadingScreen />;
  if (!data?.user) return <Navigate to="/auth" replace />;
  return <Outlet />;
}

function PublicOnlyRoute() {
  const { data, isLoading } = useAuthMe();
  if (isLoading) return <AuthLoadingScreen />;
  if (data?.user) return <Navigate to="/dashboard" replace />;
  return <Outlet />;
}

export const router = createBrowserRouter([
  { path: '/', element: <LandingPage /> },
  { path: '/status', element: <StatusPage /> },
  { path: '/changelog', element: <ChangelogPage /> },
  { path: '/privacy', element: <PrivacyPage /> },
  {
    element: <PublicOnlyRoute />,
    children: [
      { path: '/auth', element: <AuthPage /> },
      { path: '/login', element: <AuthPage /> },
      { path: '/register', element: <Navigate to="/auth?mode=register" replace /> },
    ],
  },
  {
    element: <ProtectedRoute />,
    children: [
      {
        element: <AppShell />,
        children: [
          { path: '/dashboard', element: <DashboardPage /> },
          { path: '/hub', element: <AppHubPage /> },
          { path: '/calendar', element: <CalendarPage /> },
          { path: '/calendar/category/:categoryId', element: <CalendarPage /> },
          { path: '/calendar/day/:date', element: <CalendarDailyDetailPage /> },
          { path: '/tasks', element: <TasksPage /> },
          { path: '/tasks/:id', element: <TaskDetailPage /> },
          { path: '/planner', element: <PlannerPage /> },
          { path: '/courses', element: <CoursesPage /> },
          { path: '/courses/:id', element: <CourseDetailPage /> },
          { path: '/organisations', element: <OrganisationsPage /> },
          { path: '/organisations/:id', element: <OrganisationDetailPage /> },
          { path: '/materials/:id', element: <MaterialDetailPage /> },
          { path: '/habits', element: <HabitsPage /> },
          { path: '/routines', element: <RoutinesPage /> },
          { path: '/goals', element: <GoalsPage /> },
          { path: '/goals/:id', element: <GoalDetailPage /> },
          { path: '/monthly', element: <MonthlyPlanPage /> },
          { path: '/monthly/:year/:month', element: <MonthlyPlanPage /> },
          { path: '/growth/reflections', element: <ReflectionsPage /> },
          { path: '/growth/reflections/:id', element: <ReflectionEditorPage /> },
          { path: '/growth/notes', element: <NotesPage /> },
          { path: '/growth/notes/:id', element: <NoteEditorPage /> },
          { path: '/export', element: <ExportPage /> },
          { path: '/settings', element: <SettingsPage /> },
        ],
      },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
]);
