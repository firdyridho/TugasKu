import { Link } from 'react-router-dom';
import { CalendarRange, CheckSquare, Flame, SlidersHorizontal, Target } from 'lucide-react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { TasksPage } from '@/features/tasks/TasksPage';

export function PlannerPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <h1 className="font-display text-3xl text-ink md:text-4xl">Planner Terpadu</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Ruang kerja harian untuk merencanakan tugas, kebiasaan, dan target semester Anda.
          </p>
        </div>
        <Button asChild variant="outline" size="sm">
          <Link to="/settings?tab=categories">
            <SlidersHorizontal className="h-4 w-4" strokeWidth={1.75} />
            <span>Kelola Kategori</span>
          </Link>
        </Button>
      </div>

      <Tabs defaultValue="tasks" className="space-y-6">
        <TabsList>
          <TabsTrigger value="tasks" className="gap-2">
            <CheckSquare className="h-4 w-4" strokeWidth={1.75} />
            <span>Tasks</span>
          </TabsTrigger>
          <TabsTrigger value="habits" className="gap-2">
            <Flame className="h-4 w-4" strokeWidth={1.75} />
            <span>Habits</span>
          </TabsTrigger>
          <TabsTrigger value="goals" className="gap-2">
            <Target className="h-4 w-4" strokeWidth={1.75} />
            <span>Goals</span>
          </TabsTrigger>
          <TabsTrigger value="monthly" className="gap-2">
            <CalendarRange className="h-4 w-4" strokeWidth={1.75} />
            <span>Monthly Plan</span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="tasks">
          <TasksPage embedded />
        </TabsContent>

        <TabsContent value="habits">
          <Card>
            <CardHeader>
              <CardTitle>Habit Tracker</CardTitle>
              <CardDescription>
                Pelacak kebiasaan Binary & Measurable beserta mode Rest/Skip Day akan tersedia pada
                Sprint 4.
              </CardDescription>
            </CardHeader>
            <CardContent className="text-xs font-mono tabular-nums text-ink-secondary">
              Terjadwal: Sprint 4 (004_habits_goals_monthly.sql)
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="goals">
          <Card>
            <CardHeader>
              <CardTitle>Goals Workspace</CardTitle>
              <CardDescription>
                Target jangka pendek dan panjang hingga 2 tingkat (Milestone, Numerik, Manual) akan
                tersedia pada Sprint 4.
              </CardDescription>
            </CardHeader>
            <CardContent className="text-xs font-mono tabular-nums text-ink-secondary">
              Terjadwal: Sprint 4 (004_habits_goals_monthly.sql)
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="monthly">
          <Card>
            <CardHeader>
              <CardTitle>Monthly Planning</CardTitle>
              <CardDescription>
                Perencanaan bulanan, checklist tertaut tugas, dan fitur Carry Forward antar bulan
                akan tersedia pada Sprint 4.
              </CardDescription>
            </CardHeader>
            <CardContent className="text-xs font-mono tabular-nums text-ink-secondary">
              Terjadwal: Sprint 4 (004_habits_goals_monthly.sql)
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
