import { useSearchParams } from 'react-router-dom';
import { CalendarRange, CheckSquare, Flame, Target } from 'lucide-react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { GoalsPage } from '@/features/goals/GoalsPage';
import { HabitsPage } from '@/features/habits/HabitsPage';
import { MonthlyPlanPage } from '@/features/monthly/MonthlyPlanPage';
import { TasksPage } from '@/features/tasks/TasksPage';

type PlannerTab = 'tasks' | 'habits' | 'goals' | 'monthly';

export function PlannerPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const rawTab = searchParams.get('tab');
  const activeTab: PlannerTab =
    rawTab === 'habits' || rawTab === 'goals' || rawTab === 'monthly'
      ? rawTab
      : 'tasks';

  const handleTabChange = (val: string) => {
    setSearchParams({ tab: val }, { replace: true });
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl text-ink">Planner Terpadu</h1>
        <p className="mt-1 text-sm text-ink-secondary">
          Kelola eksekusi harian, kebiasaan konsisten, tujuan jangka panjang, dan rencana bulanan dari satu ruang kerja.
        </p>
      </div>

      <Tabs value={activeTab} onValueChange={handleTabChange} className="space-y-6">
        <TabsList className="no-scrollbar flex w-full justify-start overflow-x-auto sm:grid sm:max-w-xl sm:grid-cols-4">
          <TabsTrigger value="tasks" className="shrink-0 gap-1.5">
            <CheckSquare className="h-4 w-4 shrink-0" strokeWidth={1.75} />
            <span>Tasks</span>
          </TabsTrigger>
          <TabsTrigger value="habits" className="shrink-0 gap-1.5">
            <Flame className="h-4 w-4 shrink-0" strokeWidth={1.75} />
            <span>Habits</span>
          </TabsTrigger>
          <TabsTrigger value="goals" className="shrink-0 gap-1.5">
            <Target className="h-4 w-4 shrink-0" strokeWidth={1.75} />
            <span>Goals</span>
          </TabsTrigger>
          <TabsTrigger value="monthly" className="shrink-0 gap-1.5">
            <CalendarRange className="h-4 w-4 shrink-0" strokeWidth={1.75} />
            <span className="sm:hidden">Bulanan</span>
            <span className="hidden sm:inline">Monthly Plan</span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="tasks">
          <TasksPage embedded />
        </TabsContent>

        <TabsContent value="habits">
          <HabitsPage embedded />
        </TabsContent>

        <TabsContent value="goals">
          <GoalsPage embedded />
        </TabsContent>

        <TabsContent value="monthly">
          <MonthlyPlanPage embedded />
        </TabsContent>
      </Tabs>
    </div>
  );
}
