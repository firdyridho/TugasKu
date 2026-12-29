import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  AlertCircle,
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CheckCircle2,
  Loader2,
  Lock,
  RefreshCw,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { ApiError } from '@/lib/api/client';
import {
  REFLECTION_PERIOD_OPTIONS,
  useArchiveReflection,
  useDeleteReflection,
  useReflectionDetail,
  useUpdateReflection,
  type ReflectionPeriodType,
} from '@/lib/api/reflections';
import { cn } from '@/lib/utils';

type SaveState = 'idle' | 'pending' | 'saving' | 'saved' | 'error';

function formatHHMM(isoString: string | Date): string {
  const date = typeof isoString === 'string' ? new Date(isoString) : isoString;
  if (Number.isNaN(date.getTime())) return '--:--';
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date);
}

export function ReflectionEditorPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: entry, isLoading, isError } = useReflectionDetail(id);
  const updateReflection = useUpdateReflection();
  const archiveReflection = useArchiveReflection();
  const deleteReflection = useDeleteReflection();

  const [title, setTitle] = useState('');
  const [entryDate, setEntryDate] = useState('');
  const [periodType, setPeriodType] = useState<ReflectionPeriodType>('freeform');
  const [responses, setResponses] = useState<Record<string, string>>({});
  const [isDraft, setIsDraft] = useState(true);
  const [saveState, setSaveState] = useState<SaveState>('idle');
  const [lastSavedTime, setLastSavedTime] = useState<string>('');
  const [saveErrorText, setSaveErrorText] = useState<string>('');
  const [deleteOpen, setDeleteOpen] = useState(false);

  const hydratedIdRef = useRef<string | null>(null);
  const dirtyRef = useRef(false);
  const debounceTimerRef = useRef<number | null>(null);
  const latestPayloadRef = useRef<{
    title: string;
    entry_date: string;
    period_type: ReflectionPeriodType;
    responses: Record<string, string>;
    is_draft: boolean;
  } | null>(null);

  useEffect(() => {
    if (!entry) return;
    if (hydratedIdRef.current !== entry.id) {
      hydratedIdRef.current = entry.id;
      dirtyRef.current = false;
      setTitle(entry.title);
      setEntryDate(entry.entry_date);
      setPeriodType(entry.period_type);
      setResponses(entry.responses ?? {});
      setIsDraft(entry.is_draft);
      setLastSavedTime(formatHHMM(entry.updated_at));
      setSaveState('saved');
      setSaveErrorText('');
    }
  }, [entry]);

  useEffect(() => {
    latestPayloadRef.current = {
      title,
      entry_date: entryDate,
      period_type: periodType,
      responses,
      is_draft: isDraft,
    };
  }, [title, entryDate, periodType, responses, isDraft]);

  const flushSave = useCallback(
    async (override?: Partial<{ is_draft: boolean }>) => {
      if (!id || !latestPayloadRef.current) return;
      const payload = { ...latestPayloadRef.current, ...override };
      const cleanTitle = payload.title.trim();
      if (!cleanTitle || !payload.entry_date) {
        setSaveState('error');
        setSaveErrorText('Judul dan tanggal wajib diisi sebelum tersimpan.');
        return;
      }

      setSaveState('saving');
      setSaveErrorText('');

      try {
        const updated = await updateReflection.mutateAsync({
          id,
          data: {
            title: cleanTitle,
            entry_date: payload.entry_date,
            period_type: payload.period_type,
            responses: payload.responses,
            is_draft: payload.is_draft,
          },
        });
        dirtyRef.current = false;
        setLastSavedTime(formatHHMM(updated.updated_at));
        setSaveState('saved');
      } catch (err) {
        setSaveState('error');
        setSaveErrorText(
          err instanceof ApiError ? err.message : 'Gagal menyimpan otomatis. Periksa koneksi Anda.',
        );
      }
    },
    [id, updateReflection],
  );

  const scheduleAutoSave = useCallback(() => {
    dirtyRef.current = true;
    setSaveState('pending');
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
    }
    debounceTimerRef.current = window.setTimeout(() => {
      debounceTimerRef.current = null;
      void flushSave();
    }, 1200);
  }, [flushSave]);

  useEffect(() => {
    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
      }
    };
  }, []);

  const handleToggleDraftStatus = async () => {
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
    const nextDraft = !isDraft;
    setIsDraft(nextDraft);
    await flushSave({ is_draft: nextDraft });
  };

  const handleArchiveToggle = async () => {
    if (!entry || !id) return;
    const nextArchived = !entry.archived_at;
    try {
      await archiveReflection.mutateAsync({ id, archived: nextArchived });
      toast.success(nextArchived ? 'Refleksi dipindahkan ke arsip.' : 'Refleksi dipulihkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah status arsip.');
    }
  };

  const handleDelete = async () => {
    if (!id) return;
    try {
      await deleteReflection.mutateAsync(id);
      toast.success('Catatan refleksi dihapus.');
      setDeleteOpen(false);
      navigate('/growth/reflections', { replace: true });
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus refleksi.');
    }
  };

  const prompts = useMemo(() => entry?.template_prompts ?? [], [entry?.template_prompts]);

  const extraFreeformKeys = useMemo(() => {
    if (prompts.length === 0) return [];
    const promptKeys = new Set(prompts.map((p) => p.key));
    return Object.entries(responses)
      .filter(([k, v]) => !promptKeys.has(k) && v.trim().length > 0);
  }, [prompts, responses]);

  if (isLoading) {
    return (
      <div className="mx-auto max-w-3xl space-y-5">
        <Skeleton className="h-8 w-44" />
        <Skeleton className="h-14 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (isError || !entry) {
    return (
      <Card className="mx-auto max-w-2xl">
        <CardContent className="space-y-4 py-12 text-center">
          <p className="text-base font-semibold text-ink">Catatan refleksi tidak ditemukan.</p>
          <p className="text-sm text-ink-secondary">
            Catatan mungkin sudah dihapus atau Anda tidak memiliki akses ke tautan ini.
          </p>
          <Button asChild variant="outline" size="sm">
            <Link to="/growth/reflections">Kembali ke Ruang Refleksi</Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      {/* Editor Top Bar & Subtle Auto-Save Status */}
      <div className="flex flex-col gap-3 border-b border-subtle pb-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <Button asChild variant="ghost" size="sm" className="gap-1.5 px-2 text-ink-secondary">
            <Link to="/growth/reflections">
              <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
              <span>Kembali</span>
            </Link>
          </Button>

          <div
            aria-live="polite"
            className="flex items-center gap-1.5 font-mono text-xs tabular-nums text-ink-secondary"
          >
            {saveState === 'saving' && (
              <>
                <Loader2 className="h-3.5 w-3.5 animate-spin text-burgundy" strokeWidth={1.75} />
                <span>Menyimpan...</span>
              </>
            )}
            {saveState === 'pending' && <span>Menunggu jeda ketik...</span>}
            {saveState === 'saved' && (
              <>
                <CheckCircle2 className="h-3.5 w-3.5 text-success" strokeWidth={1.75} />
                <span>Tersimpan {lastSavedTime}</span>
              </>
            )}
            {saveState === 'error' && (
              <div className="flex items-center gap-2 text-danger">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
                <span>{saveErrorText || 'Gagal menyimpan'}</span>
                <button
                  type="button"
                  onClick={() => void flushSave()}
                  className="inline-flex items-center gap-1 font-sans text-xs font-semibold underline hover:opacity-80"
                >
                  <RefreshCw className="h-3 w-3" strokeWidth={1.75} />
                  Coba Lagi
                </button>
              </div>
            )}
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant={isDraft ? 'default' : 'outline'}
            size="sm"
            onClick={() => void handleToggleDraftStatus()}
            disabled={updateReflection.isPending}
          >
            {isDraft ? 'Tandai Selesai' : 'Kembalikan ke Draf'}
          </Button>

          <Button
            type="button"
            variant="outline"
            size="sm"
            className="gap-1.5"
            onClick={() => void handleArchiveToggle()}
            disabled={archiveReflection.isPending}
          >
            {entry.archived_at ? (
              <>
                <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
                <span>Pulihkan</span>
              </>
            ) : (
              <>
                <Archive className="h-4 w-4" strokeWidth={1.75} />
                <span>Arsipkan</span>
              </>
            )}
          </Button>

          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="text-ink-secondary hover:text-danger"
            aria-label="Hapus catatan refleksi"
            onClick={() => setDeleteOpen(true)}
          >
            <Trash2 className="h-4 w-4" strokeWidth={1.75} />
          </Button>
        </div>
      </div>

      {/* Private Reflection Header */}
      <div className="space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="secondary" className="gap-1 text-[11px]">
            <Lock className="h-3 w-3" strokeWidth={1.75} />
            Catatan Privat
          </Badge>
          {entry.template_title && (
            <Badge variant="outline" className="text-[11px]">
              {entry.template_title}
            </Badge>
          )}
          <Badge
            variant={isDraft ? 'outline' : 'default'}
            className={cn('text-[11px]', !isDraft && 'bg-success text-[#FFFDF9]')}
          >
            {isDraft ? 'Draf' : 'Selesai'}
          </Badge>
          {entry.archived_at && (
            <Badge variant="outline" className="text-[11px]">
              Terarsip
            </Badge>
          )}
        </div>

        <input
          type="text"
          value={title}
          onChange={(e) => {
            setTitle(e.target.value);
            scheduleAutoSave();
          }}
          placeholder="Judul refleksi..."
          maxLength={200}
          aria-label="Judul refleksi"
          className="w-full border-0 bg-transparent font-display text-3xl tracking-tight text-ink placeholder:text-ink-secondary/50 focus:outline-none sm:text-4xl"
        />

        <div className="flex flex-wrap items-center gap-3">
          <div className="w-44">
            <Input
              type="date"
              aria-label="Tanggal refleksi"
              value={entryDate}
              onChange={(e) => {
                setEntryDate(e.target.value);
                scheduleAutoSave();
              }}
              className="h-9 font-mono text-xs tabular-nums"
            />
          </div>

          <div className="w-40">
            <Select
              value={periodType}
              onValueChange={(v) => {
                setPeriodType(v as ReflectionPeriodType);
                scheduleAutoSave();
              }}
            >
              <SelectTrigger className="h-9 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {REFLECTION_PERIOD_OPTIONS.map((opt) => (
                  <SelectItem key={opt.value} value={opt.value}>
                    {opt.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
      </div>

      {/* Prompt / Freeform Writing Sections */}
      {prompts.length > 0 ? (
        <div className="space-y-5">
          {prompts.map((prompt, index) => (
            <Card key={prompt.key} className="bg-surface">
              <CardContent className="space-y-3 p-5 sm:p-6">
                <div className="space-y-1">
                  <div className="flex items-baseline gap-2.5">
                    <span className="font-mono text-xs font-semibold tabular-nums text-burgundy">
                      {String(index + 1).padStart(2, '0')}
                    </span>
                    <h2 className="text-base font-semibold text-ink">{prompt.label}</h2>
                  </div>
                  {prompt.placeholder && (
                    <p className="pl-7 text-xs italic text-ink-secondary">{prompt.placeholder}</p>
                  )}
                </div>

                <Textarea
                  value={responses[prompt.key] ?? ''}
                  onChange={(e) => {
                    const val = e.target.value;
                    setResponses((prev) => ({ ...prev, [prompt.key]: val }));
                    scheduleAutoSave();
                  }}
                  placeholder={prompt.placeholder || 'Tuliskan pikiranmu di sini...'}
                  className="min-h-[120px] resize-y border-subtle bg-canvas/50 text-sm leading-relaxed focus-visible:ring-1"
                />
              </CardContent>
            </Card>
          ))}

          {extraFreeformKeys.map(([key, val]) => (
            <Card key={key} className="bg-surface">
              <CardContent className="space-y-2 p-5 sm:p-6">
                <p className="font-mono text-xs uppercase text-ink-secondary">{key}</p>
                <Textarea
                  value={val}
                  onChange={(e) => {
                    const nextVal = e.target.value;
                    setResponses((prev) => ({ ...prev, [key]: nextVal }));
                    scheduleAutoSave();
                  }}
                  className="min-h-[100px] resize-y border-subtle bg-canvas/50 text-sm leading-relaxed"
                />
              </CardContent>
            </Card>
          ))}
        </div>
      ) : (
        <Card className="bg-surface">
          <CardContent className="space-y-3 p-5 sm:p-6">
            <p className="text-xs text-ink-secondary">
              Tuliskan catatan refleksi secara bebas. Tidak perlu terburu-buru atau menghakimi diri
              sendiri.
            </p>
            <Textarea
              value={responses['freeform'] ?? ''}
              onChange={(e) => {
                const val = e.target.value;
                setResponses((prev) => ({ ...prev, freeform: val }));
                scheduleAutoSave();
              }}
              placeholder="Apa yang sedang kamu rasakan, pelajari, atau ingin siapkan untuk langkah berikutnya?"
              className="min-h-[320px] resize-y border-subtle bg-canvas/50 text-sm leading-relaxed"
            />
          </CardContent>
        </Card>
      )}

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Hapus Catatan Refleksi"
        description={`Catatan "${title || entry.title}" akan dihapus secara permanen dari ruang refleksi Anda.`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteReflection.isPending}
        onConfirm={handleDelete}
      />
    </div>
  );
}
