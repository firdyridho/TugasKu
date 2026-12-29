import { Repeat } from 'lucide-react';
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
import type {
  RecurrenceEndType,
  RecurrenceFrequency,
  RecurrenceRuleInput,
  RecurrenceWeekday,
} from '@/lib/api/recurrence';
import { cn } from '@/lib/utils';

const WEEKDAY_CHOICES: { value: RecurrenceWeekday; label: string }[] = [
  { value: 'monday', label: 'Sen' },
  { value: 'tuesday', label: 'Sel' },
  { value: 'wednesday', label: 'Rab' },
  { value: 'thursday', label: 'Kam' },
  { value: 'friday', label: 'Jum' },
  { value: 'saturday', label: 'Sab' },
  { value: 'sunday', label: 'Min' },
];

interface RecurrenceFieldsProps {
  enabled: boolean;
  onToggle: (next: boolean) => void;
  value: RecurrenceRuleInput;
  onChange: (next: RecurrenceRuleInput) => void;
  disabled?: boolean;
  disabledHint?: string;
}

export function RecurrenceFields({
  enabled,
  onToggle,
  value,
  onChange,
  disabled = false,
  disabledHint,
}: RecurrenceFieldsProps) {
  const toggleWeekday = (wd: RecurrenceWeekday) => {
    const cur = value.weekdays ?? [];
    const exists = cur.includes(wd);
    const next = exists ? cur.filter((d) => d !== wd) : [...cur, wd];
    onChange({ ...value, weekdays: next });
  };

  return (
    <div className="space-y-3 rounded-lg border border-subtle bg-canvas/50 p-3">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <Repeat className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
          <div>
            <p className="text-sm font-medium text-ink">Ulangi Secara Berkala</p>
            {disabled && disabledHint ? (
              <p className="text-xs text-warning">{disabledHint}</p>
            ) : (
              <p className="text-xs text-ink-secondary">
                Tampilkan otomatis sesuai jadwal pengulangan di kalender.
              </p>
            )}
          </div>
        </div>
        <Switch
          checked={enabled && !disabled}
          disabled={disabled}
          onCheckedChange={onToggle}
          aria-label="Aktifkan pengulangan"
        />
      </div>

      {enabled && !disabled && (
        <div className="space-y-3 border-t border-subtle pt-3">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1">
              <Label className="text-xs">Frekuensi</Label>
              <Select
                value={value.frequency}
                onValueChange={(v: RecurrenceFrequency) =>
                  onChange({ ...value, frequency: v })
                }
              >
                <SelectTrigger className="h-9 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="daily">Harian</SelectItem>
                  <SelectItem value="weekly">Mingguan</SelectItem>
                  <SelectItem value="monthly">Bulanan</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-1">
              <Label className="text-xs">Setiap Interval</Label>
              <div className="flex items-center gap-2">
                <Input
                  type="number"
                  min={1}
                  max={365}
                  value={value.interval_count}
                  onChange={(e) => {
                    const num = Math.max(1, Math.min(365, Number(e.target.value) || 1));
                    onChange({ ...value, interval_count: num });
                  }}
                  className="h-9 w-20 font-mono text-xs tabular-nums"
                />
                <span className="text-xs text-ink-secondary">
                  {value.frequency === 'daily'
                    ? 'hari'
                    : value.frequency === 'weekly'
                      ? 'minggu'
                      : 'bulan'}
                </span>
              </div>
            </div>
          </div>

          {value.frequency === 'weekly' && (
            <div className="space-y-1.5">
              <Label className="text-xs">Pada Hari</Label>
              <div className="flex flex-wrap gap-1.5">
                {WEEKDAY_CHOICES.map((wd) => {
                  const active = (value.weekdays ?? []).includes(wd.value);
                  return (
                    <button
                      key={wd.value}
                      type="button"
                      onClick={() => toggleWeekday(wd.value)}
                      className={cn(
                        'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                        active
                          ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                          : 'border-subtle bg-surface text-ink-secondary hover:text-ink',
                      )}
                    >
                      {wd.label}
                    </button>
                  );
                })}
              </div>
            </div>
          )}

          {value.frequency === 'monthly' && (
            <div className="space-y-1">
              <Label className="text-xs">Tanggal Setiap Bulan (1–31, opsional)</Label>
              <Input
                type="number"
                min={1}
                max={31}
                placeholder="Ikuti tanggal awal"
                value={value.day_of_month ?? ''}
                onChange={(e) => {
                  const raw = e.target.value.trim();
                  if (!raw) {
                    onChange({ ...value, day_of_month: null });
                  } else {
                    const n = Math.max(1, Math.min(31, Number(raw) || 1));
                    onChange({ ...value, day_of_month: n });
                  }
                }}
                className="h-9 w-40 font-mono text-xs tabular-nums"
              />
            </div>
          )}

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1">
              <Label className="text-xs">Batas Akhir</Label>
              <Select
                value={value.end_type}
                onValueChange={(v: RecurrenceEndType) =>
                  onChange({
                    ...value,
                    end_type: v,
                    until_date: v === 'until_date' ? value.until_date ?? '' : null,
                    max_occurrences: v === 'count' ? value.max_occurrences ?? 5 : null,
                  })
                }
              >
                <SelectTrigger className="h-9 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="never">Tanpa Batas</SelectItem>
                  <SelectItem value="until_date">Sampai Tanggal</SelectItem>
                  <SelectItem value="count">Jumlah Pengulangan</SelectItem>
                </SelectContent>
              </Select>
            </div>

            {value.end_type === 'until_date' && (
              <div className="space-y-1">
                <Label className="text-xs">Tanggal Selesai Seri</Label>
                <Input
                  type="date"
                  value={value.until_date ?? ''}
                  onChange={(e) => onChange({ ...value, until_date: e.target.value })}
                  className="h-9 font-mono text-xs tabular-nums"
                  required
                />
              </div>
            )}

            {value.end_type === 'count' && (
              <div className="space-y-1">
                <Label className="text-xs">Maksimal Kemunculan</Label>
                <Input
                  type="number"
                  min={1}
                  max={365}
                  value={value.max_occurrences ?? 5}
                  onChange={(e) =>
                    onChange({
                      ...value,
                      max_occurrences: Math.max(1, Number(e.target.value) || 1),
                    })
                  }
                  className="h-9 font-mono text-xs tabular-nums"
                  required
                />
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
