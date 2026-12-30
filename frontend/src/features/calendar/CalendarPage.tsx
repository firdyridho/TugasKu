import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import {
  Calendar as CalendarIcon,
  ChevronLeft,
  ChevronRight,
  Clock,
  Filter,
  Layers,
  MapPin,
  Plus,
  Repeat,
  RotateCcw,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { useAuthMe } from '@/lib/api/auth';
import { useCategories } from '@/lib/api/categories';
import {
  ACTIVITY_TYPE_OPTIONS,
  type CalendarActivityType,
  CALENDAR_STATUS_OPTIONS,
  type CalendarFilters,
  type CalendarItemDTO,
  type CalendarViewMode,
  SOURCE_TYPE_OPTIONS,
  useCalendarItems,
  useCalendarPreferences,
  useUpdateCalendarPreferences,
} from '@/lib/api/calendar';
import { cn } from '@/lib/utils';
import { CalendarStatusButton } from './CalendarStatusButton';
import { PersonalEventModal } from './PersonalEventModal';
import { RecurringActionDialog } from './RecurringActionDialog';

const MONTH_NAMES_ID = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
];

const WEEKDAY_SHORT_MON = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];
const WEEKDAY_SHORT_SUN = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];
const HOUR_SLOTS = Array.from({ length: 17 }, (_, i) => i + 6); // 06:00 .. 22:00

function toLocalISODate(d: Date): string {
  const yyyy = d.getFullYear();
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  return `${yyyy}-${mm}-${dd}`;
}

function parseLocalDate(iso: string): Date {
  const parts = iso.split('-').map(Number);
  if (parts.length === 3 && parts.every((n) => !Number.isNaN(n))) {
    return new Date(parts[0]!, parts[1]! - 1, parts[2]!);
  }
  return new Date();
}

function addDays(d: Date, delta: number): Date {
  const copy = new Date(d.getFullYear(), d.getMonth(), d.getDate() + delta);
  return copy;
}

function getStartOfWeek(d: Date, weekStart: 'monday' | 'sunday'): Date {
  const jsDay = d.getDay(); // 0=Sun..6=Sat
  const offset = weekStart === 'sunday' ? jsDay : (jsDay + 6) % 7;
  return addDays(d, -offset);
}

function getMonthGridDays(anchor: Date, weekStart: 'monday' | 'sunday'): Date[] {
  const firstOfMonth = new Date(anchor.getFullYear(), anchor.getMonth(), 1);
  const gridStart = getStartOfWeek(firstOfMonth, weekStart);
  return Array.from({ length: 42 }, (_, i) => addDays(gridStart, i));
}

function toggleFilterValue(list: string[] | undefined, value: string): string[] {
  const current = list ?? [];
  return current.includes(value)
    ? current.filter((item) => item !== value)
    : [...current, value];
}

function timeToMinutes(hm?: string | null): number {
  if (!hm) return 9 * 60;
  const [h, m] = hm.split(':').map(Number);
  return (h || 0) * 60 + (m || 0);
}

function getCalendarItemPriorityRank(activityType: CalendarActivityType): number {
  switch (activityType) {
    case 'exam':
    case 'deadline_marker':
      return 1;
    case 'org_agenda':
    case 'milestone':
    case 'personal_event':
      return 2;
    case 'class_session':
    case 'work_session':
      return 3;
    case 'weekly_routine':
    case 'habit_occurrence':
    default:
      return 4;
  }
}

export function CalendarPage() {
  const { categoryId } = useParams<{ categoryId?: string }>();
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();

  const { data: authData } = useAuthMe();
  const { data: categories = [] } = useCategories();
  const { data: prefs } = useCalendarPreferences();
  const updatePrefs = useUpdateCalendarPreferences();

  const weekStart: 'monday' | 'sunday' =
    authData?.preferences?.week_start === 'sunday' ? 'sunday' : 'monday';

  const [isMobile, setIsMobile] = useState(() =>
    typeof window !== 'undefined' ? window.innerWidth < 768 : false,
  );

  useEffect(() => {
    const mq = window.matchMedia('(max-width: 767px)');
    const onChange = () => setIsMobile(mq.matches);
    onChange();
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, []);

  const todayISO = useMemo(() => toLocalISODate(new Date()), []);

  const paramView = searchParams.get('view') as CalendarViewMode | null;
  const paramDate = searchParams.get('date');

  const defaultViewForViewport: CalendarViewMode = isMobile
    ? prefs?.default_view_mobile ?? 'month'
    : prefs?.default_view_desktop ?? 'week';

  const view: CalendarViewMode =
    paramView === 'day' || paramView === 'week' || paramView === 'month'
      ? paramView
      : defaultViewForViewport;

  const anchorDateStr =
    paramDate && /^\d{4}-\d{2}-\d{2}$/.test(paramDate) ? paramDate : todayISO;
  const anchorDate = useMemo(() => parseLocalDate(anchorDateStr), [anchorDateStr]);

  const [filtersOpen, setFiltersOpen] = useState(false);
  const [personalModalOpen, setPersonalModalOpen] = useState(false);
  const [recurringActionItem, setRecurringActionItem] = useState<CalendarItemDTO | null>(null);

  const savedFilters: CalendarFilters = useMemo(
    () => prefs?.saved_filters ?? {},
    [prefs],
  );

  const effectiveFilters: CalendarFilters = useMemo(() => {
    if (categoryId) {
      return {
        ...savedFilters,
        category_ids: [categoryId],
      };
    }
    return savedFilters;
  }, [categoryId, savedFilters]);

  const activeCategory = useMemo(
    () => categories.find((c) => c.id === categoryId) ?? null,
    [categories, categoryId],
  );

  // Date range to fetch for active view
  const { rangeStart, rangeEnd, monthDays, weekDays } = useMemo(() => {
    const mDays = getMonthGridDays(anchorDate, weekStart);
    const wStart = getStartOfWeek(anchorDate, weekStart);
    const wDays = Array.from({ length: 7 }, (_, i) => addDays(wStart, i));

    if (view === 'month') {
      return {
        rangeStart: toLocalISODate(mDays[0]!),
        rangeEnd: toLocalISODate(mDays[mDays.length - 1]!),
        monthDays: mDays,
        weekDays: wDays,
      };
    }
    if (view === 'week') {
      return {
        rangeStart: toLocalISODate(wDays[0]!),
        rangeEnd: toLocalISODate(wDays[6]!),
        monthDays: mDays,
        weekDays: wDays,
      };
    }
    return {
      rangeStart: anchorDateStr,
      rangeEnd: anchorDateStr,
      monthDays: mDays,
      weekDays: wDays,
    };
  }, [anchorDate, anchorDateStr, view, weekStart]);

  const { data: items = [], isLoading } = useCalendarItems(
    rangeStart,
    rangeEnd,
    effectiveFilters,
  );

  const itemsByDate = useMemo(() => {
    const map = new Map<string, CalendarItemDTO[]>();
    for (const item of items) {
      const list = map.get(item.date) ?? [];
      list.push(item);
      map.set(item.date, list);
    }
    for (const list of map.values()) {
      list.sort((a, b) => {
        const rankDiff =
          getCalendarItemPriorityRank(a.activity_type) -
          getCalendarItemPriorityRank(b.activity_type);
        if (rankDiff !== 0) return rankDiff;
        if (a.start_time && b.start_time && a.start_time !== b.start_time) {
          return a.start_time.localeCompare(b.start_time);
        }
        return a.title.localeCompare(b.title);
      });
    }
    return map;
  }, [items]);

  const updateUrlContext = (nextView: CalendarViewMode, nextDate: string) => {
    setSearchParams({ view: nextView, date: nextDate }, { replace: true });
  };

  const handleSelectView = (nextView: CalendarViewMode) => {
    updateUrlContext(nextView, anchorDateStr);
    void updatePrefs.mutateAsync(
      isMobile
        ? { default_view_mobile: nextView }
        : { default_view_desktop: nextView },
    );
  };

  const handleStep = (delta: number) => {
    let next: Date;
    if (view === 'month') {
      next = new Date(anchorDate.getFullYear(), anchorDate.getMonth() + delta, 1);
    } else if (view === 'week') {
      next = addDays(anchorDate, delta * 7);
    } else {
      next = addDays(anchorDate, delta);
    }
    updateUrlContext(view, toLocalISODate(next));
  };

  const openDailyDetail = (dateStr: string) => {
    const sp = new URLSearchParams();
    sp.set('from', categoryId ? 'category' : 'general');
    if (categoryId) sp.set('category_id', categoryId);
    sp.set('view', view);
    navigate(`/calendar/day/${dateStr}?${sp.toString()}`);
  };

  const handleFilterToggle = (
    group: keyof CalendarFilters,
    value: string,
  ) => {
    const nextFilters: CalendarFilters = {
      ...savedFilters,
      [group]: toggleFilterValue(savedFilters[group], value),
    };
    void updatePrefs.mutateAsync({ saved_filters: nextFilters });
  };

  const handleResetFilters = () => {
    void updatePrefs.mutateAsync({
      saved_filters: {
        category_ids: [],
        source_types: [],
        activity_types: [],
        statuses: [],
      },
    });
  };

  const activeFilterCount =
    (categoryId ? 0 : savedFilters.category_ids?.length ?? 0) +
    (savedFilters.source_types?.length ?? 0) +
    (savedFilters.activity_types?.length ?? 0) +
    (savedFilters.statuses?.length ?? 0);

  const periodHeading = useMemo(() => {
    if (view === 'month') {
      return `${MONTH_NAMES_ID[anchorDate.getMonth()]} ${anchorDate.getFullYear()}`;
    }
    if (view === 'week') {
      const s = weekDays[0]!;
      const e = weekDays[6]!;
      return `${s.getDate()} ${MONTH_NAMES_ID[s.getMonth()]?.slice(0, 3)} – ${e.getDate()} ${MONTH_NAMES_ID[e.getMonth()]?.slice(0, 3)} ${e.getFullYear()}`;
    }
    return `${anchorDate.getDate()} ${MONTH_NAMES_ID[anchorDate.getMonth()]} ${anchorDate.getFullYear()}`;
  }, [anchorDate, view, weekDays]);

  const weekdayHeaders = weekStart === 'sunday' ? WEEKDAY_SHORT_SUN : WEEKDAY_SHORT_MON;

  return (
    <div className="space-y-5">
      {/* Editorial Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="font-display text-3xl text-ink">
              {activeCategory ? `Kalender ${activeCategory.name}` : 'Kalender Pleriva'}
            </h1>
            {activeCategory && (
              <Badge variant="outline" className="gap-1.5">
                <span
                  className="h-2.5 w-2.5 rounded-full"
                  style={{ backgroundColor: activeCategory.color_hex }}
                />
                <span>Mode Kategori</span>
              </Badge>
            )}
          </div>
          <p className="mt-1 text-sm text-ink-secondary">
            Satu jadwal terpadu dari kuliah, tugas, rutinitas, agenda organisasi, habits, milestone, dan acara pribadi.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant={filtersOpen || activeFilterCount > 0 ? 'secondary' : 'outline'}
            size="sm"
            onClick={() => setFiltersOpen((v) => !v)}
          >
            <Filter className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
            <span>Filter</span>
            {activeFilterCount > 0 && (
              <span className="ml-1.5 rounded-full bg-burgundy px-1.5 py-0.5 font-mono text-[10px] font-semibold tabular-nums text-[#FFFDF9]">
                {activeFilterCount}
              </span>
            )}
          </Button>
          <Button type="button" size="sm" onClick={() => setPersonalModalOpen(true)}>
            <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
            <span>Acara Pribadi</span>
          </Button>
        </div>
      </div>

      {/* Category Calendar Switcher */}
      <div className="flex flex-wrap items-center gap-1.5">
        <Link
          to={`/calendar?view=${view}&date=${anchorDateStr}`}
          className={cn(
            'inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-colors',
            !categoryId
              ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
              : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
          )}
        >
          <Layers className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>Semua Kalender</span>
        </Link>
        {categories.map((cat) => {
          const isCurrent = categoryId === cat.id;
          return (
            <Link
              key={cat.id}
              to={`/calendar/category/${cat.id}?view=${view}&date=${anchorDateStr}`}
              className={cn(
                'inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-colors',
                isCurrent
                  ? 'border-burgundy bg-burgundy/10 font-semibold text-burgundy'
                  : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
              )}
            >
              <span
                className="h-2 w-2 rounded-full"
                style={{ backgroundColor: cat.color_hex }}
              />
              <span>{cat.name}</span>
            </Link>
          );
        })}
      </div>

      {/* Multi-Select Filter Panel (OR within group, AND across groups) */}
      {filtersOpen && (
        <Card>
          <CardContent className="space-y-4 p-4">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-subtle pb-2">
              <p className="text-xs text-ink-secondary">
                Logika filter: <strong className="text-ink">OR</strong> dalam satu grup,{' '}
                <strong className="text-ink">AND</strong> antargrup. Pilihan tersimpan otomatis.
              </p>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={handleResetFilters}
                disabled={activeFilterCount === 0}
              >
                <RotateCcw className="mr-1.5 h-3.5 w-3.5" />
                Reset Filter
              </Button>
            </div>

            {!categoryId && (
              <div className="space-y-1.5">
                <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                  Kategori
                </p>
                <div className="flex flex-wrap gap-1.5">
                  {categories.map((cat) => {
                    const active = savedFilters.category_ids?.includes(cat.id);
                    return (
                      <button
                        key={cat.id}
                        type="button"
                        onClick={() => handleFilterToggle('category_ids', cat.id)}
                        className={cn(
                          'inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                          active
                            ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                            : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                        )}
                      >
                        <span
                          className="h-2 w-2 rounded-full"
                          style={{ backgroundColor: active ? '#FFFDF9' : cat.color_hex }}
                        />
                        {cat.name}
                      </button>
                    );
                  })}
                  <button
                    type="button"
                    onClick={() => handleFilterToggle('category_ids', 'uncategorized')}
                    className={cn(
                      'inline-flex items-center rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                      savedFilters.category_ids?.includes('uncategorized')
                        ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                        : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                    )}
                  >
                    Uncategorized
                  </button>
                </div>
              </div>
            )}

            <div className="space-y-1.5">
              <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                Sumber Modul
              </p>
              <div className="flex flex-wrap gap-1.5">
                {SOURCE_TYPE_OPTIONS.map((opt) => {
                  const active = savedFilters.source_types?.includes(opt.value);
                  return (
                    <button
                      key={opt.value}
                      type="button"
                      onClick={() => handleFilterToggle('source_types', opt.value)}
                      className={cn(
                        'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                        active
                          ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                          : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                      )}
                    >
                      {opt.label}
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="space-y-1.5">
              <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                Jenis Aktivitas
              </p>
              <div className="flex flex-wrap gap-1.5">
                {ACTIVITY_TYPE_OPTIONS.map((opt) => {
                  const active = savedFilters.activity_types?.includes(opt.value);
                  return (
                    <button
                      key={opt.value}
                      type="button"
                      onClick={() => handleFilterToggle('activity_types', opt.value)}
                      className={cn(
                        'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                        active
                          ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                          : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                      )}
                    >
                      {opt.label}
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="space-y-1.5">
              <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                Status
              </p>
              <div className="flex flex-wrap gap-1.5">
                {CALENDAR_STATUS_OPTIONS.map((opt) => {
                  const active = savedFilters.statuses?.includes(opt.value);
                  return (
                    <button
                      key={opt.value}
                      type="button"
                      onClick={() => handleFilterToggle('statuses', opt.value)}
                      className={cn(
                        'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                        active
                          ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                          : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                      )}
                    >
                      {opt.label}
                    </button>
                  );
                })}
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Toolbar: Date Navigator + View Switcher */}
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => handleStep(-1)}
            aria-label="Periode sebelumnya"
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <span className="min-w-[165px] text-center font-mono text-sm font-semibold tabular-nums text-ink">
            {periodHeading}
          </span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => handleStep(1)}
            aria-label="Periode berikutnya"
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
          {anchorDateStr !== todayISO && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => updateUrlContext(view, todayISO)}
            >
              Hari Ini
            </Button>
          )}
        </div>

        <div className="inline-flex rounded-lg border border-subtle bg-canvas p-1">
          {(['day', 'week', 'month'] as const).map((mode) => (
            <button
              key={mode}
              type="button"
              onClick={() => handleSelectView(mode)}
              className={cn(
                'rounded-md px-3 py-1.5 text-xs font-semibold capitalize transition-colors',
                view === mode
                  ? 'bg-burgundy text-[#FFFDF9]'
                  : 'text-ink-secondary hover:text-ink',
              )}
            >
              {mode === 'day' ? 'Hari' : mode === 'week' ? 'Minggu' : 'Bulan'}
            </button>
          ))}
        </div>
      </div>

      {/* Calendar Grid Content */}
      {isLoading ? (
        <Skeleton className="h-96 w-full rounded-xl" />
      ) : view === 'month' ? (
        <Card className="overflow-hidden">
          <div className="grid grid-cols-7 border-b border-subtle bg-canvas">
            {weekdayHeaders.map((dayLabel) => (
              <div
                key={dayLabel}
                className="py-2 text-center font-mono text-[11px] font-semibold uppercase tracking-wider text-ink-secondary"
              >
                {dayLabel}
              </div>
            ))}
          </div>
          <div className="grid grid-cols-7">
            {monthDays.map((dayObj) => {
              const iso = toLocalISODate(dayObj);
              const inCurrentMonth = dayObj.getMonth() === anchorDate.getMonth();
              const isToday = iso === todayISO;
              const dayItems = itemsByDate.get(iso) ?? [];

              return (
                <button
                  key={iso}
                  type="button"
                  onClick={() => openDailyDetail(iso)}
                  className={cn(
                    'flex h-[76px] flex-col items-start justify-between overflow-hidden border-b border-r border-subtle p-1 text-left transition-colors hover:bg-canvas/70 md:h-[112px] md:p-2',
                    !inCurrentMonth && 'bg-canvas/40 opacity-50',
                    isToday && 'bg-burgundy/5',
                  )}
                >
                  <div className="flex w-full items-center justify-start">
                    <span
                      className={cn(
                        'inline-flex h-6 w-6 items-center justify-center rounded-full font-mono text-xs tabular-nums',
                        isToday
                          ? 'bg-burgundy font-semibold text-[#FFFDF9]'
                          : 'text-ink',
                      )}
                    >
                      {dayObj.getDate()}
                    </span>
                  </div>

                  {/* Mobile (< 768px): Strict Compact Dot Grid (max 4 dots + mini +N) */}
                  <div className="mt-1 flex w-full flex-wrap items-center gap-1 md:hidden">
                    {dayItems.slice(0, 4).map((item) => (
                      <span
                        key={item.id}
                        className="h-1.5 w-1.5 shrink-0 rounded-full"
                        style={{ backgroundColor: item.color_hex }}
                      />
                    ))}
                    {dayItems.length > 4 && (
                      <span className="font-mono text-[9px] font-semibold leading-none tabular-nums text-ink-secondary">
                        +{dayItems.length - 4}
                      </span>
                    )}
                  </div>

                  {/* Desktop (>= 768px): Max 2 priority 1-line pills + +N lainnya */}
                  <div className="mt-1 hidden w-full space-y-1 md:block">
                    {dayItems.slice(0, 2).map((item) => (
                      <div
                        key={item.id}
                        className="flex items-center gap-1 truncate rounded px-1.5 py-0.5 text-[11px] font-medium text-ink"
                        style={{ backgroundColor: `${item.color_hex}1F` }}
                      >
                        <span
                          className="h-1.5 w-1.5 shrink-0 rounded-full"
                          style={{ backgroundColor: item.color_hex }}
                        />
                        <span className="truncate">{item.title}</span>
                      </div>
                    ))}
                    {dayItems.length > 2 && (
                      <p className="truncate px-1 font-mono text-[10px] tabular-nums text-ink-secondary">
                        +{dayItems.length - 2} lainnya
                      </p>
                    )}
                  </div>
                </button>
              );
            })}
          </div>
        </Card>
      ) : view === 'week' ? (
        <Card className="overflow-x-auto">
          <div className="min-w-[780px]">
            {/* Day Header Row (1 click opens Daily Detail) */}
            <div className="grid grid-cols-[64px_repeat(7,minmax(0,1fr))] border-b border-subtle bg-canvas">
              <div className="border-r border-subtle p-2 font-mono text-[11px] text-ink-secondary">
                WIB
              </div>
              {weekDays.map((dayObj) => {
                const iso = toLocalISODate(dayObj);
                const isToday = iso === todayISO;
                const wdLabel = weekdayHeaders[(weekDays.indexOf(dayObj)) % 7];
                return (
                  <button
                    key={iso}
                    type="button"
                    onClick={() => openDailyDetail(iso)}
                    className={cn(
                      'border-r border-subtle px-2 py-2 text-center transition-colors hover:bg-surface',
                      isToday && 'bg-burgundy/10',
                    )}
                  >
                    <p className="text-[11px] font-medium uppercase text-ink-secondary">
                      {wdLabel}
                    </p>
                    <p
                      className={cn(
                        'mx-auto mt-0.5 inline-flex h-7 w-7 items-center justify-center rounded-full font-mono text-sm font-semibold tabular-nums',
                        isToday ? 'bg-burgundy text-[#FFFDF9]' : 'text-ink',
                      )}
                    >
                      {dayObj.getDate()}
                    </p>
                  </button>
                );
              })}
            </div>

            {/* All-Day / Deadlines / Habits Row */}
            <div className="grid grid-cols-[64px_repeat(7,minmax(0,1fr))] border-b border-subtle bg-surface/60">
              <div className="border-r border-subtle p-2 font-mono text-[10px] uppercase text-ink-secondary">
                Seharian
              </div>
              {weekDays.map((dayObj) => {
                const iso = toLocalISODate(dayObj);
                const allDayItems = (itemsByDate.get(iso) ?? []).filter(
                  (i) => i.is_all_day || !i.start_time,
                );
                return (
                  <div key={iso} className="space-y-1 border-r border-subtle p-1.5">
                    {allDayItems.slice(0, 4).map((item) => {
                      const canToggle =
                        item.activity_type === 'habit_occurrence' ||
                        (item.source_type === 'task' && item.activity_type === 'deadline_marker');
                      return (
                        <div
                          key={item.id}
                          className="flex items-center gap-1 rounded border-l-2 bg-canvas px-1.5 py-0.5 text-[11px] font-medium text-ink hover:opacity-90"
                          style={{ borderLeftColor: item.color_hex }}
                        >
                          {canToggle && <CalendarStatusButton item={item} compact />}
                          {item.is_recurring ? (
                            <button
                              type="button"
                              onClick={() => setRecurringActionItem(item)}
                              className="flex min-w-0 flex-1 items-center gap-1 truncate text-left"
                            >
                              <Repeat className="h-2.5 w-2.5 shrink-0 text-burgundy" strokeWidth={1.75} />
                              <span
                                className={cn(
                                  'truncate',
                                  item.status === 'completed' && 'line-through opacity-70',
                                )}
                              >
                                {item.title}
                              </span>
                            </button>
                          ) : (
                            <Link
                              to={item.href}
                              className={cn(
                                'min-w-0 flex-1 truncate',
                                item.status === 'completed' && 'line-through opacity-70',
                              )}
                            >
                              {item.title}
                            </Link>
                          )}
                        </div>
                      );
                    })}
                    {allDayItems.length > 4 && (
                      <button
                        type="button"
                        onClick={() => openDailyDetail(iso)}
                        className="font-mono text-[10px] text-burgundy hover:underline"
                      >
                        +{allDayItems.length - 4} lagi
                      </button>
                    )}
                  </div>
                );
              })}
            </div>

            {/* Time-Blocking Hour Grid (06:00 - 22:00) */}
            <div className="grid grid-cols-[64px_repeat(7,minmax(0,1fr))]">
              <div className="border-r border-subtle">
                {HOUR_SLOTS.map((hour) => (
                  <div
                    key={hour}
                    className="h-14 border-b border-subtle px-2 pt-1 font-mono text-[11px] tabular-nums text-ink-secondary"
                  >
                    {String(hour).padStart(2, '0')}:00
                  </div>
                ))}
              </div>
              {weekDays.map((dayObj) => {
                const iso = toLocalISODate(dayObj);
                const timedItems = (itemsByDate.get(iso) ?? []).filter(
                  (i) => !i.is_all_day && i.start_time,
                );
                return (
                  <div key={iso} className="relative border-r border-subtle">
                    {HOUR_SLOTS.map((hour) => (
                      <div key={hour} className="h-14 border-b border-subtle/60" />
                    ))}
                    {timedItems.map((item) => {
                      const startMins = Math.max(6 * 60, timeToMinutes(item.start_time));
                      const endMins = item.end_time
                        ? Math.min(23 * 60, Math.max(startMins + 30, timeToMinutes(item.end_time)))
                        : startMins + 45;
                      const topPx = ((startMins - 6 * 60) / 60) * 56;
                      const heightPx = Math.max(26, ((endMins - startMins) / 60) * 56);
                      const canToggle =
                        item.activity_type === 'habit_occurrence' ||
                        (item.source_type === 'task' && item.activity_type === 'deadline_marker');

                      return (
                        <div
                          key={item.id}
                          style={{
                            top: `${topPx}px`,
                            height: `${heightPx}px`,
                            borderLeftColor: item.color_hex,
                            backgroundColor: `${item.color_hex}1E`,
                          }}
                          className="absolute left-1 right-1 flex items-start gap-1 overflow-hidden rounded-md border-l-4 px-1.5 py-1 text-left transition-opacity hover:opacity-90"
                        >
                          {canToggle && (
                            <div className="pt-0.5">
                              <CalendarStatusButton item={item} compact />
                            </div>
                          )}
                          {item.is_recurring ? (
                            <button
                              type="button"
                              onClick={() => setRecurringActionItem(item)}
                              className="min-w-0 flex-1 text-left"
                            >
                              <p className="flex items-center gap-1 font-mono text-[10px] font-semibold tabular-nums text-ink">
                                <Repeat className="h-2.5 w-2.5 shrink-0 text-burgundy" strokeWidth={1.75} />
                                <span>
                                  {item.start_time}
                                  {item.end_time ? `–${item.end_time}` : ''}
                                </span>
                              </p>
                              <p
                                className={cn(
                                  'truncate text-[11px] font-semibold text-ink',
                                  item.status === 'completed' && 'line-through opacity-70',
                                )}
                              >
                                {item.title}
                              </p>
                            </button>
                          ) : (
                            <Link to={item.href} className="min-w-0 flex-1">
                              <p className="font-mono text-[10px] font-semibold tabular-nums text-ink">
                                {item.start_time}
                                {item.end_time ? `–${item.end_time}` : ''}
                              </p>
                              <p
                                className={cn(
                                  'truncate text-[11px] font-semibold text-ink',
                                  item.status === 'completed' && 'line-through opacity-70',
                                )}
                              >
                                {item.title}
                              </p>
                            </Link>
                          )}
                        </div>
                      );
                    })}
                  </div>
                );
              })}
            </div>
          </div>
        </Card>
      ) : (
        /* Day View */
        <Card>
          <CardContent className="space-y-4 p-5">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-subtle pb-3">
              <div className="flex items-center gap-2">
                <CalendarIcon className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <h2 className="font-semibold text-ink">{periodHeading}</h2>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => openDailyDetail(anchorDateStr)}
              >
                Buka Detail Harian Penuh
              </Button>
            </div>

            {items.length === 0 ? (
              <p className="py-10 text-center text-sm text-ink-secondary">
                Tidak ada aktivitas terjadwal pada tanggal ini sesuai filter aktif.
              </p>
            ) : (
              <div className="space-y-2.5">
                {items.map((item) => {
                  const canToggle =
                    item.activity_type === 'habit_occurrence' ||
                    (item.source_type === 'task' && item.activity_type === 'deadline_marker');
                  const content = (
                    <>
                      <div className="flex min-w-0 items-start gap-3">
                        <span
                          className="mt-1.5 h-3 w-3 shrink-0 rounded-full"
                          style={{ backgroundColor: item.color_hex }}
                        />
                        <div className="min-w-0 space-y-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-mono text-xs font-semibold tabular-nums text-burgundy">
                              {item.is_all_day ? (
                                'Seharian'
                              ) : (
                                <span className="inline-flex items-center gap-1">
                                  <Clock className="h-3 w-3" />
                                  {item.start_time}
                                  {item.end_time ? ` – ${item.end_time}` : ''}
                                </span>
                              )}
                            </span>
                            <p
                              className={cn(
                                'font-semibold text-ink',
                                item.status === 'completed' && 'line-through opacity-75',
                              )}
                            >
                              {item.title}
                            </p>
                            {item.is_recurring && (
                              <Badge variant="outline" className="gap-1 text-[10px] text-burgundy">
                                <Repeat className="h-2.5 w-2.5" strokeWidth={1.75} />
                                Berulang
                              </Badge>
                            )}
                          </div>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                            {item.subtitle && <span>{item.subtitle}</span>}
                            {item.location && (
                              <span className="inline-flex items-center gap-1">
                                <MapPin className="h-3 w-3" />
                                {item.location}
                              </span>
                            )}
                          </div>
                        </div>
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        {canToggle ? (
                          <CalendarStatusButton item={item} />
                        ) : (
                          <Badge variant="outline" className="shrink-0 capitalize">
                            {item.status.replace('_', ' ')}
                          </Badge>
                        )}
                      </div>
                    </>
                  );

                  return item.is_recurring ? (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => setRecurringActionItem(item)}
                      className="flex w-full items-start justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3.5 text-left transition-colors hover:bg-canvas"
                    >
                      {content}
                    </button>
                  ) : (
                    <Link
                      key={item.id}
                      to={item.href}
                      className="flex items-start justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3.5 transition-colors hover:bg-canvas"
                    >
                      {content}
                    </Link>
                  );
                })}
              </div>
            )}
          </CardContent>
        </Card>
      )}

      <PersonalEventModal
        open={personalModalOpen}
        onOpenChange={setPersonalModalOpen}
        defaultDate={anchorDateStr}
        defaultCategoryId={categoryId}
      />

      <RecurringActionDialog
        open={Boolean(recurringActionItem)}
        onOpenChange={(open) => {
          if (!open) setRecurringActionItem(null);
        }}
        item={recurringActionItem}
      />
    </div>
  );
}
