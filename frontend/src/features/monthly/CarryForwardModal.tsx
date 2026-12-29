import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { CheckSquare, Forward, Square } from 'lucide-react';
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { type MonthlyGoalDTO, useCarryForwardMonthlyGoal } from '@/lib/api/monthly';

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

interface CarryForwardModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  sourceYear: number;
  sourceMonth: number;
  goal: MonthlyGoalDTO | null;
}

export function CarryForwardModal({
  open,
  onOpenChange,
  sourceYear,
  sourceMonth,
  goal,
}: CarryForwardModalProps) {
  const navigate = useNavigate();
  const carryForward = useCarryForwardMonthlyGoal(sourceYear, sourceMonth);

  const defaultTargetMonth = sourceMonth === 12 ? 1 : sourceMonth + 1;
  const defaultTargetYear = sourceMonth === 12 ? sourceYear + 1 : sourceYear;

  const [targetYear, setTargetYear] = useState(String(defaultTargetYear));
  const [targetMonth, setTargetMonth] = useState(String(defaultTargetMonth));
  const [title, setTitle] = useState('');
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  useEffect(() => {
    if (!goal || !open) return;
    const nextM = sourceMonth === 12 ? 1 : sourceMonth + 1;
    const nextY = sourceMonth === 12 ? sourceYear + 1 : sourceYear;
    setTargetYear(String(nextY));
    setTargetMonth(String(nextM));
    setTitle(goal.title);
    // Default pre-select active non-completed checklist items
    setSelectedIds(
      goal.checklist_items
        .filter((i) => i.status === 'pending' || i.status === 'in_progress')
        .map((i) => i.id),
    );
  }, [goal, open, sourceYear, sourceMonth]);

  const toggleItem = (id: string) => {
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!goal) return;

    const y = Number(targetYear);
    const m = Number(targetMonth);
    if (!Number.isInteger(y) || y < 2000 || !Number.isInteger(m) || m < 1 || m > 12) {
      toast.error('Bulan dan tahun target tidak valid');
      return;
    }

    try {
      await carryForward.mutateAsync({
        id: goal.id,
        target_year: y,
        target_month: m,
        title: title.trim() || goal.title,
        checklist_item_ids: selectedIds,
      });
      onOpenChange(false);
      toast.success(`Berhasil diteruskan ke ${MONTH_NAMES_ID[m - 1]} ${y}`, {
        action: (
          <button
            type="button"
            onClick={() => navigate(`/monthly/${y}/${m}`)}
            className="rounded-md bg-burgundy px-2.5 py-1 text-xs font-medium text-[#FFFDF9]"
          >
            Buka Bulan
          </button>
        ),
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal carry forward');
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 font-display text-2xl">
            <Forward className="h-5 w-5 text-burgundy" strokeWidth={1.75} />
            <span>Carry Forward Goal</span>
          </DialogTitle>
          <DialogDescription>
            Salin goal ini ke bulan berikutnya secara eksplisit. Tautan task tidak disalin otomatis agar bulan baru tetap bersih.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="cf-title">Judul Goal di Bulan Target</Label>
            <Input
              id="cf-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              required
            />
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label>Bulan Target</Label>
              <Select value={targetMonth} onValueChange={setTargetMonth}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {MONTH_NAMES_ID.map((name, idx) => (
                    <SelectItem key={name} value={String(idx + 1)}>
                      {name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="cf-year">Tahun Target</Label>
              <Input
                id="cf-year"
                type="number"
                min={2020}
                max={2100}
                value={targetYear}
                onChange={(e) => setTargetYear(e.target.value)}
                className="font-mono tabular-nums"
              />
            </div>
          </div>

          <div className="space-y-2">
            <Label>Pilih Item Checklist yang Ikut Disalin ({selectedIds.length})</Label>
            {!goal || goal.checklist_items.length === 0 ? (
              <p className="rounded-lg border border-subtle p-3 text-xs text-ink-secondary">
                Goal ini belum memiliki item checklist.
              </p>
            ) : (
              <div className="max-h-56 space-y-1.5 overflow-y-auto rounded-lg border border-subtle p-2">
                {goal.checklist_items.map((item) => {
                  const checked = selectedIds.includes(item.id);
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => toggleItem(item.id)}
                      className="flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-2 text-left text-sm transition-colors hover:bg-elevated"
                    >
                      <span className="flex items-center gap-2.5">
                        {checked ? (
                          <CheckSquare className="h-4 w-4 shrink-0 text-burgundy" />
                        ) : (
                          <Square className="h-4 w-4 shrink-0 text-ink-secondary" />
                        )}
                        <span className="text-ink">{item.title}</span>
                      </span>
                      <span className="font-mono text-[11px] uppercase text-ink-secondary">
                        {item.status}
                      </span>
                    </button>
                  );
                })}
              </div>
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <Button type="submit" disabled={carryForward.isPending}>
              Carry Forward Sekarang
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
