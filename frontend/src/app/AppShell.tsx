import * as React from 'react';
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom';
import {
  BookOpen,
  Calendar,
  CalendarClock,
  CalendarRange,
  CheckSquare,
  Compass,
  Download,
  Flame,
  HelpCircle,
  Inbox,
  LayoutDashboard,
  LayoutGrid,
  LogOut,
  Plus,
  Settings,
  Target,
  Users,
} from 'lucide-react';
import { toast } from 'sonner';
import { BrandLogo } from '@/components/common/BrandLogo';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Button } from '@/components/ui/button';
import { PlerivaAiWidget } from '@/features/ai/PlerivaAiWidget';
import { QuickAddDialog } from '@/features/tasks/QuickAddDialog';
import { InboxDrawer } from '@/features/tasks/InboxDrawer';
import { SpotlightTourProvider, useSpotlightTour } from '@/features/tour/SpotlightTourModal';
import { useAuthMe, useLogout } from '@/lib/api/auth';
import { useInboxCount } from '@/lib/api/tasks';
import { useUpdatePreferences } from '@/lib/api/users';
import type { ThemeMode } from '@/components/common/ThemeProvider';

export function AppShell() {
  return (
    <SpotlightTourProvider>
      <AppShellInner />
    </SpotlightTourProvider>
  );
}

function AppShellInner() {
  const { openTour } = useSpotlightTour();
  const { data } = useAuthMe();
  const { data: inboxData } = useInboxCount();
  const logout = useLogout();
  const updatePrefs = useUpdatePreferences();
  const navigate = useNavigate();

  const [logoutOpen, setLogoutOpen] = React.useState(false);
  const [quickAddOpen, setQuickAddOpen] = React.useState(false);
  const [quickAddDefaultMode, setQuickAddDefaultMode] = React.useState<'inbox' | 'todo'>('inbox');
  const [inboxOpen, setInboxOpen] = React.useState(false);

  const user = data?.user;
  const prefs = data?.preferences;
  const initial = (user?.full_name?.[0] ?? 'P').toUpperCase();
  const inboxCount = inboxData?.count ?? 0;

  const openQuickAdd = (mode: 'inbox' | 'todo' = 'inbox') => {
    setQuickAddDefaultMode(mode);
    setQuickAddOpen(true);
  };

  const handleThemePersist = (mode: ThemeMode) => {
    if (!prefs) return;
    updatePrefs.mutate({
      timezone: prefs.timezone,
      theme: mode,
      week_start: prefs.week_start,
      show_academic_space: prefs.show_academic_space,
      show_org_space: prefs.show_org_space,
    });
  };

  const handleLogout = async () => {
    try {
      await logout.mutateAsync();
      setLogoutOpen(false);
      toast.success('Sesi Anda telah ditutup dengan aman.');
      navigate('/auth', { replace: true });
    } catch {
      toast.error('Gagal menutup sesi. Silakan coba lagi.');
    }
  };

  const todayFormatted = new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(new Date());

  return (
    <div className="flex min-h-screen bg-canvas text-ink">
      {/* Desktop Sidebar */}
      <aside className="hidden w-64 shrink-0 flex-col justify-between border-r border-subtle bg-surface p-5 md:flex">
        <div className="space-y-6">
          <div className="px-2">
            <BrandLogo to="/dashboard" sizeClass="text-2xl" />
          </div>

          <nav aria-label="Menu utama" className="space-y-1">
            <NavLink
              to="/dashboard"
              data-tour="nav-dashboard"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <LayoutDashboard className="h-4 w-4" strokeWidth={1.75} />
              <span>Dashboard</span>
            </NavLink>

            <NavLink
              to="/tasks"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <CheckSquare className="h-4 w-4" strokeWidth={1.75} />
              <span>Tasks</span>
            </NavLink>

            <NavLink
              to="/planner"
              data-tour="nav-planner"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Compass className="h-4 w-4" strokeWidth={1.75} />
              <span>Planner</span>
            </NavLink>

            <NavLink
              to="/habits"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Flame className="h-4 w-4" strokeWidth={1.75} />
              <span>Habits</span>
            </NavLink>

            <NavLink
              to="/routines"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <CalendarClock className="h-4 w-4" strokeWidth={1.75} />
              <span>Rutinitas</span>
            </NavLink>

            <NavLink
              to="/goals"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Target className="h-4 w-4" strokeWidth={1.75} />
              <span>Goals</span>
            </NavLink>

            <NavLink
              to="/monthly"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <CalendarRange className="h-4 w-4" strokeWidth={1.75} />
              <span>Bulanan</span>
            </NavLink>

            {prefs?.show_academic_space !== false && (
              <NavLink
                to="/courses"
                data-tour="nav-courses"
                className={({ isActive }) =>
                  `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                    isActive
                      ? 'bg-burgundy text-[#FFFDF9]'
                      : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                  }`
                }
              >
                <BookOpen className="h-4 w-4" strokeWidth={1.75} />
                <span>Kuliah</span>
              </NavLink>
            )}

            {prefs?.show_org_space !== false && (
              <NavLink
                to="/organisations"
                className={({ isActive }) =>
                  `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                    isActive
                      ? 'bg-burgundy text-[#FFFDF9]'
                      : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                  }`
                }
              >
                <Users className="h-4 w-4" strokeWidth={1.75} />
                <span>Organisasi</span>
              </NavLink>
            )}

            <NavLink
              to="/calendar"
              data-tour="nav-calendar"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Calendar className="h-4 w-4" strokeWidth={1.75} />
              <span>Kalender</span>
            </NavLink>

            <div className="my-3 border-t border-subtle" />

            <NavLink
              to="/export"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Download className="h-4 w-4" strokeWidth={1.75} />
              <span>Ekspor Data</span>
            </NavLink>

            <NavLink
              to="/settings"
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-150 ${
                  isActive
                    ? 'bg-burgundy text-[#FFFDF9]'
                    : 'text-ink-secondary hover:bg-canvas hover:text-ink'
                }`
              }
            >
              <Settings className="h-4 w-4" strokeWidth={1.75} />
              <span>Pengaturan</span>
            </NavLink>
          </nav>
        </div>

        <div className="space-y-3 border-t border-subtle pt-4">
          <Link
            to="/settings"
            className="flex items-center gap-3 rounded-md p-2 transition-colors hover:bg-canvas"
          >
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-burgundy text-sm font-semibold text-[#FFFDF9]">
              {initial}
            </div>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold text-ink">
                {user?.full_name ?? 'Pengguna'}
              </p>
              <p className="truncate text-xs text-ink-secondary">
                {user?.student_id ? `NIM ${user.student_id}` : user?.email}
              </p>
            </div>
          </Link>

          <Button
            type="button"
            variant="ghost"
            className="w-full justify-start text-ink-secondary hover:text-danger"
            onClick={() => setLogoutOpen(true)}
          >
            <LogOut className="h-4 w-4" strokeWidth={1.75} />
            <span>Keluar dari Akun</span>
          </Button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-subtle bg-surface px-4 md:px-8">
          <div className="flex items-center gap-3 md:hidden">
            <BrandLogo to="/dashboard" sizeClass="text-xl" />
          </div>
          <div className="hidden items-center gap-2 text-xs text-ink-secondary md:flex">
            <Calendar className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>{todayFormatted}</span>
          </div>

          <div className="flex items-center gap-2">
            {/* Quick Add (+) */}
            <Button
              type="button"
              size="sm"
              className="h-9 gap-1.5 px-3"
              aria-label="Catat cepat"
              data-tour="quick-add"
              onClick={() => openQuickAdd('inbox')}
            >
              <Plus className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Catat Cepat</span>
            </Button>

            {/* Inbox Button + Live Count Badge */}
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="relative h-9 gap-1.5 px-3"
              aria-label={`Buka Inbox (${inboxCount} item)`}
              onClick={() => setInboxOpen(true)}
            >
              <Inbox className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Inbox</span>
              {inboxCount > 0 && (
                <span className="inline-flex min-w-[20px] items-center justify-center rounded-full bg-burgundy px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums leading-none text-[#FFFDF9]">
                  {inboxCount}
                </span>
              )}
            </Button>

            <div className="hidden items-center gap-1 md:flex">
              <ThemeToggle onSelectMode={handleThemePersist} />
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-9 gap-1.5 px-2.5 text-ink-secondary hover:text-ink"
                aria-label="Panduan penggunaan Pleriva"
                onClick={openTour}
              >
                <HelpCircle className="h-4 w-4" strokeWidth={1.75} />
                <span className="text-xs font-medium">Panduan</span>
              </Button>
            </div>

            <Link
              to="/settings"
              aria-label="Pengaturan profil"
              className="flex h-9 w-9 items-center justify-center rounded-full bg-burgundy text-xs font-semibold text-[#FFFDF9] md:hidden"
            >
              {initial}
            </Link>
          </div>
        </header>

        <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6 pb-[calc(8rem+env(safe-area-inset-bottom))] md:px-8 md:py-8 md:pb-10">
          <Outlet />
        </main>
      </div>

      {/* Mobile 5-Tab Bottom Navigation with Elevated Center [⊞ Fitur] Button (PRD 4.1) */}
      <nav
        aria-label="Navigasi seluler"
        className="fixed bottom-0 left-0 right-0 z-30 grid h-16 grid-cols-5 items-center border-t border-subtle bg-surface px-1 md:hidden"
      >
        <NavLink
          to="/dashboard"
          className={({ isActive }) =>
            `flex flex-col items-center justify-center gap-1 text-[11px] font-medium ${
              isActive ? 'text-burgundy' : 'text-ink-secondary'
            }`
          }
        >
          <LayoutDashboard className="h-5 w-5" strokeWidth={1.75} />
          <span>Home</span>
        </NavLink>

        {prefs?.show_academic_space !== false ? (
          <NavLink
            to="/courses"
            className={({ isActive }) =>
              `flex flex-col items-center justify-center gap-1 text-[11px] font-medium ${
                isActive ? 'text-burgundy' : 'text-ink-secondary'
              }`
            }
          >
            <BookOpen className="h-5 w-5" strokeWidth={1.75} />
            <span>Kuliah</span>
          </NavLink>
        ) : (
          <NavLink
            to="/tasks"
            className={({ isActive }) =>
              `flex flex-col items-center justify-center gap-1 text-[11px] font-medium ${
                isActive ? 'text-burgundy' : 'text-ink-secondary'
              }`
            }
          >
            <CheckSquare className="h-5 w-5" strokeWidth={1.75} />
            <span>Tasks</span>
          </NavLink>
        )}

        {/* Elevated Center Button [⊞ Fitur] */}
        <div className="flex justify-center">
          <NavLink
            to="/hub"
            aria-label="Pusat Fitur"
            className={({ isActive }) =>
              `-mt-6 flex h-14 w-14 flex-col items-center justify-center rounded-2xl border border-burgundy/30 bg-gradient-to-br from-burgundy via-burgundy to-[#7D3A4A] text-[#FFFDF9] shadow-md transition-transform active:scale-95 ${
                isActive ? 'ring-2 ring-gold ring-offset-2 ring-offset-surface' : ''
              }`
            }
          >
            <LayoutGrid className="h-5 w-5" strokeWidth={1.9} />
            <span className="mt-0.5 text-[10px] font-semibold tracking-tight">Fitur</span>
          </NavLink>
        </div>

        <NavLink
          to="/calendar"
          className={({ isActive }) =>
            `flex flex-col items-center justify-center gap-1 text-[11px] font-medium ${
              isActive ? 'text-burgundy' : 'text-ink-secondary'
            }`
          }
        >
          <Calendar className="h-5 w-5" strokeWidth={1.75} />
          <span>Kalender</span>
        </NavLink>

        <NavLink
          to="/planner"
          className={({ isActive }) =>
            `flex flex-col items-center justify-center gap-1 text-[11px] font-medium ${
              isActive ? 'text-burgundy' : 'text-ink-secondary'
            }`
          }
        >
          <Compass className="h-5 w-5" strokeWidth={1.75} />
          <span>Planner</span>
        </NavLink>
      </nav>

      <PlerivaAiWidget />

      <QuickAddDialog
        open={quickAddOpen}
        onOpenChange={setQuickAddOpen}
        defaultMode={quickAddDefaultMode}
      />

      <InboxDrawer
        open={inboxOpen}
        onOpenChange={setInboxOpen}
        onOpenQuickAddInbox={() => openQuickAdd('inbox')}
      />

      <ConfirmDialog
        open={logoutOpen}
        onOpenChange={setLogoutOpen}
        title="Keluar dari Akun"
        description="Apakah Anda yakin ingin mengakhiri sesi Pleriva di perangkat ini?"
        confirmLabel="Ya, Keluar"
        destructive
        loading={logout.isPending}
        onConfirm={handleLogout}
      />
    </div>
  );
}
