import { useMemo, useState } from 'react';
import { Bell, BellRing, Clock, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { ApiError } from '@/lib/api/client';
import {
  type ReminderDTO,
  type ReminderSourceType,
  useCreateReminder,
  useDeleteReminder,
  useReminderPreferences,
  useReminders,
} from '@/lib/api/notifications';
import { cn } from '@/lib/utils';

interface EntityReminderCardProps {
  sourceType: ReminderSourceType;
  sourceId: string;
  targetLabel?: string;
  hasAnchorTime?: boolean;
  compact?: boolean;
}

const OFFSET_PRESETS = [
  { label: '15 mnt', minutes: 15 },
  { label: '30 mnt', minutes: 30 },
  { label: '1 jam', minutes: 60 },
  { label: '1 hari', minutes: 1440 },
] as const;

const STATUS_BADGES: Record<ReminderDTO['status'], { label: string; tone: 'gold' | 'success' | 'outline' | 'destructive' }> = {
  scheduled: { label: 'Terjadwal', tone: 'gold' },
  sent: { label: 'Terkirim', tone: 'success' },
  cancelled: { label: 'Dibatalkan', tone: 'outline' },
  failed: { label: 'Gagal', tone: 'destructive' },
};

function formatRemindAt(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function defaultCustomLocalValue(): string {
  const d = new Date(Date.now() + 60 * 60 * 1000);
  const yyyy = d.getFullYear();
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mi = String(d.getMinutes()).padStart(2, '0');
  return `${yyyy}-${mm}-${dd}T${hh}:${mi}`;
}

export function EntityReminderCard({
  sourceType,
  sourceId,
  targetLabel,
  hasAnchorTime = false,
  compact = false,
}: EntityReminderCardProps) {
  const { data: prefs } = useReminderPreferences(Boolean(sourceId));
  const { data, isLoading } = useReminders(
    { source_type: sourceType, source_id: sourceId, per_page: 20 },
    Boolean(sourceId),
  );
  const createReminder = useCreateReminder();
  const deleteReminder = useDeleteReminder();

  const [mode, setMode] = useState<'preset' | 'custom'>(hasAnchorTime ? 'preset' : 'custom');
  const [selectedOffset, setSelectedOffset] = useState<number>(prefs?.default_offset_minutes ?? 30);
  const [customDateTime, setCustomDateTime] = useState<string>(defaultCustomLocalValue);
  const [note, setNote] = useState('');

  const reminders = useMemo(() => data?.items ?? [], [data?.items]);
  const scheduledCount = reminders.filter((r) => r.status === 'scheduled').length;

  const targetPayload = () => {
    if (sourceType === 'task') return { task_id: sourceId };
    if (sourceType === 'exam') return { exam_id: sourceId };
    if (sourceType === 'org_agenda') return { org_agenda_id: sourceId };
    return { personal_event_id: sourceId };
  };

  const handleAdd = async (presetMinutes?: number) => {
    try {
      if (mode === 'preset' && hasAnchorTime) {
        await createReminder.mutateAsync({
          ...targetPayload(),
          offset_minutes: presetMinutes ?? selectedOffset,
          message: note.trim() || undefined,
        });
      } else {
        if (!customDateTime) {
          toast.error('Pilih tanggal dan jam pengingat terlebih dahulu.');
          return;
        }
        const dt = new Date(customDateTime);
        if (Number.isNaN(dt.getTime())) {
          toast.error('Format waktu pengingat tidak valid.');
          return;
        }
        await createReminder.mutateAsync({
          ...targetPayload(),
          remind_at: dt.toISOString(),
          message: note.trim() || undefined,
        });
      }
      setNote('');
      toast.success('Pengingat berhasil dijadwalkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menjadwalkan pengingat.');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteReminder.mutateAsync(id);
      toast.success('Pengingat dihapus.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus pengingat.');
    }
  };

  return (
    <div className={cn('rounded-xl border border-subtle bg-surface', compact ? 'p-3.5 space-y-3' : 'p-4 space-y-4')}>
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <BellRing className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
          <div>
            <p className="text-sm font-semibold text-ink">Pengingat In-App</p>
            {!compact && targetLabel && (
              <p className="text-xs text-ink-secondary">
                Notifikasi otomatis di lonceng untuk {targetLabel}.
              </p>
            )}
          </div>
        </div>
        {scheduledCount > 0 && (
          <Badge variant="gold" className="font-mono tabular-nums">
            {scheduledCount} aktif
          </Badge>
        )}
      </div>

      {hasAnchorTime && (
        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            onClick={() => setMode('preset')}
            className={cn(
              'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
              mode === 'preset'
                ? 'border-burgundy bg-burgundy/10 text-burgundy'
                : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
            )}
          >
            Sebelum Jadwal
          </button>
          <button
            type="button"
            onClick={() => setMode('custom')}
            className={cn(
              'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
              mode === 'custom'
                ? 'border-burgundy bg-burgundy/10 text-burgundy'
                : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
            )}
          >
            Waktu Khusus
          </button>
        </div>
      )}

      {mode === 'preset' && hasAnchorTime ? (
        <div className="space-y-2">
          <div className="flex flex-wrap gap-1.5">
            {OFFSET_PRESETS.map((preset) => (
              <Button
                key={preset.minutes}
                type="button"
                size="sm"
                variant={selectedOffset === preset.minutes ? 'default' : 'outline'}
                className="h-7 px-2.5 font-mono text-xs tabular-nums"
                disabled={createReminder.isPending}
                onClick={() => {
                  setSelectedOffset(preset.minutes);
                  void handleAdd(preset.minutes);
                }}
              >
                <Plus className="h-3 w-3" strokeWidth={1.75} />
                <span>-{preset.label}</span>
              </Button>
            ))}
          </div>
          <p className="text-[11px] text-ink-secondary">
            Ketuk salah satu tombol untuk menjadwalkan pengingat sebelum waktu target.
          </p>
        </div>
      ) : (
        <div className="space-y-2.5">
          <div className="space-y-1">
            <Label htmlFor={`rem-at-${sourceId}`} className="text-xs text-ink-secondary">
              Waktu Pengingat
            </Label>
            <Input
              id={`rem-at-${sourceId}`}
              type="datetime-local"
              value={customDateTime}
              onChange={(e) => setCustomDateTime(e.target.value)}
              className="h-9 font-mono text-xs tabular-nums"
            />
          </div>
          <div className="flex gap-2">
            <Input
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Catatan singkat pengingat (opsional)..."
              className="h-8 text-xs"
            />
            <Button
              type="button"
              size="sm"
              className="h-8 shrink-0 gap-1 px-3"
              disabled={createReminder.isPending}
              onClick={() => void handleAdd()}
            >
              <Bell className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Pasang</span>
            </Button>
          </div>
        </div>
      )}

      {isLoading ? (
        <p className="text-xs text-ink-secondary">Memuat daftar pengingat...</p>
      ) : reminders.length > 0 ? (
        <div className="space-y-1.5 border-t border-subtle pt-2.5">
          {reminders.map((rem) => {
            const st = STATUS_BADGES[rem.status];
            return (
              <div
                key={rem.id}
                className="flex items-center justify-between gap-2 rounded-lg border border-subtle bg-canvas/70 px-2.5 py-2"
              >
                <div className="min-w-0 space-y-0.5">
                  <div className="flex items-center gap-1.5">
                    <Clock className="h-3 w-3 shrink-0 text-ink-secondary" strokeWidth={1.75} />
                    <span className="truncate font-mono text-xs text-ink tabular-nums">
                      {formatRemindAt(rem.remind_at)}
                    </span>
                    <Badge variant={st.tone} className="px-1.5 py-0 text-[10px]">
                      {st.label}
                    </Badge>
                  </div>
                  {rem.message && (
                    <p className="truncate text-[11px] text-ink-secondary">{rem.message}</p>
                  )}
                </div>
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="h-7 w-7 shrink-0 text-ink-secondary hover:text-danger"
                  aria-label="Hapus pengingat"
                  disabled={deleteReminder.isPending}
                  onClick={() => void handleDelete(rem.id)}
                >
                  <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                </Button>
              </div>
            );
          })}
        </div>
      ) : (
        <p className="text-xs text-ink-secondary">Belum ada pengingat terpasang.</p>
      )}
    </div>
  );
}
