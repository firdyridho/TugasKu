import { useMemo, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import {
  ArrowLeft,
  Calendar as CalendarIcon,
  ChevronLeft,
  ChevronRight,
  Clock,
  ExternalLink,
  MapPin,
  Pencil,
  Plus,
  Repeat,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import {
  type CalendarFilters,
  type CalendarItemDTO,
  type CalendarViewMode,
  type PersonalEventDTO,
  useCalendarItems,
  useCalendarPreferences,
  usePersonalEvents,
} from '@/lib/api/calendar';
import { useCategories } from '@/lib/api/categories';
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

const WEEKDAY_NAMES_ID = [
  'Minggu',
  'Senin',
  'Selasa',
  'Rabu',
  'Kamis',
  'Jumat',
  'Sabtu',
];

function getTodayISO(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

function shiftDateISO(iso: string, delta: number): string {
  const [y, m, d] = iso.split('-').map(Number);
  const dt = new Date(y!, m! - 1, (d ?? 1) + delta);
  return `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`;
}

function formatDateHeading(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number);
  const dt = new Date(y!, m! - 1, d!);
  const wd = WEEKDAY_NAMES_ID[dt.getDay()] ?? '';
  const mn = MONTH_NAMES_ID[dt.getMonth()] ?? '';
  return `${wd}, ${dt.getDate()} ${mn} ${dt.getFullYear()}`;
}

export function CalendarDailyDetailPage() {
  const { date } = useParams<{ date: string }>();
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();

  const targetDate = date && /^\d{4}-\d{2}-\d{2}$/.test(date) ? date : getTodayISO();

  // Safe Return Context preserved across browser refresh via URL query string
  const fromParam = searchParams.get('from') === 'category' ? 'category' : 'general';
  const categoryIdParam = searchParams.get('category_id') ?? '';
  const rawView = searchParams.get('view') as CalendarViewMode | null;
  const viewParam: CalendarViewMode =
    rawView === 'day' || rawView === 'week' || rawView === 'month' ? rawView : 'month';

  const { data: prefs } = useCalendarPreferences();
  const { data: categories = [] } = useCategories();
  const { data: personalEvents = [] } = usePersonalEvents(targetDate, targetDate);

  const effectiveFilters: CalendarFilters = useMemo(() => {
    const base = prefs?.saved_filters ?? {};
    if (fromParam === 'category' && categoryIdParam) {
      return {
        ...base,
        category_ids: [categoryIdParam],
      };
    }
    return base;
  }, [prefs, fromParam, categoryIdParam]);

  const { data: items = [], isLoading } = useCalendarItems(
    targetDate,
    targetDate,
    effectiveFilters,
  );

  const [modalOpen, setModalOpen] = useState(false);
  const [editingEvent, setEditingEvent] = useState<PersonalEventDTO | null>(null);
  const [recurringActionItem, setRecurringActionItem] = useState<CalendarItemDTO | null>(null);

  const activeCategory = useMemo(
    () => categories.find((c) => c.id === categoryIdParam) ?? null,
    [categories, categoryIdParam],
  );

  const returnHref = useMemo(() => {
    const sp = new URLSearchParams();
    sp.set('view', viewParam);
    sp.set('date', targetDate);
    if (fromParam === 'category' && categoryIdParam) {
      return `/calendar/category/${categoryIdParam}?${sp.toString()}`;
    }
    return `/calendar?${sp.toString()}`;
  }, [fromParam, categoryIdParam, viewParam, targetDate]);

  const stepDay = (delta: number) => {
    const nextISO = shiftDateISO(targetDate, delta);
    const sp = new URLSearchParams();
    sp.set('from', fromParam);
    if (categoryIdParam) sp.set('category_id', categoryIdParam);
    sp.set('view', viewParam);
    navigate(`/calendar/day/${nextISO}?${sp.toString()}`);
  };

  const personalEventById = useMemo(() => {
    const m = new Map<string, PersonalEventDTO>();
    for (const ev of personalEvents) {
      m.set(ev.id, ev);
    }
    return m;
  }, [personalEvents]);

  const timedItems = useMemo(
    () => items.filter((i) => !i.is_all_day && i.start_time),
    [items],
  );
  const allDayItems = useMemo(
    () => items.filter((i) => i.is_all_day || !i.start_time),
    [items],
  );

  return (
    <div className="space-y-6">
      {/* Return Context Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Button asChild variant="outline" size="sm">
          <Link to={returnHref}>
            <ArrowLeft className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
            <span>
              {activeCategory
                ? `Kembali ke Kalender ${activeCategory.name}`
                : 'Kembali ke Kalender'}
            </span>
          </Link>
        </Button>

        <div className="flex items-center gap-1.5">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => stepDay(-1)}
            aria-label="Hari sebelumnya"
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <span className="font-mono text-xs font-semibold tabular-nums text-ink-secondary">
            {targetDate}
          </span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => stepDay(1)}
            aria-label="Hari berikutnya"
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="font-display text-3xl text-ink">{formatDateHeading(targetDate)}</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Ringkasan penuh jadwal berwaktu, deadline tugas, target milestone, dan kebiasaan hari ini.
          </p>
        </div>
        <Button
          type="button"
          onClick={() => {
            setEditingEvent(null);
            setModalOpen(true);
          }}
        >
          <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
          <span>Tambah Acara Pribadi</span>
        </Button>
      </div>

      {isLoading ? (
        <div className="space-y-4">
          <Skeleton className="h-40 w-full rounded-xl" />
          <Skeleton className="h-40 w-full rounded-xl" />
        </div>
      ) : items.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <CalendarIcon className="h-10 w-10 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-base font-medium text-ink">
              Hari ini masih lengang
            </p>
            <p className="mt-1 max-w-sm text-sm text-ink-secondary">
              Belum ada aktivitas terjadwal pada tanggal ini. Kamu bisa beristirahat atau menambahkan acara pribadi.
            </p>
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-6 lg:grid-cols-2">
          {/* Timed Schedule */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Clock className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <span>Jadwal Berwaktu ({timedItems.length})</span>
              </CardTitle>
              <CardDescription>
                Kelas kuliah, sesi kerja, rutinitas, agenda, dan acara berjam.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              {timedItems.length === 0 ? (
                <p className="py-6 text-center text-sm text-ink-secondary">
                  Tidak ada blok jadwal berwaktu.
                </p>
              ) : (
                timedItems.map((item) => {
                  const peObj =
                    item.source_type === 'personal_event'
                      ? personalEventById.get(item.source_id)
                      : undefined;
                  return (
                    <div
                      key={item.id}
                      className="flex items-start justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3.5"
                    >
                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span
                            className="h-2.5 w-2.5 shrink-0 rounded-full"
                            style={{ backgroundColor: item.color_hex }}
                          />
                          <span className="font-mono text-xs font-semibold tabular-nums text-burgundy">
                            {item.start_time}
                            {item.end_time ? ` – ${item.end_time}` : ''}
                          </span>
                          <span className="font-semibold text-ink">{item.title}</span>
                          {item.is_recurring && (
                            <Badge variant="outline" className="gap-1 text-[10px] text-burgundy">
                              <Repeat className="h-2.5 w-2.5" strokeWidth={1.75} />
                              Berulang
                            </Badge>
                          )}
                        </div>
                        {item.subtitle && (
                          <p className="text-xs text-ink-secondary">{item.subtitle}</p>
                        )}
                        {item.location && (
                          <p className="inline-flex items-center gap-1 text-xs text-ink-secondary">
                            <MapPin className="h-3 w-3" />
                            <span>{item.location}</span>
                          </p>
                        )}
                        {item.description && (
                          <p className="text-xs text-ink-secondary">{item.description}</p>
                        )}
                      </div>

                      <div className="flex shrink-0 items-center gap-1">
                        <CalendarStatusButton item={item} />
                        {item.is_recurring && (
                          <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            className="h-8 gap-1 px-2 text-xs"
                            onClick={() => setRecurringActionItem(item)}
                          >
                            <Repeat className="h-3 w-3" />
                            <span>Atur Seri</span>
                          </Button>
                        )}
                        {peObj ? (
                          <Button
                            type="button"
                            size="sm"
                            variant="ghost"
                            onClick={() => {
                              setEditingEvent(peObj);
                              setModalOpen(true);
                            }}
                            aria-label="Edit acara pribadi"
                          >
                            <Pencil className="h-3.5 w-3.5" />
                          </Button>
                        ) : (
                          <Button asChild size="sm" variant="ghost" aria-label="Buka sumber">
                            <Link to={item.href}>
                              <ExternalLink className="h-3.5 w-3.5" />
                            </Link>
                          </Button>
                        )}
                      </div>
                    </div>
                  );
                })
              )}
            </CardContent>
          </Card>

          {/* All-Day, Deadlines, Milestones, Habits */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <CalendarIcon className="h-4 w-4 text-gold" strokeWidth={1.75} />
                <span>Deadline, Milestone &amp; Seharian ({allDayItems.length})</span>
              </CardTitle>
              <CardDescription>
                Batas pengumpulan, target goal, kebiasaan terjadwal, dan agenda seharian.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              {allDayItems.length === 0 ? (
                <p className="py-6 text-center text-sm text-ink-secondary">
                  Tidak ada item seharian atau deadline di tanggal ini.
                </p>
              ) : (
                allDayItems.map((item) => {
                  const peObj =
                    item.source_type === 'personal_event'
                      ? personalEventById.get(item.source_id)
                      : undefined;
                  return (
                    <div
                      key={item.id}
                      className="flex items-start justify-between gap-3 rounded-lg border border-subtle bg-canvas/50 p-3.5"
                    >
                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span
                            className="h-2.5 w-2.5 shrink-0 rounded-full"
                            style={{ backgroundColor: item.color_hex }}
                          />
                          <span className="font-semibold text-ink">{item.title}</span>
                          <Badge variant="outline" className="text-[11px] capitalize">
                            {item.status.replace('_', ' ')}
                          </Badge>
                          {item.is_recurring && (
                            <Badge variant="outline" className="gap-1 text-[10px] text-burgundy">
                              <Repeat className="h-2.5 w-2.5" strokeWidth={1.75} />
                              Berulang
                            </Badge>
                          )}
                        </div>
                        {item.subtitle && (
                          <p className="text-xs text-ink-secondary">{item.subtitle}</p>
                        )}
                        {item.location && (
                          <p className="inline-flex items-center gap-1 text-xs text-ink-secondary">
                            <MapPin className="h-3 w-3" />
                            <span>{item.location}</span>
                          </p>
                        )}
                      </div>

                      <div className="flex shrink-0 items-center gap-1">
                        <CalendarStatusButton item={item} />
                        {item.is_recurring && (
                          <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            className="h-8 gap-1 px-2 text-xs"
                            onClick={() => setRecurringActionItem(item)}
                          >
                            <Repeat className="h-3 w-3" />
                            <span>Atur Seri</span>
                          </Button>
                        )}
                        {peObj ? (
                          <Button
                            type="button"
                            size="sm"
                            variant="ghost"
                            onClick={() => {
                              setEditingEvent(peObj);
                              setModalOpen(true);
                            }}
                            aria-label="Edit acara pribadi"
                          >
                            <Pencil className="h-3.5 w-3.5" />
                          </Button>
                        ) : (
                          <Button asChild size="sm" variant="ghost" aria-label="Buka sumber">
                            <Link to={item.href}>
                              <ExternalLink className="h-3.5 w-3.5" />
                            </Link>
                          </Button>
                        )}
                      </div>
                    </div>
                  );
                })
              )}
            </CardContent>
          </Card>
        </div>
      )}

      <PersonalEventModal
        open={modalOpen}
        onOpenChange={setModalOpen}
        defaultDate={targetDate}
        defaultCategoryId={categoryIdParam || undefined}
        editingEvent={editingEvent}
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
