import * as React from 'react';
import { toast } from 'sonner';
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
import { Textarea } from '@/components/ui/textarea';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  DAY_OF_WEEK_OPTIONS,
  useCreateCourse,
  useUpdateCourse,
  type CourseDTO,
  type DayOfWeek,
} from '@/lib/api/courses';
import { ApiError } from '@/lib/api/client';

const COURSE_SWATCHES = [
  '#5B2633',
  '#7773A3',
  '#51847C',
  '#738C78',
  '#A9824C',
  '#94576D',
  '#4F6D7A',
];

interface CourseFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  course?: CourseDTO | null;
}

export function CourseFormDialog({ open, onOpenChange, course }: CourseFormDialogProps) {
  const createCourse = useCreateCourse();
  const updateCourse = useUpdateCourse();
  const isEditing = Boolean(course);

  const [title, setTitle] = React.useState('');
  const [dayOfWeek, setDayOfWeek] = React.useState<DayOfWeek>('monday');
  const [startTime, setStartTime] = React.useState('08:00');
  const [endTime, setEndTime] = React.useState('10:00');
  const [lecturer, setLecturer] = React.useState('');
  const [room, setRoom] = React.useState('');
  const [classCode, setClassCode] = React.useState('');
  const [colorHex, setColorHex] = React.useState('#7773A3');
  const [notes, setNotes] = React.useState('');

  React.useEffect(() => {
    if (!open) return;
    if (course) {
      setTitle(course.title);
      setDayOfWeek(course.day_of_week);
      setStartTime(course.start_time || '08:00');
      setEndTime(course.end_time || '10:00');
      setLecturer(course.lecturer ?? '');
      setRoom(course.room ?? '');
      setClassCode(course.class_code ?? '');
      setColorHex(course.color_hex ?? '#7773A3');
      setNotes(course.notes ?? '');
    } else {
      setTitle('');
      setDayOfWeek('monday');
      setStartTime('08:00');
      setEndTime('10:00');
      setLecturer('');
      setRoom('');
      setClassCode('');
      setColorHex('#7773A3');
      setNotes('');
    }
  }, [open, course]);

  const isPending = createCourse.isPending || updateCourse.isPending;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!title.trim()) {
      toast.error('Nama mata kuliah wajib diisi.');
      return;
    }

    const payload = {
      title: title.trim(),
      day_of_week: dayOfWeek,
      start_time: startTime,
      end_time: endTime,
      lecturer: lecturer.trim() || null,
      room: room.trim() || null,
      class_code: classCode.trim() || null,
      color_hex: colorHex,
      notes: notes.trim() || null,
    };

    try {
      if (course) {
        await updateCourse.mutateAsync({ id: course.id, data: payload });
        toast.success('Mata kuliah diperbarui.');
      } else {
        await createCourse.mutateAsync(payload);
        toast.success('Mata kuliah ditambahkan.');
      }
      onOpenChange(false);
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.details[0]?.message ?? err.message);
      } else {
        toast.error('Gagal menyimpan mata kuliah.');
      }
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="font-display text-2xl font-normal">
            {isEditing ? 'Ubah Mata Kuliah' : 'Tambah Mata Kuliah'}
          </DialogTitle>
          <DialogDescription>
            Nama, hari, dan jam kuliah wajib diisi. Dosen pengampu & ruangan dapat dilengkapi kapan saja.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="course-title">Nama Mata Kuliah *</Label>
            <Input
              id="course-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Contoh: Algoritma & Struktur Data"
              required
            />
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="space-y-1.5">
              <Label>Hari Kuliah *</Label>
              <Select value={dayOfWeek} onValueChange={(v) => setDayOfWeek(v as DayOfWeek)}>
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
              <Label htmlFor="course-start">Jam Mulai *</Label>
              <Input
                id="course-start"
                type="time"
                value={startTime}
                onChange={(e) => setStartTime(e.target.value)}
                className="font-mono tabular-nums"
                required
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="course-end">Jam Selesai *</Label>
              <Input
                id="course-end"
                type="time"
                value={endTime}
                onChange={(e) => setEndTime(e.target.value)}
                className="font-mono tabular-nums"
                required
              />
            </div>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="course-lecturer">Dosen Pengampu</Label>
              <Input
                id="course-lecturer"
                value={lecturer}
                onChange={(e) => setLecturer(e.target.value)}
                placeholder="Opsional"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="course-room">Ruang / Link Kelas</Label>
              <Input
                id="course-room"
                value={room}
                onChange={(e) => setRoom(e.target.value)}
                placeholder="Contoh: R.304 / Zoom"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="course-code">Kode / Kelas</Label>
              <Input
                id="course-code"
                value={classCode}
                onChange={(e) => setClassCode(e.target.value)}
                placeholder="Contoh: IF-201 / Kelas A"
              />
            </div>
            <div className="space-y-1.5">
              <Label>Warna Identitas</Label>
              <div className="flex h-10 items-center gap-2">
                {COURSE_SWATCHES.map((hex) => (
                  <button
                    key={hex}
                    type="button"
                    onClick={() => setColorHex(hex)}
                    aria-label={`Pilih warna ${hex}`}
                    className={`h-6 w-6 rounded-full border transition-transform ${
                      colorHex === hex ? 'scale-110 ring-2 ring-burgundy ring-offset-2 ring-offset-surface' : 'border-subtle'
                    }`}
                    style={{ backgroundColor: hex }}
                  />
                ))}
              </div>
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="course-notes">Catatan Mata Kuliah</Label>
            <Textarea
              id="course-notes"
              rows={2}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="Kontrak perkuliahan, bobot nilai, atau info penting lainnya..."
            />
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? 'Menyimpan...' : isEditing ? 'Simpan Perubahan' : 'Simpan Mata Kuliah'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
