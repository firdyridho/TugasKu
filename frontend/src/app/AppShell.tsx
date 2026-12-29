import * as React from 'react';
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import {
  BookMarked,
  BookOpen,
  Calendar,
  CalendarClock,
  CalendarRange,
  CheckSquare,
  Compass,
  Download,
  FileText,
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
  type LucideIcon,
} from 'lucide-react';
import { toast } from 'sonner';
import { BrandLogo } from '@/components/common/BrandLogo';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Button } from '@/components/ui/button';
import { PlerivaAiWidget } from '@/features/ai/PlerivaAiWidget';
import { NotificationBellPopover } from '@/features/notifications/NotificationBellPopover';
import { QuickAddDialog } from '@/features/tasks/QuickAddDialog';
import { InboxDrawer } from '@/features/tasks/InboxDrawer';
import { SpotlightTourProvider, useSpotlightTour } from '@/features/tour/SpotlightTourModal';
import { useAuthMe, useLogout } from '@/lib/api/auth';
import { useUnreadNotificationCount } from '@/lib/api/notifications';
import { useInboxCount } from '@/lib/api/tasks';
import { useUpdatePreferences } from '@/lib/api/users';
import { cn } from '@/lib/utils';
import type { ThemeMode } from '@/components/common/ThemeProvider';

interface SidebarNavItem {
  label: string;
  to: string;
  icon: LucideIcon;
  matchPrefixes: string[];
  dataTour?: string;
}

interface SidebarNavGroup {
  id: string;
  label: string;
  dataTour?: string;
  items: SidebarNavItem[];
}

function isSidebarItemActive(pathname: string, matchPrefixes: string[]) {
  return matchPrefixes.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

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
  const { data: unreadData } = useUnreadNotificationCount();
  const logout = useLogout();
  const updatePrefs = useUpdatePreferences();
  const navigate = useNavigate();
  const location = useLocation();

  const [logoutOpen, setLogoutOpen] = React.useState(false);
  const [quickAddOpen, setQuickAddOpen] = React.useState(false);
  const [quickAddDefaultMode, setQuickAddDefaultMode] = React.useState<'inbox' | 'todo'>('inbox');
  const [inboxOpen, setInboxOpen] = React.useState(false);
  const [drawerDefaultTab, setDrawerDefaultTab] = React.useState<'inbox' | 'notifications'>('inbox');
  const [sidebarExpanded, setSidebarExpanded] = React.useState(false);
  const collapseTimerRef = React.useRef<number | null>(null);

  const user = data?.user;
  const prefs = data?.preferences;
  const initial = (user?.full_name?.[0] ?? 'P').toUpperCase();
  const inboxCount = inboxData?.count ?? 0;
  const unreadNotifCount = unreadData?.unread_count ?? 0;
  const mobileBadgeTotal = inboxCount + unreadNotifCount;

  React.useEffect(() => {
    const handler = () => {
      setDrawerDefaultTab('notifications');
      setInboxOpen(true);
    };
    window.addEventListener('pleriva:open-notifications', handler);
    return () => window.removeEventListener('pleriva:open-notifications', handler);
  }, []);

  const cancelCollapseTimer = React.useCallback(() => {
    if (collapseTimerRef.current !== null) {
      window.clearTimeout(collapseTimerRef.current);
      collapseTimerRef.current = null;
    }
  }, []);

  const handleSidebarEnter = React.useCallback(() => {
    cancelCollapseTimer();
    setSidebarExpanded(true);
  }, [cancelCollapseTimer]);

  const handleSidebarLeave = React.useCallback(() => {
    cancelCollapseTimer();
    collapseTimerRef.current = window.setTimeout(() => {
      setSidebarExpanded(false);
      collapseTimerRef.current = null;
    }, 120);
  }, [cancelCollapseTimer]);

  const handleSidebarFocus = React.useCallback(() => {
    cancelCollapseTimer();
    setSidebarExpanded(true);
  }, [cancelCollapseTimer]);

  const handleSidebarBlur = React.useCallback(
    (event: React.FocusEvent<HTMLElement>) => {
      if (!event.currentTarget.contains(event.relatedTarget as Node | null)) {
        handleSidebarLeave();
      }
    },
    [handleSidebarLeave],
  );

  React.useEffect(() => {
    return () => cancelCollapseTimer();
  }, [cancelCollapseTimer]);

  const now = new Date();
  const currentYear = now.getFullYear();
  const currentMonth = String(now.getMonth() + 1).padStart(2, '0');

  const campusItems: SidebarNavItem[] = [];
  if (prefs?.show_academic_space !== false) {
    campusItems.push({
      label: 'Kuliah',
      to: '/courses',
      icon: BookOpen,
      matchPrefixes: ['/courses'],
      dataTour: 'nav-courses',
    });
  }
  if (prefs?.show_org_space !== false) {
    campusItems.push({
      label: 'Organisasi',
      to: '/organisations',
      icon: Users,
      matchPrefixes: ['/organisations'],
    });
  }

  const sidebarGroups: SidebarNavGroup[] = [
    {
      id: 'utama',
      label: 'UTAMA',
      items: [
        {
          label: 'Dashboard',
          to: '/dashboard',
          icon: LayoutDashboard,
          matchPrefixes: ['/dashboard'],
          dataTour: 'nav-dashboard',
        },
        {
          label: 'Kalender',
          to: '/calendar',
          icon: Calendar,
          matchPrefixes: ['/calendar'],
          dataTour: 'nav-calendar',
        },
      ],
    },
    ...(campusItems.length > 0
      ? [
          {
            id: 'kampus',
            label: 'KAMPUS',
            items: campusItems,
          },
        ]
      : []),
    {
      id: 'planner',
      label: 'PLANNER',
      dataTour: 'nav-planner',
      items: [
        {
          label: 'Tugas',
          to: '/tasks',
          icon: CheckSquare,
          matchPrefixes: ['/tasks'],
        },
        {
          label: 'Kebiasaan',
          to: '/habits',
          icon: Flame,
          matchPrefixes: ['/habits'],
        },
        {
          label: 'Target',
          to: '/goals',
          icon: Target,
          matchPrefixes: ['/goals'],
        },
        {
          label: 'Rencana Bulanan',
          to: `/monthly/${currentYear}/${currentMonth}`,
          icon: CalendarRange,
          matchPrefixes: ['/monthly'],
        },
        {
          label: 'Rutinitas Mingguan',
          to: '/routines',
          icon: CalendarClock,
          matchPrefixes: ['/routines'],
        },
      ],
    },
    {
      id: 'my-growth',
      label: 'MY GROWTH',
      items: [
        {
          label: 'Refleksi',
          to: '/growth/reflections',
          icon: BookMarked,
          matchPrefixes: ['/growth/reflections'],
        },
        {
          label: 'Catatan',
          to: '/growth/notes',
          icon: FileText,
          matchPrefixes: ['/growth/notes'],
        },
      ],
    },
    {
      id: 'sistem',
      label: 'SISTEM',
      items: [
        {
          label: 'Ekspor Data',
          to: '/export',
          icon: Download,
          matchPrefixes: ['/export'],
        },
        {
          label: 'Pengaturan',
          to: '/settings',
          icon: Settings,
          matchPrefixes: ['/settings'],
        },
      ],
    },
  ];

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
      {/* Desktop Hover-Expand Icon Rail Sidebar */}
      <aside
        aria-label="Navigasi desktop"
        onMouseEnter={handleSidebarEnter}
        onMouseLeave={handleSidebarLeave}
        onFocus={handleSidebarFocus}
        onBlur={handleSidebarBlur}
        className={cn(
          'fixed bottom-0 left-0 top-0 z-40 hidden flex-col border-r border-subtle bg-surface transition-[width] duration-200 ease-out motion-reduce:transition-none md:flex',
          sidebarExpanded ? 'w-64' : 'w-[72px]',
        )}
      >
        <div className="flex h-16 shrink-0 items-center border-b border-subtle px-3">
          {sidebarExpanded ? (
            <div className="flex w-full items-center overflow-hidden px-2">
              <BrandLogo to="/dashboard" sizeClass="whitespace-nowrap text-2xl" />
            </div>
          ) : (
            <Link
              to="/dashboard"
              title="Pleriva"
              aria-label="Pleriva Dashboard"
              className="mx-auto flex h-10 w-10 select-none items-center justify-center rounded-xl font-display text-2xl tracking-tight text-ink transition-colors hover:bg-canvas"
            >
              <span className="inline-flex items-baseline leading-none">
                <span>P</span>
                <span className="italic text-burgundy">.</span>
              </span>
            </Link>
          )}
        </div>

        <nav
          aria-label="Menu utama"
          className="no-scrollbar flex-1 overflow-y-auto overflow-x-hidden px-3 py-4"
        >
          <div className="space-y-4">
            {sidebarGroups.map((group, groupIndex) => (
              <div key={group.id} data-tour={group.dataTour} className="space-y-1">
                {groupIndex > 0 && !sidebarExpanded && (
                  <div
                    role="separator"
                    aria-hidden="true"
                    className="mx-auto my-2 h-px w-6 bg-subtle"
                  />
                )}
                {sidebarExpanded && (
                  <p className="overflow-hidden whitespace-nowrap px-3 pb-1 text-[11px] font-semibold uppercase tracking-wider text-ink-secondary/75">
                    {group.label}
                  </p>
                )}

                {group.items.map((item) => {
                  const Icon = item.icon;
                  const active = isSidebarItemActive(location.pathname, item.matchPrefixes);

                  return (
                    <NavLink
                      key={item.to}
                      to={item.to}
                      data-tour={item.dataTour}
                      title={!sidebarExpanded ? item.label : undefined}
                      aria-label={item.label}
                      className={cn(
                        'flex h-10 items-center overflow-hidden rounded-xl text-sm font-medium transition-colors duration-150 motion-reduce:transition-none',
                        sidebarExpanded
                          ? 'w-full justify-start gap-3 px-3'
                          : 'mx-auto w-10 justify-center',
                        active
                          ? 'bg-burgundy/[0.12] font-semibold text-burgundy'
                          : 'text-ink-secondary hover:bg-canvas hover:text-ink',
                      )}
                    >
                      <Icon className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} />
                      {sidebarExpanded && (
                        <span className="overflow-hidden whitespace-nowrap">{item.label}</span>
                      )}
                    </NavLink>
                  );
                })}
              </div>
            ))}
          </div>
        </nav>

        <div className="shrink-0 space-y-2 border-t border-subtle p-3">
          <Link
            to="/settings"
            title={!sidebarExpanded ? user?.full_name ?? 'Pengaturan Profil' : undefined}
            aria-label={user?.full_name ?? 'Pengaturan Profil'}
            className={cn(
              'flex items-center overflow-hidden rounded-xl transition-colors hover:bg-canvas',
              sidebarExpanded ? 'w-full gap-3 p-2' : 'mx-auto h-10 w-10 justify-center',
            )}
          >
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-burgundy text-xs font-semibold text-[#FFFDF9]">
              {initial}
            </div>
            {sidebarExpanded && (
              <div className="min-w-0 flex-1 overflow-hidden">
                <p className="truncate whitespace-nowrap text-sm font-semibold text-ink">
                  {user?.full_name ?? 'Pengguna'}
                </p>
                <p className="truncate whitespace-nowrap text-xs text-ink-secondary">
                  {user?.student_id ? `NIM ${user.student_id}` : user?.email}
                </p>
              </div>
            )}
          </Link>

          <button
            type="button"
            title={!sidebarExpanded ? 'Keluar dari Akun' : undefined}
            aria-label="Keluar dari Akun"
            onClick={() => setLogoutOpen(true)}
            className={cn(
              'flex h-10 items-center overflow-hidden rounded-xl text-sm font-medium text-ink-secondary transition-colors duration-150 hover:bg-canvas hover:text-danger motion-reduce:transition-none',
              sidebarExpanded ? 'w-full justify-start gap-3 px-3' : 'mx-auto w-10 justify-center',
            )}
          >
            <LogOut className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} />
            {sidebarExpanded && (
              <span className="overflow-hidden whitespace-nowrap">Keluar dari Akun</span>
            )}
          </button>
        </div>
      </aside>

      {/* Main Content (shifts automatically in sync with desktop sidebar width) */}
      <div
        className={cn(
          'flex min-w-0 flex-1 flex-col transition-[padding-left] duration-200 ease-out motion-reduce:transition-none',
          sidebarExpanded ? 'md:pl-64' : 'md:pl-[72px]',
        )}
      >
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-3 border-b border-subtle bg-surface px-4 md:px-6 lg:px-8">
          <div className="flex items-center gap-3 md:hidden">
            <BrandLogo to="/dashboard" sizeClass="text-xl" />
          </div>
          <div className="hidden min-w-0 items-center gap-2 text-xs text-ink-secondary md:flex">
            <Calendar className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
            <span className="truncate">{todayFormatted}</span>
          </div>

          <div className="flex shrink-0 items-center gap-2">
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
              aria-label={`Buka Inbox (${inboxCount} item, ${unreadNotifCount} notifikasi baru)`}
              onClick={() => {
                setDrawerDefaultTab('inbox');
                setInboxOpen(true);
              }}
            >
              <Inbox className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Inbox</span>
              {inboxCount > 0 && (
                <span className="hidden min-w-[20px] items-center justify-center rounded-full bg-burgundy px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums leading-none text-[#FFFDF9] md:inline-flex">
                  {inboxCount}
                </span>
              )}
              {mobileBadgeTotal > 0 && (
                <span className="inline-flex min-w-[20px] items-center justify-center rounded-full bg-burgundy px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums leading-none text-[#FFFDF9] md:hidden">
                  {mobileBadgeTotal}
                </span>
              )}
            </Button>

            <div className="hidden items-center gap-1 md:flex">
              <NotificationBellPopover />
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

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 pb-[calc(8rem+env(safe-area-inset-bottom))] md:px-6 md:py-8 md:pb-10 lg:px-8">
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
        defaultTab={drawerDefaultTab}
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
