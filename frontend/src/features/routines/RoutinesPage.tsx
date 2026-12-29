import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  CalendarClock,
  Clock,
  CopyPlus,
  MapPin,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { CATEGORY_COLOR_PRESETS, useCategories } from '@/lib/api/categories';
import { DAY_OF_WEEK_OPTIONS, type DayOfWeek, getDayOfWeekLabel } from '@/lib/api/courses';
import {
  ROUTINE_TYPE_OPTIONS,
  type RoutineType,
  type WeeklyRoutineDTO,
  useCopyRoutineToTask,
  useCreateRoutine,
  useDeleteRoutine,
  useRoutines,
  useUpdateRoutine,
} from '@/lib/api/routines';
import { cn } from '@/lib/utils';

interface RoutineFormState {
  title: string;
  day_of_week: DayOfWeek;
  start_time: string;
  end_time: string;
  location: string;
  routine_type: RoutineType;
  category_id: string;
  color_hex: string;
  description: string;
}

const DEFAULT_FORM: RoutineFormState = {
  title: '',
  day_of_week: 'monday',
  start_time: '07:00',
  end_time: '08:00',
  location: '',
  routine_type: 'personal',
  category_id: 'none',
  color_hex: '#738C78',
  description: '',
};

function getTodayDayOfWeek(): DayOfWeek {
  const jsDay = new Date().getDay(); // 0=Sunday .. 6=Saturday
  const map: DayOfWeek[] = [
    'sunday',
    'monday',
    'tuesday',
    'wednesday',
    'thursday',
    'friday',
    'saturday',
  ];
  return map[jsDay] ?? 'monday';
}

function getLocalTodayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export function RoutinesPage() {
  const [dayFilter, setDayFilter] = useState<'all' | DayOfWeek>('all');
  const [typeFilter, setTypeFilter] = useState<'all' | RoutineType>('all');

  const [formOpen, setFormOpen] = useState(false);
  const [editingRoutine, setEditingRoutine] = useState<WeeklyRoutineDTO | null>(null);
  const [form, setForm] = useState<RoutineFormState>(DEFAULT_FORM);
  const [deleteTarget, setDeleteTarget] = useState<WeeklyRoutineDTO | null>(null);

  const todayDay = useMemo(() => getTodayDayOfWeek(), []);

  const { data: routines = [], isLoading } = useRoutines(dayFilter, typeFilter);
  const { data: categories = [] } = useCategories();

  const createRoutine = useCreateRoutine();
  const updateRoutine = useUpdateRoutine();
  const deleteRoutine = useDeleteRoutine();
  const copyToTask = useCopyRoutineToTask();

  const groupedByDay = useMemo(() => {
    const daysToRender =
      dayFilter === 'all'
        ? DAY_OF_WEEK_OPTIONS
        : DAY_OF_WEEK_OPTIONS.filter((d) => d.value === dayFilter);

    return daysToRender.map((day) => ({
      ...day,
      items: routines
        .filter((r) => r.day_of_week === day.value)
        .sort((a, b) => a.start_time.localeCompare(b.start_time)),
    }));
  }, [routines, dayFilter]);

  const openCreateModal = (presetDay?: DayOfWeek) => {
    setEditingRoutine(null);
    setForm({
      ...DEFAULT_FORM,
      day_of_week: presetDay ?? (dayFilter === 'all' ? todayDay : dayFilter),
    });
    setFormOpen(true);
  };

  const openEditModal = (routine: WeeklyRoutineDTO) => {
    setEditingRoutine(routine);
    setForm({
      title: routine.title,
      day_of_week: routine.day_of_week,
      start_time: routine.start_time.slice(0, 5),
      end_time: routine.end_time.slice(0, 5),
      location: routine.location ?? '',
      routine_type: routine.routine_type,
      category_id: routine.category_id ?? 'none',
      color_hex: routine.color_hex || '#738C78',
      description: routine.description ?? '',
    });
    setFormOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = form.title.trim();
    if (!title) {
      toast.error('Judul rutinitas wajib diisi');
      return;
    }
    if (!form.start_time || !form.end_time || form.end_time <= form.start_time) {
      toast.error('Jam selesai harus lebih lambat dari jam mulai');
      return;
    }

    const payload = {
      title,
      day_of_week: form.day_of_week,
      start_time: form.start_time,
      end_time: form.end_time,
      location: form.location.trim() || null,
      routine_type: form.routine_type,
      category_id: form.category_id === 'none' ? null : form.category_id,
      color_hex: form.color_hex,
      description: form.description.trim() || null,
    };

    try {
      if (editingRoutine) {
        await updateRoutine.mutateAsync({ id: editingRoutine.id, data: payload });
        toast.success('Rutinitas diperbarui');
      } else {
        await createRoutine.mutateAsync(payload);
        toast.success('Rutinitas mingguan ditambahkan');
      }
      setFormOpen(false);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyimpan rutinitas');
    }
  };

  const handleCopyToTask = async (routine: WeeklyRoutineDTO) => {
    try {
      const task = await copyToTask.mutateAsync({
        id: routine.id,
        due_date: getLocalTodayISO(),
      });
      toast.success('Disalin ke daftar tugas hari ini', {
        description: task.title,
        action: (
          <Link
            to={`/tasks/${task.id}`}
            className="rounded-md bg-burgundy px-2.5 py-1 text-xs font-medium text-[#FFFDF9]"
          >
            Buka Tugas
          </Link>
        ),
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal menyalin rutinitas ke tugas');
    }
  };

  return (
    <div className="mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6">
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="font-display text-3xl text-ink">Rutinitas Mingguan</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Blok jadwal tetap mingguan di luar jam kuliah. Salin ke tugas harian kapan saja saat perlu pelacakan eksekusi.
          </p>
        </div>
        <Button onClick={() => openCreateModal()} className="shrink-0">
          <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
          Tambah Rutinitas
        </Button>
      </div>

      {/* Filters */}
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-1.5">
          <Button
            type="button"
            size="sm"
            variant={dayFilter === 'all' ? 'default' : 'ghost'}
            onClick={() => setDayFilter('all')}
          >
            Semua Hari
          </Button>
          {DAY_OF_WEEK_OPTIONS.map((d) => (
            <Button
              key={d.value}
              type="button"
              size="sm"
              variant={dayFilter === d.value ? 'default' : 'ghost'}
              onClick={() => setDayFilter(d.value)}
              className={cn(d.value === todayDay && dayFilter !== d.value && 'text-burgundy font-semibold')}
            >
              {d.short}
            </Button>
          ))}
        </div>

        <Select
          value={typeFilter}
          onValueChange={(val: 'all' | RoutineType) => setTypeFilter(val)}
        >
          <SelectTrigger className="w-full sm:w-48">
            <SelectValue placeholder="Filter Jenis" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">Semua Jenis</SelectItem>
            {ROUTINE_TYPE_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Weekly Schedule List */}
      {isLoading ? (
        <div className="space-y-4">
          <Skeleton className="h-28 w-full rounded-xl" />
          <Skeleton className="h-28 w-full rounded-xl" />
        </div>
      ) : routines.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <CalendarClock className="h-10 w-10 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-base font-medium text-ink">
              Belum ada rutinitas mingguan
            </p>
            <p className="mt-1 max-w-sm text-sm text-ink-secondary">
              Tambahkan jadwal tetap seperti olahraga pagi, ibadah rutin, atau waktu belajar mandiri.
            </p>
            <Button onClick={() => openCreateModal()} variant="outline" className="mt-4">
              <Plus className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
              Tambah Rutinitas Pertama
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-6">
          {groupedByDay.map((group) => {
            if (dayFilter === 'all' && group.items.length === 0) {
              return null;
            }
            const isToday = group.value === todayDay;
            return (
              <section key={group.value} className="space-y-2.5">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <h2 className="text-sm font-semibold uppercase tracking-wider text-ink">
                      {group.label}
                    </h2>
                    {isToday && <Badge variant="gold">Hari Ini</Badge>}
                    <span className="font-mono text-xs tabular-nums text-ink-secondary">
                      ({group.items.length})
                    </span>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => openCreateModal(group.value)}
                  >
                    <Plus className="mr-1 h-3.5 w-3.5" />
                    Tambah di {group.label}
                  </Button>
                </div>

                {group.items.length === 0 ? (
                  <Card>
                    <CardContent className="py-6 text-center text-sm text-ink-secondary">
                      Belum ada rutinitas di hari {getDayOfWeekLabel(group.value)}.
                    </CardContent>
                  </Card>
                ) : (
                  <div className="space-y-2.5">
                    {group.items.map((routine) => {
                      const typeLabel =
                        ROUTINE_TYPE_OPTIONS.find((t) => t.value === routine.routine_type)?.label ??
                        routine.routine_type;
                      const missingLocation = !routine.location || routine.location.trim() === '';

                      return (
                        <Card key={routine.id} className="overflow-hidden transition-colors duration-150">
                          <div className="flex">
                            <div
                              className="w-1.5 shrink-0"
                              style={{ backgroundColor: routine.color_hex || '#738C78' }}
                            />
                            <CardContent className="flex flex-1 flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
                              <div className="min-w-0 space-y-1.5">
                                <div className="flex flex-wrap items-center gap-2">
                                  <span className="inline-flex items-center gap-1 font-mono text-xs font-semibold tabular-nums text-burgundy">
                                    <Clock className="h-3.5 w-3.5" strokeWidth={1.75} />
                                    {routine.start_time.slice(0, 5)} – {routine.end_time.slice(0, 5)}
                                  </span>
                                  <h3 className="text-base font-semibold text-ink">
                                    {routine.title}
                                  </h3>
                                  <Badge variant="secondary">{typeLabel}</Badge>
                                  {routine.category_name && (
                                    <Badge variant="outline">{routine.category_name}</Badge>
                                  )}
                                  <SoftIncompleteBadge
                                    show={missingLocation}
                                    label="Lokasi kosong"
                                  />
                                </div>

                                <div className="flex flex-wrap items-center gap-3 text-xs text-ink-secondary">
                                  {routine.location ? (
                                    <span className="inline-flex items-center gap-1">
                                      <MapPin className="h-3.5 w-3.5" strokeWidth={1.75} />
                                      {routine.location}
                                    </span>
                                  ) : (
                                    <span className="inline-flex items-center gap-1 italic">
                                      <MapPin className="h-3.5 w-3.5" strokeWidth={1.75} />
                                      Lokasi belum diisi
                                    </span>
                                  )}
                                </div>

                                {routine.description && (
                                  <p className="text-sm text-ink-secondary">{routine.description}</p>
                                )}
                              </div>

                              <div className="flex flex-wrap items-center gap-1.5 sm:shrink-0">
                                <Button
                                  type="button"
                                  size="sm"
                                  variant="outline"
                                  disabled={copyToTask.isPending}
                                  onClick={() => void handleCopyToTask(routine)}
                                >
                                  <CopyPlus className="mr-1.5 h-3.5 w-3.5" strokeWidth={1.75} />
                                  + Jadikan Task Hari Ini
                                </Button>
                                <Button
                                  type="button"
                                  size="sm"
                                  variant="ghost"
                                  onClick={() => openEditModal(routine)}
                                  aria-label="Edit rutinitas"
                                >
                                  <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                                </Button>
                                <Button
                                  type="button"
                                  size="sm"
                                  variant="ghost"
                                  className="text-danger hover:text-danger"
                                  onClick={() => setDeleteTarget(routine)}
                                  aria-label="Hapus rutinitas"
                                >
                                  <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                                </Button>
                              </div>
                            </CardContent>
                          </div>
                        </Card>
                      );
                    })}
                  </div>
                )}
              </section>
            );
          })}
        </div>
      )}

      {/* Create / Edit Routine Modal */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {editingRoutine ? 'Edit Rutinitas Mingguan' : 'Rutinitas Mingguan Baru'}
            </DialogTitle>
            <DialogDescription>
              Field bertanda <span className="text-danger">*</span> wajib diisi. Mengosongkan lokasi akan menampilkan badge pengingat halus.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={(e) => void handleSave(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="routine-title">
                Nama Rutinitas <span className="text-danger">*</span>
              </Label>
              <Input
                id="routine-title"
                value={form.title}
                onChange={(e) => setForm((p) => ({ ...p, title: e.target.value }))}
                placeholder="Mis. Jogging Pagi"
                required
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-3">
              <div className="space-y-1.5">
                <Label>
                  Hari <span className="text-danger">*</span>
                </Label>
                <Select
                  value={form.day_of_week}
                  onValueChange={(val: DayOfWeek) =>
                    setForm((p) => ({ ...p, day_of_week: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {DAY_OF_WEEK_OPTIONS.map((d) => (
                      <SelectItem key={d.value} value={d.value}>
                        {d.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="routine-start">
                  Jam Mulai <span className="text-danger">*</span>
                </Label>
                <Input
                  id="routine-start"
                  type="time"
                  value={form.start_time}
                  onChange={(e) => setForm((p) => ({ ...p, start_time: e.target.value }))}
                  className="font-mono tabular-nums"
                  required
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="routine-end">
                  Jam Selesai <span className="text-danger">*</span>
                </Label>
                <Input
                  id="routine-end"
                  type="time"
                  value={form.end_time}
                  onChange={(e) => setForm((p) => ({ ...p, end_time: e.target.value }))}
                  className="font-mono tabular-nums"
                  required
                />
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Jenis Rutinitas</Label>
                <Select
                  value={form.routine_type}
                  onValueChange={(val: RoutineType) =>
                    setForm((p) => ({ ...p, routine_type: val }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {ROUTINE_TYPE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label>Kategori (opsional)</Label>
                <Select
                  value={form.category_id}
                  onValueChange={(val) => setForm((p) => ({ ...p, category_id: val }))}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih kategori" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Kategori</SelectItem>
                    {categories.map((cat) => (
                      <SelectItem key={cat.id} value={cat.id}>
                        {cat.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="routine-location">Lokasi (disarankan)</Label>
              <Input
                id="routine-location"
                value={form.location}
                onChange={(e) => setForm((p) => ({ ...p, location: e.target.value }))}
                placeholder="Mis. Taman Kota / Ruang Baca"
              />
            </div>

            <div className="space-y-2">
              <Label>Warna Penanda</Label>
              <div className="flex flex-wrap items-center gap-2">
                {CATEGORY_COLOR_PRESETS.map((preset) => (
                  <button
                    key={preset.hex}
                    type="button"
                    onClick={() => setForm((p) => ({ ...p, color_hex: preset.hex }))}
                    className={cn(
                      'h-7 w-7 rounded-full border transition-transform',
                      form.color_hex.toLowerCase() === preset.hex.toLowerCase()
                        ? 'scale-110 border-ink ring-2 ring-burgundy/40'
                        : 'border-subtle',
                    )}
                    style={{ backgroundColor: preset.hex }}
                    title={preset.label}
                    aria-label={preset.label}
                  />
                ))}
                <Input
                  type="color"
                  value={form.color_hex}
                  onChange={(e) => setForm((p) => ({ ...p, color_hex: e.target.value }))}
                  className="h-8 w-12 cursor-pointer p-1"
                  aria-label="Pilih warna kustom"
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="routine-desc">Deskripsi (opsional)</Label>
              <Textarea
                id="routine-desc"
                rows={2}
                value={form.description}
                onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
                placeholder="Catatan singkat rutinitas..."
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createRoutine.isPending || updateRoutine.isPending}
              >
                {editingRoutine ? 'Simpan Perubahan' : 'Simpan Rutinitas'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Delete Confirmation */}
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Hapus Rutinitas?"
        description={`Rutinitas "${deleteTarget?.title ?? ''}" akan dihapus dari jadwal mingguan. Tugas yang sudah pernah disalin tidak ikut terhapus.`}
        confirmLabel="Hapus Rutinitas"
        destructive
        loading={deleteRoutine.isPending}
        onConfirm={async () => {
          if (!deleteTarget) return;
          try {
            await deleteRoutine.mutateAsync(deleteTarget.id);
            toast.success('Rutinitas dihapus');
            setDeleteTarget(null);
          } catch (err) {
            toast.error(err instanceof Error ? err.message : 'Gagal menghapus rutinitas');
          }
        }}
      />
    </div>
  );
}
