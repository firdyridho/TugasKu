import * as React from 'react';
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom';
import {
  LayoutDashboard,
  Settings,
  LogOut,
  BookOpen,
  Users,
  Calendar,
  Compass,
} from 'lucide-react';
import { toast } from 'sonner';
import { BrandLogo } from '@/components/common/BrandLogo';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Button } from '@/components/ui/button';
import { useAuthMe, useLogout } from '@/lib/api/auth';
import { useUpdatePreferences } from '@/lib/api/users';
import type { ThemeMode } from '@/components/common/ThemeProvider';

export function AppShell() {
  const { data } = useAuthMe();
  const logout = useLogout();
  const updatePrefs = useUpdatePreferences();
  const navigate = useNavigate();
  const [logoutOpen, setLogoutOpen] = React.useState(false);

  const user = data?.user;
  const prefs = data?.preferences;
  const initial = (user?.full_name?.[0] ?? 'P').toUpperCase();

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

            {prefs?.show_academic_space !== false && (
              <div className="flex items-center justify-between rounded-md px-3 py-2.5 text-sm font-medium text-ink-secondary/60">
                <span className="flex items-center gap-3">
                  <BookOpen className="h-4 w-4" strokeWidth={1.75} />
                  <span>Kuliah</span>
                </span>
                <span className="font-mono text-[11px] tabular-nums">Sprint 3</span>
              </div>
            )}

            {prefs?.show_org_space !== false && (
              <div className="flex items-center justify-between rounded-md px-3 py-2.5 text-sm font-medium text-ink-secondary/60">
                <span className="flex items-center gap-3">
                  <Users className="h-4 w-4" strokeWidth={1.75} />
                  <span>Organisasi</span>
                </span>
                <span className="font-mono text-[11px] tabular-nums">Sprint 3</span>
              </div>
            )}

            <div className="flex items-center justify-between rounded-md px-3 py-2.5 text-sm font-medium text-ink-secondary/60">
              <span className="flex items-center gap-3">
                <Compass className="h-4 w-4" strokeWidth={1.75} />
                <span>Planner</span>
              </span>
              <span className="font-mono text-[11px] tabular-nums">Sprint 2</span>
            </div>

            <div className="flex items-center justify-between rounded-md px-3 py-2.5 text-sm font-medium text-ink-secondary/60">
              <span className="flex items-center gap-3">
                <Calendar className="h-4 w-4" strokeWidth={1.75} />
                <span>Kalender</span>
              </span>
              <span className="font-mono text-[11px] tabular-nums">Sprint 5</span>
            </div>

            <div className="my-3 border-t border-subtle" />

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
            <ThemeToggle onSelectMode={handleThemePersist} />
            <Link
              to="/settings"
              aria-label="Pengaturan profil"
              className="flex h-9 w-9 items-center justify-center rounded-full bg-burgundy text-xs font-semibold text-[#FFFDF9] md:hidden"
            >
              {initial}
            </Link>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="md:hidden"
              onClick={() => setLogoutOpen(true)}
            >
              <LogOut className="h-4 w-4" strokeWidth={1.75} />
            </Button>
          </div>
        </header>

        <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-6 pb-20 md:px-8 md:py-8 md:pb-10">
          <Outlet />
        </main>
      </div>

      {/* Mobile Compact Bottom Bar (Sprint 1: Dashboard & Pengaturan) */}
      <nav
        aria-label="Navigasi seluler"
        className="fixed bottom-0 left-0 right-0 z-30 flex h-16 items-center justify-around border-t border-subtle bg-surface px-4 md:hidden"
      >
        <NavLink
          to="/dashboard"
          className={({ isActive }) =>
            `flex flex-col items-center gap-1 text-xs font-medium ${
              isActive ? 'text-burgundy' : 'text-ink-secondary'
            }`
          }
        >
          <LayoutDashboard className="h-5 w-5" strokeWidth={1.75} />
          <span>Home</span>
        </NavLink>
        <NavLink
          to="/settings"
          className={({ isActive }) =>
            `flex flex-col items-center gap-1 text-xs font-medium ${
              isActive ? 'text-burgundy' : 'text-ink-secondary'
            }`
          }
        >
          <Settings className="h-5 w-5" strokeWidth={1.75} />
          <span>Pengaturan</span>
        </NavLink>
      </nav>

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
