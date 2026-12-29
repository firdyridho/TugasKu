import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { CheckCircle2, ExternalLink, Pencil, Repeat, SkipForward } from 'lucide-react';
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
import type { CalendarItemDTO } from '@/lib/api/calendar';
import { ApiError } from '@/lib/api/client';
import {
  useOccurrenceAction,
  type OccurrenceActionKind,
  type OccurrenceActionScope,
} from '@/lib/api/recurrence';
import { cn } from '@/lib/utils';

interface RecurringActionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item: CalendarItemDTO | null;
}

export function RecurringActionDialog({
  open,
  onOpenChange,
  item,
}: RecurringActionDialogProps) {
  const occurrenceAction = useOccurrenceAction();

  const [scope, setScope] = useState<OccurrenceActionScope>('this_only');
  const [action, setAction] = useState<OccurrenceActionKind>('complete');
  const [overrideTitle, setOverrideTitle] = useState('');
  const [overrideDate, setOverrideDate] = useState('');

  useEffect(() => {
    if (open && item) {
      setScope('this_only');
      setAction(item.source_type === 'task' ? 'complete' : 'modify');
      setOverrideTitle(item.title);
      setOverrideDate(item.date);
    }
  }, [open, item]);

  if (!item || !item.recurrence_rule_id || !item.occurrence_date) {
    return null;
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!item.recurrence_rule_id || !item.occurrence_date) return;

    try {
      await occurrenceAction.mutateAsync({
        ruleId: item.recurrence_rule_id,
        date: item.occurrence_date,
        payload: {
          scope,
          action,
          override:
            action === 'modify'
              ? {
                  title: overrideTitle.trim() || item.title,
                  date: overrideDate || item.date,
                }
              : undefined,
        },
      });
      toast.success(
        scope === 'this_only'
          ? 'Kejadian berulang ini berhasil diperbarui.'
          : 'Rangkaian seri berulang berhasil diperbarui.',
      );
      onOpenChange(false);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui kejadian berulang.');
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-lg">
            <Repeat className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
            <span>Atur Kejadian Berulang</span>
          </DialogTitle>
          <DialogDescription>
            {item.title} · tanggal asal{' '}
            <span className="font-mono tabular-nums">{item.occurrence_date}</span>
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          <div className="space-y-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
              Cakupan Perubahan
            </Label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <button
                type="button"
                onClick={() => setScope('this_only')}
                className={cn(
                  'rounded-lg border p-2.5 text-left text-xs transition-colors',
                  scope === 'this_only'
                    ? 'border-burgundy bg-burgundy/[0.08] font-semibold text-burgundy'
                    : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                )}
              >
                Kejadian ini saja
              </button>
              <button
                type="button"
                onClick={() => setScope('this_and_following')}
                className={cn(
                  'rounded-lg border p-2.5 text-left text-xs transition-colors',
                  scope === 'this_and_following'
                    ? 'border-burgundy bg-burgundy/[0.08] font-semibold text-burgundy'
                    : 'border-subtle bg-canvas text-ink-secondary hover:text-ink',
                )}
              >
                Seri ini &amp; seterusnya
              </button>
            </div>
          </div>

          <div className="space-y-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
              Pilih Aksi
            </Label>
            <div className="grid grid-cols-3 gap-2">
              {item.source_type === 'task' && (
                <button
                  type="button"
                  onClick={() => setAction('complete')}
                  className={cn(
                    'flex items-center justify-center gap-1 rounded-lg border px-2 py-2 text-xs font-medium',
                    action === 'complete'
                      ? 'border-success bg-success/10 text-success'
                      : 'border-subtle bg-surface text-ink-secondary',
                  )}
                >
                  <CheckCircle2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Selesai</span>
                </button>
              )}
              <button
                type="button"
                onClick={() => setAction('modify')}
                className={cn(
                  'flex items-center justify-center gap-1 rounded-lg border px-2 py-2 text-xs font-medium',
                  action === 'modify'
                    ? 'border-burgundy bg-burgundy/10 text-burgundy'
                    : 'border-subtle bg-surface text-ink-secondary',
                )}
              >
                <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Ubah</span>
              </button>
              <button
                type="button"
                onClick={() => setAction('skip')}
                className={cn(
                  'flex items-center justify-center gap-1 rounded-lg border px-2 py-2 text-xs font-medium',
                  action === 'skip'
                    ? 'border-danger bg-danger/10 text-danger'
                    : 'border-subtle bg-surface text-ink-secondary',
                )}
              >
                <SkipForward className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Lewati</span>
              </button>
            </div>
          </div>

          {action === 'modify' && (
            <div className="space-y-3 rounded-lg border border-subtle bg-canvas/50 p-3">
              <div className="space-y-1">
                <Label htmlFor="rec-ov-title" className="text-xs">
                  Judul Pengganti
                </Label>
                <Input
                  id="rec-ov-title"
                  value={overrideTitle}
                  onChange={(e) => setOverrideTitle(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="rec-ov-date" className="text-xs">
                  Pindah ke Tanggal
                </Label>
                <Input
                  id="rec-ov-date"
                  type="date"
                  value={overrideDate}
                  onChange={(e) => setOverrideDate(e.target.value)}
                  className="font-mono text-xs tabular-nums"
                  required
                />
              </div>
            </div>
          )}

          <DialogFooter className="flex-col-reverse gap-2 sm:flex-row sm:justify-between">
            <Button asChild type="button" variant="ghost" size="sm" className="gap-1.5">
              <Link to={item.href}>
                <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Buka Sumber</span>
              </Link>
            </Button>

            <div className="flex justify-end gap-2">
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={occurrenceAction.isPending}>
                {occurrenceAction.isPending ? 'Memproses...' : 'Terapkan'}
              </Button>
            </div>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
