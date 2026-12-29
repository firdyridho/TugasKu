import { useEffect, useState } from 'react';
import { Calendar as CalendarIcon, Clock, MapPin, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Button } from '@/components/ui/button';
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
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { EntityReminderCard } from '@/components/common/EntityReminderCard';
import { RecurrenceFields } from '@/components/common/RecurrenceFields';
import { ApiError } from '@/lib/api/client';
import { useCategories } from '@/lib/api/categories';
import { DEFAULT_RECURRENCE_INPUT, type RecurrenceRuleInput } from '@/lib/api/recurrence';
import {
  type PersonalEventDTO,
  useCreatePersonalEvent,
  useDeletePersonalEvent,
  useUpdatePersonalEvent,
} from '@/lib/api/calendar';

interface PersonalEventModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  defaultDate: string;
  defaultCategoryId?: string;
  editingEvent?: PersonalEventDTO | null;
}

function isoToLocalDateAndTime(iso?: string | null): { date: string; time: string } {
  if (!iso) return { date: '', time: '09:00' };
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return { date: '', time: '09:00' };
  const yyyy = d.getFullYear();
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mi = String(d.getMinutes()).padStart(2, '0');
  return { date: `${yyyy}-${mm}-${dd}`, time: `${hh}:${mi}` };
}

export function PersonalEventModal({
  open,
  onOpenChange,
  defaultDate,
  defaultCategoryId,
  editingEvent,
}: PersonalEventModalProps) {
  const { data: categories = [] } = useCategories();
  const createEvent = useCreatePersonalEvent();
  const updateEvent = useUpdatePersonalEvent();
  const deleteEvent = useDeletePersonalEvent();

  const [title, setTitle] = useState('');
  const [categoryId, setCategoryId] = useState('none');
  const [isAllDay, setIsAllDay] = useState(false);
  const [eventDate, setEventDate] = useState(defaultDate);
  const [startTime, setStartTime] = useState('09:00');
  const [endTime, setEndTime] = useState('10:00');
  const [location, setLocation] = useState('');
  const [description, setDescription] = useState('');
  const [recurrenceEnabled, setRecurrenceEnabled] = useState(false);
  const [recurrenceInput, setRecurrenceInput] = useState<RecurrenceRuleInput>(DEFAULT_RECURRENCE_INPUT);
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false);

  useEffect(() => {
    if (!open) return;
    if (editingEvent) {
      setTitle(editingEvent.title);
      setCategoryId(editingEvent.category_id ?? 'none');
      setIsAllDay(editingEvent.is_all_day);
      if (editingEvent.is_all_day) {
        setEventDate(editingEvent.event_date ?? defaultDate);
        setStartTime('09:00');
        setEndTime('10:00');
      } else {
        const s = isoToLocalDateAndTime(editingEvent.start_at);
        const e = isoToLocalDateAndTime(editingEvent.end_at);
        setEventDate(s.date || defaultDate);
        setStartTime(s.time || '09:00');
        setEndTime(e.time || '10:00');
      }
      setLocation(editingEvent.location ?? '');
      setDescription(editingEvent.description ?? '');
      if (editingEvent.recurrence_rule) {
        setRecurrenceEnabled(true);
        setRecurrenceInput({
          frequency: editingEvent.recurrence_rule.frequency,
          interval_count: editingEvent.recurrence_rule.interval_count,
          weekdays: editingEvent.recurrence_rule.weekdays,
          day_of_month: editingEvent.recurrence_rule.day_of_month ?? null,
          end_type: editingEvent.recurrence_rule.end_type,
          until_date: editingEvent.recurrence_rule.until_date ?? null,
          max_occurrences: editingEvent.recurrence_rule.max_occurrences ?? null,
        });
      } else {
        setRecurrenceEnabled(false);
        setRecurrenceInput(DEFAULT_RECURRENCE_INPUT);
      }
    } else {
      setTitle('');
      setCategoryId(defaultCategoryId ?? 'none');
      setIsAllDay(false);
      setEventDate(defaultDate);
      setStartTime('09:00');
      setEndTime('10:00');
      setLocation('');
      setDescription('');
      setRecurrenceEnabled(false);
      setRecurrenceInput(DEFAULT_RECURRENCE_INPUT);
    }
  }, [open, editingEvent, defaultDate, defaultCategoryId]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) {
      toast.error('Judul acara wajib diisi.');
      return;
    }
    if (!eventDate) {
      toast.error('Tanggal acara wajib diisi.');
      return;
    }

    let startAtISO: string | null = null;
    let endAtISO: string | null = null;

    if (!isAllDay) {
      if (!startTime || !endTime || endTime <= startTime) {
        toast.error('Jam selesai harus lebih lambat dari jam mulai.');
        return;
      }
      const startObj = new Date(`${eventDate}T${startTime}:00`);
      const endObj = new Date(`${eventDate}T${endTime}:00`);
      if (Number.isNaN(startObj.getTime()) || Number.isNaN(endObj.getTime())) {
        toast.error('Format tanggal atau jam tidak valid.');
        return;
      }
      startAtISO = startObj.toISOString();
      endAtISO = endObj.toISOString();
    }

    try {
      if (editingEvent) {
        await updateEvent.mutateAsync({
          id: editingEvent.id,
          data: {
            title: trimmed,
            category_id: categoryId === 'none' ? undefined : categoryId,
            clear_category: categoryId === 'none',
            is_all_day: isAllDay,
            event_date: isAllDay ? eventDate : null,
            start_at: startAtISO,
            end_at: endAtISO,
            location: location.trim() || '',
            description: description.trim() || '',
            recurrence: recurrenceEnabled ? recurrenceInput : null,
          },
        });
        toast.success('Acara pribadi diperbarui.');
      } else {
        await createEvent.mutateAsync({
          title: trimmed,
          category_id: categoryId === 'none' ? null : categoryId,
          is_all_day: isAllDay,
          event_date: isAllDay ? eventDate : null,
          start_at: startAtISO,
          end_at: endAtISO,
          location: location.trim() || null,
          description: description.trim() || null,
          recurrence: recurrenceEnabled ? recurrenceInput : null,
        });
        toast.success('Acara pribadi ditambahkan ke kalender.');
      }
      onOpenChange(false);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan acara pribadi.');
    }
  };

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl">
              {editingEvent ? 'Edit Acara Pribadi' : 'Acara Pribadi Baru'}
            </DialogTitle>
            <DialogDescription>
              Catat agenda personal di luar tugas atau jadwal kuliah agar kalender mencerminkan waktumu seutuhnya.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="pe-title">
                Judul Acara <span className="text-danger">*</span>
              </Label>
              <Input
                id="pe-title"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Mis. Makan Malam Keluarga / Cek Kesehatan"
                required
              />
            </div>

            <div className="flex items-center justify-between rounded-lg border border-subtle bg-canvas px-3 py-2.5">
              <div>
                <p className="text-sm font-medium text-ink">Acara Seharian (All-Day)</p>
                <p className="text-xs text-ink-secondary">
                  Aktifkan bila acara tidak memiliki jam mulai dan selesai khusus.
                </p>
              </div>
              <Switch checked={isAllDay} onCheckedChange={setIsAllDay} />
            </div>

            <div className="grid gap-3 sm:grid-cols-3">
              <div className={isAllDay ? 'space-y-1.5 sm:col-span-3' : 'space-y-1.5'}>
                <Label htmlFor="pe-date" className="flex items-center gap-1.5">
                  <CalendarIcon className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Tanggal <span className="text-danger">*</span></span>
                </Label>
                <Input
                  id="pe-date"
                  type="date"
                  value={eventDate}
                  onChange={(e) => setEventDate(e.target.value)}
                  className="font-mono tabular-nums"
                  required
                />
              </div>

              {!isAllDay && (
                <>
                  <div className="space-y-1.5">
                    <Label htmlFor="pe-start" className="flex items-center gap-1.5">
                      <Clock className="h-3.5 w-3.5" strokeWidth={1.75} />
                      <span>Mulai <span className="text-danger">*</span></span>
                    </Label>
                    <Input
                      id="pe-start"
                      type="time"
                      value={startTime}
                      onChange={(e) => setStartTime(e.target.value)}
                      className="font-mono tabular-nums"
                      required
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="pe-end">
                      Selesai <span className="text-danger">*</span>
                    </Label>
                    <Input
                      id="pe-end"
                      type="time"
                      value={endTime}
                      onChange={(e) => setEndTime(e.target.value)}
                      className="font-mono tabular-nums"
                      required
                    />
                  </div>
                </>
              )}
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Kategori (opsional)</Label>
                <Select value={categoryId} onValueChange={setCategoryId}>
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih kategori" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tanpa Kategori</SelectItem>
                    {categories.map((cat) => (
                      <SelectItem key={cat.id} value={cat.id}>
                        <span className="inline-flex items-center gap-2">
                          <span
                            className="inline-block h-2.5 w-2.5 rounded-full"
                            style={{ backgroundColor: cat.color_hex }}
                          />
                          <span>{cat.name}</span>
                        </span>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="pe-location" className="flex items-center gap-1.5">
                  <MapPin className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Lokasi (opsional)</span>
                </Label>
                <Input
                  id="pe-location"
                  value={location}
                  onChange={(e) => setLocation(e.target.value)}
                  placeholder="Mis. Rumah / Kafe"
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="pe-desc">Catatan (opsional)</Label>
              <Textarea
                id="pe-desc"
                rows={2}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Detail singkat atau persiapan yang dibutuhkan..."
              />
            </div>

            <RecurrenceFields
              enabled={recurrenceEnabled}
              onToggle={setRecurrenceEnabled}
              value={recurrenceInput}
              onChange={setRecurrenceInput}
            />

            {editingEvent && (
              <EntityReminderCard
                sourceType="personal_event"
                sourceId={editingEvent.id}
                targetLabel={editingEvent.title}
                hasAnchorTime={Boolean(editingEvent.start_at || editingEvent.event_date)}
                compact
              />
            )}

            <DialogFooter className="flex-col-reverse gap-2 sm:flex-row sm:justify-between">
              {editingEvent ? (
                <Button
                  type="button"
                  variant="ghost"
                  className="text-danger hover:text-danger"
                  onClick={() => setDeleteConfirmOpen(true)}
                >
                  <Trash2 className="mr-1.5 h-4 w-4" />
                  Hapus Acara
                </Button>
              ) : (
                <span />
              )}
              <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                  Batal
                </Button>
                <Button
                  type="submit"
                  disabled={createEvent.isPending || updateEvent.isPending}
                >
                  {editingEvent ? 'Simpan Perubahan' : 'Simpan Acara'}
                </Button>
              </div>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteConfirmOpen}
        onOpenChange={setDeleteConfirmOpen}
        title="Hapus Acara Pribadi?"
        description={`Acara "${editingEvent?.title ?? ''}" akan dihapus dari kalendermu.`}
        confirmLabel="Hapus Acara"
        destructive
        loading={deleteEvent.isPending}
        onConfirm={async () => {
          if (!editingEvent) return;
          try {
            await deleteEvent.mutateAsync(editingEvent.id);
            toast.success('Acara pribadi dihapus.');
            setDeleteConfirmOpen(false);
            onOpenChange(false);
          } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus acara.');
          }
        }}
      />
    </>
  );
}
