import { useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ArrowDown,
  ArrowRight,
  ArrowUp,
  BookMarked,
  Calendar,
  FileText,
  Layers,
  Lock,
  Pencil,
  Plus,
  Search,
  SlidersHorizontal,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { ApiError } from '@/lib/api/client';
import {
  PERIOD_LABEL_MAP,
  REFLECTION_PERIOD_OPTIONS,
  useArchiveReflection,
  useArchiveReflectionTemplate,
  useCreateReflection,
  useCreateReflectionTemplate,
  useDeleteReflection,
  useDeleteReflectionTemplate,
  useReflections,
  useReflectionTemplates,
  useUpdateReflectionTemplate,
  type ReflectionEntryDTO,
  type ReflectionPeriodType,
  type ReflectionPromptItem,
  type ReflectionTemplateDTO,
} from '@/lib/api/reflections';
import { cn } from '@/lib/utils';

function getTodayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function getPreviewExcerpt(entry: ReflectionEntryDTO): string {
  const values = Object.values(entry.responses ?? {})
    .map((v) => v.trim())
    .filter(Boolean);
  if (values.length === 0) {
    return 'Belum ada catatan isi. Buka editor untuk mulai menulis.';
  }
  const combined = values[0]!;
  return combined.length > 150 ? `${combined.slice(0, 147)}...` : combined;
}

export function ReflectionsPage() {
  const navigate = useNavigate();

  // Filter state
  const [periodFilter, setPeriodFilter] = useState<'all' | ReflectionPeriodType>('all');
  const [templateFilter, setTemplateFilter] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [showArchived, setShowArchived] = useState(false);
  const [page, setPage] = useState(1);

  // Create reflection modal
  const [createOpen, setCreateOpen] = useState(false);
  const [newTitle, setNewTitle] = useState('');
  const [newDate, setNewDate] = useState(getTodayISO);
  const [newPeriod, setNewPeriod] = useState<ReflectionPeriodType>('weekly');
  const [newTemplateId, setNewTemplateId] = useState<string>('none');

  // Manage templates modal
  const [manageTemplatesOpen, setManageTemplatesOpen] = useState(false);
  const [showArchivedTemplates, setShowArchivedTemplates] = useState(false);
  const [editingTemplate, setEditingTemplate] = useState<ReflectionTemplateDTO | null>(null);
  const [tplFormOpen, setTplFormOpen] = useState(false);
  const [tplTitle, setTplTitle] = useState('');
  const [tplDescription, setTplDescription] = useState('');
  const [tplPrompts, setTplPrompts] = useState<ReflectionPromptItem[]>([
    { key: 'highlight', label: 'Momen Berharga', placeholder: 'Hal apa yang paling kamu syukuri hari ini?' },
  ]);

  // Delete confirms
  const [deleteEntryTarget, setDeleteEntryTarget] = useState<ReflectionEntryDTO | null>(null);
  const [deleteTemplateTarget, setDeleteTemplateTarget] = useState<ReflectionTemplateDTO | null>(null);

  const { data: activeTemplates = [], isLoading: loadingTemplates } = useReflectionTemplates(false);
  const { data: allTemplates = [], isLoading: loadingAllTemplates } = useReflectionTemplates(
    manageTemplatesOpen && showArchivedTemplates,
  );

  const ssccTemplate = useMemo(
    () => activeTemplates.find((t) => t.is_system || t.slug === 'sscc') ?? null,
    [activeTemplates],
  );

  const { data: reflectionsResp, isLoading: loadingEntries } = useReflections({
    page,
    per_page: 12,
    archived: showArchived ? 'all' : 'active',
    period_type: periodFilter,
    template_id: templateFilter,
    start_date: startDate || undefined,
    end_date: endDate || undefined,
    q: searchQuery,
  });

  const createEntry = useCreateReflection();
  const archiveEntry = useArchiveReflection();
  const deleteEntry = useDeleteReflection();

  const createTemplate = useCreateReflectionTemplate();
  const updateTemplate = useUpdateReflectionTemplate();
  const archiveTemplate = useArchiveReflectionTemplate();
  const deleteTemplate = useDeleteReflectionTemplate();

  const entries = reflectionsResp?.data ?? [];
  const meta = reflectionsResp?.meta;

  const openStartDialog = (tpl: ReflectionTemplateDTO | null, defaultPeriod: ReflectionPeriodType = 'weekly') => {
    const today = getTodayISO();
    setNewTemplateId(tpl ? tpl.id : 'none');
    setNewDate(today);
    setNewPeriod(defaultPeriod);
    setNewTitle(tpl ? `${tpl.title} · ${today}` : `Refleksi Pribadi · ${today}`);
    setCreateOpen(true);
  };

  const handleQuickSSCC = async () => {
    const today = getTodayISO();
    try {
      const created = await createEntry.mutateAsync({
        template_id: ssccTemplate?.id ?? null,
        title: `Refleksi SSCC · ${today}`,
        entry_date: today,
        period_type: 'weekly',
        responses: {},
        is_draft: true,
      });
      navigate(`/growth/reflections/${created.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memulai sesi refleksi.');
    }
  };

  const handleCreateEntrySubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newTitle.trim() || !newDate) return;
    try {
      const created = await createEntry.mutateAsync({
        template_id: newTemplateId === 'none' ? null : newTemplateId,
        title: newTitle.trim(),
        entry_date: newDate,
        period_type: newPeriod,
        responses: {},
        is_draft: true,
      });
      setCreateOpen(false);
      navigate(`/growth/reflections/${created.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat catatan refleksi.');
    }
  };

  const handleArchiveEntry = async (entry: ReflectionEntryDTO) => {
    const nextArchived = !entry.archived_at;
    try {
      await archiveEntry.mutateAsync({ id: entry.id, archived: nextArchived });
      toast.success(nextArchived ? 'Refleksi dipindahkan ke arsip.' : 'Refleksi dipulihkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui status arsip.');
    }
  };

  const handleDeleteEntry = async () => {
    if (!deleteEntryTarget) return;
    try {
      await deleteEntry.mutateAsync(deleteEntryTarget.id);
      toast.success('Catatan refleksi dihapus.');
      setDeleteEntryTarget(null);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus catatan refleksi.');
    }
  };

  const openCreateTemplateForm = () => {
    setEditingTemplate(null);
    setTplTitle('');
    setTplDescription('');
    setTplPrompts([
      { key: 'syukur', label: 'Hal yang Berjalan Baik', placeholder: 'Apa yang terasa ringan atau patut disyukuri?' },
      { key: 'pelajaran', label: 'Hal yang Dipelajari', placeholder: 'Pemahaman baru apa yang muncul minggu ini?' },
    ]);
    setTplFormOpen(true);
  };

  const openEditTemplateForm = (tpl: ReflectionTemplateDTO) => {
    setEditingTemplate(tpl);
    setTplTitle(tpl.title);
    setTplDescription(tpl.description ?? '');
    setTplPrompts(
      tpl.prompts.length > 0
        ? tpl.prompts.map((p) => ({ ...p }))
        : [{ key: 'catatan', label: 'Pertanyaan Refleksi', placeholder: '' }],
    );
    setTplFormOpen(true);
  };

  const addPromptRow = () => {
    if (tplPrompts.length >= 12) {
      toast.error('Maksimal 12 pertanyaan per template.');
      return;
    }
    setTplPrompts((prev) => [
      ...prev,
      { key: `prompt_${prev.length + 1}`, label: '', placeholder: '' },
    ]);
  };

  const movePromptRow = (index: number, direction: -1 | 1) => {
    const targetIndex = index + direction;
    if (targetIndex < 0 || targetIndex >= tplPrompts.length) return;
    setTplPrompts((prev) => {
      const next = [...prev];
      const current = next[index]!;
      next[index] = next[targetIndex]!;
      next[targetIndex] = current;
      return next;
    });
  };

  const removePromptRow = (index: number) => {
    if (tplPrompts.length <= 1) return;
    setTplPrompts((prev) => prev.filter((_, idx) => idx !== index));
  };

  const handleTemplateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleanTitle = tplTitle.trim();
    const cleanPrompts = tplPrompts
      .map((p, idx) => ({
        key: p.key.trim() || `prompt_${idx + 1}`,
        label: p.label.trim(),
        placeholder: p.placeholder.trim(),
      }))
      .filter((p) => p.label.length > 0);

    if (!cleanTitle || cleanPrompts.length === 0) {
      toast.error('Judul template dan minimal 1 pertanyaan wajib diisi.');
      return;
    }

    try {
      if (editingTemplate) {
        await updateTemplate.mutateAsync({
          id: editingTemplate.id,
          data: {
            title: cleanTitle,
            description: tplDescription.trim() || null,
            prompts: cleanPrompts,
          },
        });
        toast.success('Template kustom diperbarui.');
      } else {
        await createTemplate.mutateAsync({
          title: cleanTitle,
          description: tplDescription.trim() || null,
          prompts: cleanPrompts,
        });
        toast.success('Template kustom berhasil dibuat.');
      }
      setTplFormOpen(false);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan template.');
    }
  };

  const handleArchiveTemplate = async (tpl: ReflectionTemplateDTO) => {
    const nextArchived = !tpl.archived_at;
    try {
      await archiveTemplate.mutateAsync({ id: tpl.id, archived: nextArchived });
      toast.success(nextArchived ? 'Template diarsipkan.' : 'Template dipulihkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah arsip template.');
    }
  };

  const handleDeleteTemplate = async () => {
    if (!deleteTemplateTarget) return;
    try {
      await deleteTemplate.mutateAsync(deleteTemplateTarget.id);
      toast.success('Template kustom dihapus.');
      setDeleteTemplateTarget(null);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus template.');
    }
  };

  const managedTemplates = showArchivedTemplates ? allTemplates : activeTemplates;
  const launcherGridClass =
    activeTemplates.length <= 1
      ? 'grid gap-3 sm:grid-cols-2'
      : 'grid gap-3 sm:grid-cols-2 lg:grid-cols-3';

  return (
    <div className="space-y-6">
      {/* Header Editorial */}
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
            My Growth
          </p>
          <h1 className="font-display text-3xl tracking-tight text-ink sm:text-4xl">
            Ruang Refleksi
          </h1>
          <p className="max-w-xl text-sm text-ink-secondary">
            Tinjau langkahmu dengan tenang dan jujur pada diri sendiri. Setiap catatan bersifat privat
            dan tersimpan otomatis saat kamu menulis.
          </p>
        </div>

        <div className="flex shrink-0 flex-wrap items-center gap-2 sm:flex-nowrap">
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="gap-1.5 whitespace-nowrap"
            onClick={() => setManageTemplatesOpen(true)}
          >
            <SlidersHorizontal className="h-4 w-4" strokeWidth={1.75} />
            <span>Kelola Template</span>
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="gap-1.5 whitespace-nowrap"
            onClick={() => openStartDialog(null, 'freeform')}
          >
            <Plus className="h-4 w-4" strokeWidth={1.75} />
            <span>Refleksi Baru</span>
          </Button>
          <Button
            type="button"
            size="sm"
            className="gap-1.5 whitespace-nowrap"
            disabled={createEntry.isPending || loadingTemplates}
            onClick={handleQuickSSCC}
          >
            <BookMarked className="h-4 w-4" strokeWidth={1.75} />
            <span>Mulai Refleksi SSCC</span>
          </Button>
        </div>
      </div>

      {/* Template Quick Launcher */}
      <Card>
        <CardHeader className="pb-3">
          <div>
            <CardTitle className="text-base">Pilih Kerangka Refleksi</CardTitle>
            <CardDescription>
              Mulai langsung dengan metode SSCC, template kustom milikmu, atau kanvas bebas.
            </CardDescription>
          </div>
        </CardHeader>
        <CardContent>
          {loadingTemplates ? (
            <div className="grid gap-3 sm:grid-cols-2">
              <Skeleton className="h-24 w-full" />
              <Skeleton className="h-24 w-full" />
            </div>
          ) : (
            <div className={launcherGridClass}>
              {activeTemplates.map((tpl) => (
                <button
                  key={tpl.id}
                  type="button"
                  onClick={() => openStartDialog(tpl, tpl.is_system ? 'weekly' : 'freeform')}
                  className="group flex flex-col justify-between rounded-xl border border-subtle bg-canvas/60 p-4 text-left transition-colors duration-150 hover:border-burgundy/40 hover:bg-canvas"
                >
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-sm font-semibold text-ink">{tpl.title}</span>
                      {tpl.is_system && (
                        <Badge variant="secondary" className="text-[11px]">
                          Sistem
                        </Badge>
                      )}
                    </div>
                    <p className="line-clamp-2 text-xs leading-relaxed text-ink-secondary">
                      {tpl.description || `${tpl.prompts.length} pertanyaan terpandu`}
                    </p>
                  </div>
                  <div className="mt-3 flex items-center justify-between text-xs font-medium text-burgundy">
                    <span className="font-mono tabular-nums text-ink-secondary">
                      {tpl.prompts.length} poin
                    </span>
                    <span className="inline-flex items-center gap-1 group-hover:underline">
                      Mulai <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
                    </span>
                  </div>
                </button>
              ))}

              <button
                type="button"
                onClick={() => openStartDialog(null, 'freeform')}
                className="group flex flex-col justify-between rounded-xl border border-dashed border-subtle bg-surface p-4 text-left transition-colors duration-150 hover:border-burgundy/40 hover:bg-canvas/40"
              >
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-semibold text-ink">Catatan Bebas</span>
                    <FileText className="h-4 w-4 text-ink-secondary" strokeWidth={1.75} />
                  </div>
                  <p className="text-xs leading-relaxed text-ink-secondary">
                    Tulis refleksi tanpa struktur pertanyaan — cocok untuk mencurahkan pikiran harian.
                  </p>
                </div>
                <div className="mt-3 flex items-center justify-end text-xs font-medium text-burgundy">
                  <span className="inline-flex items-center gap-1 group-hover:underline">
                    Tulis Bebas <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </span>
                </div>
              </button>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Filter & Search Bar */}
      <div className="space-y-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="no-scrollbar flex flex-nowrap items-center gap-1.5 overflow-x-auto pb-0.5 sm:flex-wrap sm:overflow-visible sm:pb-0">
            {(['all', ...REFLECTION_PERIOD_OPTIONS.map((o) => o.value)] as const).map((val) => {
              const active = periodFilter === val;
              const label = val === 'all' ? 'Semua Periode' : PERIOD_LABEL_MAP[val];
              return (
                <button
                  key={val}
                  type="button"
                  onClick={() => {
                    setPeriodFilter(val);
                    setPage(1);
                  }}
                  className={cn(
                    'shrink-0 whitespace-nowrap rounded-full border px-3 py-1.5 text-xs font-medium transition-colors',
                    active
                      ? 'border-burgundy bg-burgundy text-[#FFFDF9]'
                      : 'border-subtle bg-surface text-ink-secondary hover:bg-canvas hover:text-ink',
                  )}
                >
                  {label}
                </button>
              );
            })}
          </div>

          <div className="flex shrink-0 items-center justify-between gap-3 self-start rounded-full border border-subtle bg-surface px-3.5 py-1.5 sm:self-auto">
            <Label
              htmlFor="show-archived-reflections"
              className="cursor-pointer whitespace-nowrap text-xs font-medium text-ink-secondary"
            >
              Tampilkan Arsip
            </Label>
            <Switch
              id="show-archived-reflections"
              checked={showArchived}
              onCheckedChange={(checked) => {
                setShowArchived(checked);
                setPage(1);
              }}
            />
          </div>
        </div>

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-12">
          <div className="relative lg:col-span-5">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-secondary"
              strokeWidth={1.75}
            />
            <Input
              value={searchQuery}
              onChange={(e) => {
                setSearchQuery(e.target.value);
                setPage(1);
              }}
              placeholder="Cari judul refleksi..."
              className="pl-9"
            />
          </div>

          <div className="lg:col-span-3">
            <Select
              value={templateFilter}
              onValueChange={(v) => {
                setTemplateFilter(v);
                setPage(1);
              }}
            >
              <SelectTrigger className="h-11">
                <SelectValue placeholder="Semua Template" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Semua Template</SelectItem>
                {activeTemplates.map((tpl) => (
                  <SelectItem key={tpl.id} value={tpl.id}>
                    {tpl.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-2 sm:col-span-2 lg:col-span-4">
            <Input
              type="date"
              aria-label="Dari tanggal"
              value={startDate}
              onChange={(e) => {
                setStartDate(e.target.value);
                setPage(1);
              }}
              className="min-w-0 px-2.5 font-mono text-xs tabular-nums"
            />
            <span className="shrink-0 text-xs text-ink-secondary">-</span>
            <Input
              type="date"
              aria-label="Sampai tanggal"
              value={endDate}
              onChange={(e) => {
                setEndDate(e.target.value);
                setPage(1);
              }}
              className="min-w-0 px-2.5 font-mono text-xs tabular-nums"
            />
          </div>
        </div>
      </div>

      {/* History List */}
      {loadingEntries ? (
        <div className="grid gap-3 md:grid-cols-2">
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
        </div>
      ) : entries.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-10 text-center">
            <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-burgundy/[0.1] text-burgundy">
              <BookMarked className="h-5 w-5" strokeWidth={1.75} />
            </div>
            <h2 className="text-base font-semibold text-ink">Belum ada catatan refleksi</h2>
            <p className="mt-1 max-w-md text-sm text-ink-secondary">
              Luangkan beberapa menit untuk meninjau minggu ini dengan kerangka SSCC atau catatan bebas.
            </p>
            <div className="mt-5 flex flex-wrap justify-center gap-2">
              <Button type="button" size="sm" onClick={handleQuickSSCC} disabled={createEntry.isPending}>
                Mulai Refleksi SSCC
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => openStartDialog(null, 'freeform')}
              >
                Tulis Catatan Bebas
              </Button>
            </div>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          <div className="grid gap-3 md:grid-cols-2">
            {entries.map((entry) => (
              <Card
                key={entry.id}
                className={cn(
                  'transition-colors hover:border-burgundy/35',
                  entry.archived_at && 'opacity-75',
                )}
              >
                <CardContent className="flex h-full flex-col justify-between gap-4 p-5">
                  <div className="space-y-2.5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className="inline-flex items-center gap-1 rounded-md bg-canvas px-2 py-0.5 font-mono text-xs font-medium tabular-nums text-ink-secondary">
                          <Calendar className="h-3 w-3" strokeWidth={1.75} />
                          {entry.entry_date}
                        </span>
                        <Badge variant="outline" className="text-[11px]">
                          {PERIOD_LABEL_MAP[entry.period_type]}
                        </Badge>
                        {entry.template_title && (
                          <Badge variant="secondary" className="text-[11px]">
                            {entry.template_title}
                          </Badge>
                        )}
                      </div>

                      <div className="flex items-center gap-1.5">
                        {entry.archived_at && (
                          <Badge variant="outline" className="text-[11px] text-ink-secondary">
                            Arsip
                          </Badge>
                        )}
                        <Badge
                          variant={entry.is_draft ? 'outline' : 'default'}
                          className={cn(
                            'text-[11px]',
                            !entry.is_draft && 'bg-success text-[#FFFDF9]',
                          )}
                        >
                          {entry.is_draft ? 'Draf' : 'Selesai'}
                        </Badge>
                      </div>
                    </div>

                    <Link
                      to={`/growth/reflections/${entry.id}`}
                      className="block text-base font-semibold text-ink transition-colors hover:text-burgundy"
                    >
                      {entry.title}
                    </Link>

                    <p className="line-clamp-3 text-sm leading-relaxed text-ink-secondary">
                      {getPreviewExcerpt(entry)}
                    </p>
                  </div>

                  <div className="flex items-center justify-between border-t border-subtle pt-3">
                    <Link
                      to={`/growth/reflections/${entry.id}`}
                      className="inline-flex items-center gap-1.5 text-xs font-semibold text-burgundy hover:underline"
                    >
                      <span>Buka Editor</span>
                      <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
                    </Link>

                    <div className="flex items-center gap-1">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="h-8 px-2 text-ink-secondary hover:text-ink"
                        title={entry.archived_at ? 'Pulihkan dari Arsip' : 'Arsipkan'}
                        onClick={() => handleArchiveEntry(entry)}
                      >
                        {entry.archived_at ? (
                          <ArchiveRestore className="h-4 w-4" strokeWidth={1.75} />
                        ) : (
                          <Archive className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="h-8 px-2 text-ink-secondary hover:text-danger"
                        title="Hapus refleksi"
                        onClick={() => setDeleteEntryTarget(entry)}
                      >
                        <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>

          {meta && meta.total_pages > 1 && (
            <div className="flex items-center justify-between border-t border-subtle pt-3">
              <p className="font-mono text-xs tabular-nums text-ink-secondary">
                Halaman {meta.page} dari {meta.total_pages} ({meta.total} refleksi)
              </p>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                >
                  Sebelumnya
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={page >= meta.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          )}
        </div>
      )}

      {/* Create Reflection Modal */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Mulai Refleksi Baru</DialogTitle>
            <DialogDescription>
              Hanya judul dan tanggal yang wajib diisi. Isi refleksi dapat dilanjutkan dan tersimpan
              otomatis di editor.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleCreateEntrySubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="reflection-title">Judul Refleksi</Label>
              <Input
                id="reflection-title"
                value={newTitle}
                onChange={(e) => setNewTitle(e.target.value)}
                placeholder="Mis. Tinjauan Pekan Keempat"
                maxLength={200}
                required
              />
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="reflection-date">Tanggal</Label>
                <Input
                  id="reflection-date"
                  type="date"
                  value={newDate}
                  onChange={(e) => setNewDate(e.target.value)}
                  className="font-mono tabular-nums"
                  required
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="reflection-period">Periode</Label>
                <Select
                  value={newPeriod}
                  onValueChange={(v) => setNewPeriod(v as ReflectionPeriodType)}
                >
                  <SelectTrigger id="reflection-period">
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

            <div className="space-y-1.5">
              <Label htmlFor="reflection-template">Template Kerangka</Label>
              <Select value={newTemplateId} onValueChange={setNewTemplateId}>
                <SelectTrigger id="reflection-template">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Tanpa Template (Catatan Bebas)</SelectItem>
                  {activeTemplates.map((tpl) => (
                    <SelectItem key={tpl.id} value={tpl.id}>
                      {tpl.title} {tpl.is_system ? '(Sistem)' : ''}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={!newTitle.trim() || !newDate || createEntry.isPending}
              >
                {createEntry.isPending ? 'Menyiapkan...' : 'Buka Editor'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Manage Templates Modal */}
      <Dialog open={manageTemplatesOpen} onOpenChange={setManageTemplatesOpen}>
        <DialogContent className="max-h-[85vh] max-w-2xl overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Kelola Template Refleksi</DialogTitle>
            <DialogDescription>
              Template SSCC bawaan sistem bersifat baca-saja. Kamu dapat membuat dan mengatur template
              refleksi kustom sesuai kebutuhanmu.
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Switch
                  id="show-archived-tpl"
                  checked={showArchivedTemplates}
                  onCheckedChange={setShowArchivedTemplates}
                />
                <Label htmlFor="show-archived-tpl" className="cursor-pointer text-xs text-ink-secondary">
                  Tampilkan template terarsip
                </Label>
              </div>
              <Button type="button" size="sm" className="gap-1.5" onClick={openCreateTemplateForm}>
                <Plus className="h-4 w-4" strokeWidth={1.75} />
                <span>Template Kustom Baru</span>
              </Button>
            </div>

            {loadingAllTemplates ? (
              <div className="space-y-2">
                <Skeleton className="h-20 w-full" />
                <Skeleton className="h-20 w-full" />
              </div>
            ) : (
              <div className="space-y-2.5">
                {managedTemplates.map((tpl) => (
                  <div
                    key={tpl.id}
                    className={cn(
                      'rounded-xl border border-subtle bg-canvas/50 p-4',
                      tpl.archived_at && 'opacity-70',
                    )}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <div className="space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-sm font-semibold text-ink">{tpl.title}</span>
                          {tpl.is_system ? (
                            <Badge variant="secondary" className="gap-1 text-[11px]">
                              <Lock className="h-3 w-3" strokeWidth={1.75} />
                              Template Sistem
                            </Badge>
                          ) : (
                            <Badge variant="outline" className="gap-1 text-[11px]">
                              <Layers className="h-3 w-3" strokeWidth={1.75} />
                              Kustom
                            </Badge>
                          )}
                          {tpl.archived_at && (
                            <Badge variant="outline" className="text-[11px]">
                              Arsip
                            </Badge>
                          )}
                        </div>
                        {tpl.description && (
                          <p className="text-xs text-ink-secondary">{tpl.description}</p>
                        )}
                        <p className="font-mono text-[11px] tabular-nums text-ink-secondary">
                          {tpl.prompts.map((p) => p.label).join(' · ')}
                        </p>
                      </div>

                      {!tpl.is_system && (
                        <div className="flex shrink-0 items-center gap-1">
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="h-8 px-2"
                            title="Ubah template"
                            onClick={() => openEditTemplateForm(tpl)}
                          >
                            <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                          </Button>
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="h-8 px-2"
                            title={tpl.archived_at ? 'Pulihkan template' : 'Arsipkan template'}
                            onClick={() => handleArchiveTemplate(tpl)}
                          >
                            {tpl.archived_at ? (
                              <ArchiveRestore className="h-3.5 w-3.5" strokeWidth={1.75} />
                            ) : (
                              <Archive className="h-3.5 w-3.5" strokeWidth={1.75} />
                            )}
                          </Button>
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="h-8 px-2 text-ink-secondary hover:text-danger"
                            title="Hapus template"
                            onClick={() => setDeleteTemplateTarget(tpl)}
                          >
                            <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                          </Button>
                        </div>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </DialogContent>
      </Dialog>

      {/* Create / Edit Custom Template Modal */}
      <Dialog open={tplFormOpen} onOpenChange={setTplFormOpen}>
        <DialogContent className="max-h-[85vh] max-w-xl overflow-y-auto">
          <DialogHeader>
            <DialogTitle>
              {editingTemplate ? 'Ubah Template Kustom' : 'Buat Template Refleksi Kustom'}
            </DialogTitle>
            <DialogDescription>
              Susun urutan pertanyaan reflektif yang paling sesuai dengan ritmemu.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleTemplateSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="tpl-title">Nama Template</Label>
              <Input
                id="tpl-title"
                value={tplTitle}
                onChange={(e) => setTplTitle(e.target.value)}
                placeholder="Mis. Evaluasi Akhir Pekan"
                maxLength={150}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="tpl-desc">Deskripsi Singkat (Opsional)</Label>
              <Textarea
                id="tpl-desc"
                value={tplDescription}
                onChange={(e) => setTplDescription(e.target.value)}
                placeholder="Kapan atau untuk tujuan apa template ini digunakan..."
                rows={2}
              />
            </div>

            <div className="space-y-2.5">
              <div className="flex items-center justify-between">
                <Label>Daftar Pertanyaan ({tplPrompts.length}/12)</Label>
                <Button type="button" variant="outline" size="sm" onClick={addPromptRow}>
                  <Plus className="mr-1 h-3.5 w-3.5" strokeWidth={1.75} />
                  Tambah Pertanyaan
                </Button>
              </div>

              <div className="space-y-2.5">
                {tplPrompts.map((prompt, idx) => (
                  <div
                    key={`${idx}-${prompt.key}`}
                    className="space-y-2 rounded-xl border border-subtle bg-canvas/50 p-3"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-mono text-xs font-semibold tabular-nums text-ink-secondary">
                        Pertanyaan #{idx + 1}
                      </span>
                      <div className="flex items-center gap-1">
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          className="h-7 px-1.5"
                          disabled={idx === 0}
                          title="Geser ke atas"
                          onClick={() => movePromptRow(idx, -1)}
                        >
                          <ArrowUp className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          className="h-7 px-1.5"
                          disabled={idx === tplPrompts.length - 1}
                          title="Geser ke bawah"
                          onClick={() => movePromptRow(idx, 1)}
                        >
                          <ArrowDown className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          className="h-7 px-1.5 text-ink-secondary hover:text-danger"
                          disabled={tplPrompts.length <= 1}
                          title="Hapus pertanyaan"
                          onClick={() => removePromptRow(idx)}
                        >
                          <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </Button>
                      </div>
                    </div>

                    <Input
                      value={prompt.label}
                      onChange={(e) => {
                        const val = e.target.value;
                        setTplPrompts((prev) =>
                          prev.map((item, i) => (i === idx ? { ...item, label: val } : item)),
                        );
                      }}
                      placeholder="Label pertanyaan (wajib)"
                      maxLength={120}
                      required
                    />
                    <Input
                      value={prompt.placeholder}
                      onChange={(e) => {
                        const val = e.target.value;
                        setTplPrompts((prev) =>
                          prev.map((item, i) => (i === idx ? { ...item, placeholder: val } : item)),
                        );
                      }}
                      placeholder="Kalimat pemantik / placeholder (opsional)"
                    />
                  </div>
                ))}
              </div>
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setTplFormOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createTemplate.isPending || updateTemplate.isPending}
              >
                {createTemplate.isPending || updateTemplate.isPending
                  ? 'Menyimpan...'
                  : editingTemplate
                    ? 'Simpan Perubahan'
                    : 'Simpan Template'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Confirm Delete Entry */}
      <ConfirmDialog
        open={Boolean(deleteEntryTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteEntryTarget(null);
        }}
        title="Hapus Catatan Refleksi"
        description={`Catatan "${deleteEntryTarget?.title ?? ''}" akan dihapus dari riwayat refleksi Anda.`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteEntry.isPending}
        onConfirm={handleDeleteEntry}
      />

      {/* Confirm Delete Custom Template */}
      <ConfirmDialog
        open={Boolean(deleteTemplateTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTemplateTarget(null);
        }}
        title="Hapus Template Kustom"
        description={`Template "${deleteTemplateTarget?.title ?? ''}" akan dihapus. Catatan refleksi lama yang pernah memakai template ini tetap aman tersimpan.`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteTemplate.isPending}
        onConfirm={handleDeleteTemplate}
      />
    </div>
  );
}
