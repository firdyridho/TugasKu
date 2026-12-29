import * as React from 'react';
import { Link } from 'react-router-dom';
import {
  Download,
  ExternalLink,
  FileText,
  FolderOpen,
  Link2,
  Plus,
  Search,
  Trash2,
  UploadCloud,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { UploadProgressModal } from '@/components/common/UploadProgressModal';
import {
  detectClientPlatformLabel,
  formatBytes,
  getUploadStreamUrl,
  useCreateUpload,
  useDeleteUpload,
  useLinkUploadToTask,
  useUploads,
  type UploadDTO,
  type UploadScope,
  type UploadType,
} from '@/lib/api/uploads';
import type { CourseExamDTO } from '@/lib/api/courses';
import type { TaskDTO } from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';
import { cn } from '@/lib/utils';

const SCOPE_OPTIONS: { value: UploadScope; label: string }[] = [
  { value: 'all', label: 'Semua' },
  { value: 'task_linked', label: 'Terkait Tugas' },
  { value: 'general', label: 'Materi Umum' },
  { value: 'uts', label: 'Paket UTS' },
  { value: 'uas', label: 'Paket UAS' },
];

const UPLOAD_TYPE_LABELS: Record<UploadType, string> = {
  material: 'Materi',
  submission: 'Lampiran Tugas',
  resource: 'Referensi',
  other: 'Lainnya',
};

interface CourseMaterialsSectionProps {
  courseId: string;
  courseTasks: TaskDTO[];
  exams: CourseExamDTO[];
}

export function CourseMaterialsSection({
  courseId,
  courseTasks,
  exams,
}: CourseMaterialsSectionProps) {
  const [scope, setScope] = React.useState<UploadScope>('all');
  const [search, setSearch] = React.useState('');

  // Upload/link form state
  const [dragActive, setDragActive] = React.useState(false);
  const [modalOpen, setModalOpen] = React.useState(false);
  const [title, setTitle] = React.useState('');
  const [uploadType, setUploadType] = React.useState<UploadType>('material');
  const [selectedFile, setSelectedFile] = React.useState<File | null>(null);
  const [linkUrl, setLinkUrl] = React.useState('');
  const [notes, setNotes] = React.useState('');
  const [taskId, setTaskId] = React.useState<string>('none');
  const [examId, setExamId] = React.useState<string>('none');

  // Link general material to task modal
  const [linkTarget, setLinkTarget] = React.useState<UploadDTO | null>(null);
  const [linkTaskValue, setLinkTaskValue] = React.useState<string>('none');
  const [deleteTarget, setDeleteTarget] = React.useState<UploadDTO | null>(null);

  // Upload progress state
  const [uploadState, setUploadState] = React.useState<{
    active: boolean;
    fileName: string;
    fileSize: number;
    progress: number;
  }>({ active: false, fileName: '', fileSize: 0, progress: 0 });
  const abortRef = React.useRef<AbortController | null>(null);
  const fileInputRef = React.useRef<HTMLInputElement | null>(null);

  const { data: res, isLoading } = useUploads({
    course_id: courseId,
    scope,
    search,
    per_page: 50,
  });
  const uploads = res?.data ?? [];

  const createUpload = useCreateUpload();
  const linkUpload = useLinkUploadToTask();
  const deleteUpload = useDeleteUpload();

  const detectedPlatform = React.useMemo(
    () => (linkUrl.trim() ? detectClientPlatformLabel(linkUrl) : null),
    [linkUrl],
  );

  function openWithFile(file?: File) {
    setSelectedFile(file ?? null);
    setTitle(file ? file.name.replace(/\.[^.]+$/, '') : '');
    setUploadType('material');
    setLinkUrl('');
    setNotes('');
    setTaskId('none');
    setExamId('none');
    setModalOpen(true);
  }

  function handleDrop(e: React.DragEvent) {
    e.preventDefault();
    e.stopPropagation();
    setDragActive(false);
    const file = e.dataTransfer.files?.[0];
    if (file) openWithFile(file);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!selectedFile && !linkUrl.trim()) {
      toast.error('Pilih berkas atau masukkan tautan URL materi.');
      return;
    }
    if (selectedFile && selectedFile.size > 25 * 1024 * 1024) {
      toast.error('Ukuran berkas melebihi batas maksimal 25 MB.');
      return;
    }

    const controller = new AbortController();
    abortRef.current = controller;

    if (selectedFile) {
      setUploadState({
        active: true,
        fileName: selectedFile.name,
        fileSize: selectedFile.size,
        progress: 0,
      });
    }

    try {
      await createUpload.mutateAsync({
        payload: {
          course_id: courseId,
          task_id: taskId === 'none' ? null : taskId,
          exam_id: examId === 'none' ? null : examId,
          upload_type: uploadType,
          title: title.trim() || selectedFile?.name || 'Materi',
          link_url: linkUrl.trim() || null,
          notes: notes.trim() || null,
          file: selectedFile,
        },
        onProgress: (p) => setUploadState((prev) => ({ ...prev, progress: p })),
        signal: controller.signal,
      });
      toast.success('Materi berhasil disimpan.');
      setModalOpen(false);
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        toast.info('Unggahan dibatalkan.');
      } else if (err instanceof ApiError) {
        toast.error(err.details[0]?.message ?? err.message);
      } else {
        toast.error('Gagal mengunggah materi.');
      }
    } finally {
      setUploadState({ active: false, fileName: '', fileSize: 0, progress: 0 });
      abortRef.current = null;
    }
  }

  async function handleLinkSave() {
    if (!linkTarget) return;
    try {
      await linkUpload.mutateAsync({
        id: linkTarget.id,
        task_id: linkTaskValue === 'none' ? null : linkTaskValue,
      });
      toast.success(linkTaskValue === 'none' ? 'Tautan tugas dilepas.' : 'Materi ditautkan ke tugas.');
      setLinkTarget(null);
    } catch {
      toast.error('Gagal menautkan materi.');
    }
  }

  async function handleDelete() {
    if (!deleteTarget) return;
    try {
      await deleteUpload.mutateAsync(deleteTarget.id);
      toast.success('Materi dihapus.');
      setDeleteTarget(null);
    } catch {
      toast.error('Gagal menghapus materi.');
    }
  }

  return (
    <div className="space-y-4">
      {/* Drag & Drop Quick Zone */}
      <div
        onDragEnter={(e) => {
          e.preventDefault();
          setDragActive(true);
        }}
        onDragOver={(e) => {
          e.preventDefault();
          setDragActive(true);
        }}
        onDragLeave={() => setDragActive(false)}
        onDrop={handleDrop}
        className={cn(
          'flex flex-col items-center justify-between gap-4 rounded-xl border-2 border-dashed p-5 transition-colors sm:flex-row',
          dragActive
            ? 'border-burgundy bg-burgundy/5'
            : 'border-subtle bg-surface',
        )}
      >
        <div className="flex items-center gap-3.5">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-subtle bg-elevated text-burgundy">
            <UploadCloud className="h-5 w-5" strokeWidth={1.75} />
          </div>
          <div>
            <p className="text-sm font-medium text-ink">
              Seret berkas ke sini atau tambah materi / tautan
            </p>
            <p className="text-xs text-ink-secondary">
              PDF, Office, Gambar, Video MP4/MOV, ZIP, TXT — maks 25 MB atau tautan YouTube / Drive / Figma.
            </p>
          </div>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-2">
          <input
            ref={fileInputRef}
            type="file"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) openWithFile(f);
              e.target.value = '';
            }}
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => fileInputRef.current?.click()}
            className="gap-1.5"
          >
            <UploadCloud className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>Pilih Berkas</span>
          </Button>
          <Button type="button" size="sm" onClick={() => openWithFile(undefined)} className="gap-1.5">
            <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>Tambah Tautan / Materi</span>
          </Button>
        </div>
      </div>

      {/* Filters & Search */}
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-1.5">
          {SCOPE_OPTIONS.map((opt) => (
            <button
              key={opt.value}
              type="button"
              onClick={() => setScope(opt.value)}
              className={cn(
                'rounded-lg px-2.5 py-1.5 text-xs font-medium transition-colors',
                scope === opt.value
                  ? 'bg-burgundy text-white'
                  : 'bg-canvas text-ink-secondary hover:text-ink',
              )}
            >
              {opt.label}
            </button>
          ))}
        </div>

        <div className="relative sm:w-64">
          <Search
            className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-ink-secondary"
            strokeWidth={1.75}
          />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari judul atau nama berkas..."
            className="h-9 pl-8 text-sm"
          />
        </div>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-24 w-full rounded-xl" />
          ))}
        </div>
      ) : uploads.length === 0 ? (
        <Card className="border-dashed">
          <CardContent className="flex flex-col items-center justify-center py-10 text-center">
            <FolderOpen className="h-8 w-8 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-sm font-medium text-ink">Belum ada materi pada filter ini</p>
            <p className="mt-1 text-xs text-ink-secondary">
              Unggah slide dosen, rekaman YouTube, atau tautkan materi umum ke tugas atau paket UTS/UAS.
            </p>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-2.5">
          {uploads.map((u) => (
            <Card key={u.id} className="transition-colors hover:border-burgundy/40">
              <CardContent className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="min-w-0 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Badge variant="outline" className="text-[11px]">
                      {UPLOAD_TYPE_LABELS[u.upload_type]}
                    </Badge>
                    {u.platform_label && (
                      <Badge variant="secondary" className="text-[11px]">
                        {u.platform_label}
                      </Badge>
                    )}
                    {u.exam_type && (
                      <Badge variant="gold" className="text-[11px] uppercase">
                        Paket {u.exam_type}
                      </Badge>
                    )}
                    {u.task_title ? (
                      <Badge variant="secondary" className="gap-1 text-[11px]">
                        <Link2 className="h-3 w-3" strokeWidth={1.75} />
                        <span className="max-w-[160px] truncate">{u.task_title}</span>
                      </Badge>
                    ) : (
                      <Badge variant="outline" className="text-[11px] text-ink-secondary">
                        Materi Umum
                      </Badge>
                    )}
                  </div>

                  <Link
                    to={`/materials/${u.id}`}
                    className="block truncate font-display text-lg text-ink hover:text-burgundy hover:underline"
                  >
                    {u.title}
                  </Link>

                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-secondary">
                    {u.original_filename && (
                      <span className="inline-flex items-center gap-1 truncate">
                        <FileText className="h-3.5 w-3.5" strokeWidth={1.75} />
                        <span className="max-w-[220px] truncate">{u.original_filename}</span>
                      </span>
                    )}
                    {u.file_size > 0 && (
                      <span className="font-mono tabular-nums">{formatBytes(u.file_size)}</span>
                    )}
                    {u.extra_links.length > 0 && (
                      <span className="font-mono tabular-nums">
                        +{u.extra_links.length} tautan tambahan
                      </span>
                    )}
                  </div>
                </div>

                <div className="flex shrink-0 flex-wrap items-center gap-1.5">
                  <Button asChild variant="outline" size="sm">
                    <Link to={`/materials/${u.id}`}>Detail</Link>
                  </Button>
                  {u.has_file && (
                    <Button asChild variant="ghost" size="sm" title="Unduh berkas">
                      <a href={getUploadStreamUrl(u.id, 'attachment')}>
                        <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </a>
                    </Button>
                  )}
                  {u.link_url && (
                    <Button asChild variant="ghost" size="sm" title="Buka tautan eksternal">
                      <a href={u.link_url} target="_blank" rel="noreferrer">
                        <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </a>
                    </Button>
                  )}
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setLinkTarget(u);
                      setLinkTaskValue(u.task_id ?? 'none');
                    }}
                    title="Tautkan ke tugas"
                  >
                    <Link2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => setDeleteTarget(u)}
                    className="text-danger hover:text-danger"
                    title="Hapus materi"
                  >
                    <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Upload / Link Create Modal */}
      <Dialog open={modalOpen} onOpenChange={setModalOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Tambah Materi Kuliah
            </DialogTitle>
            <DialogDescription>
              Unggah berkas (maks 25 MB), masukkan tautan pembelajaran, atau keduanya sekaligus.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="mat-title">Judul Materi *</Label>
              <Input
                id="mat-title"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Contoh: Slide Pertemuan 4 — Tree & Graph"
                required
              />
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Jenis Unggahan</Label>
                <Select value={uploadType} onValueChange={(v) => setUploadType(v as UploadType)}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="material">Materi</SelectItem>
                    <SelectItem value="resource">Referensi</SelectItem>
                    <SelectItem value="submission">Lampiran Tugas</SelectItem>
                    <SelectItem value="other">Lainnya</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="mat-file">Berkas Lokal (Opsional)</Label>
                <Input
                  id="mat-file"
                  type="file"
                  onChange={(e) => {
                    const f = e.target.files?.[0] ?? null;
                    setSelectedFile(f);
                    if (f && !title.trim()) {
                      setTitle(f.name.replace(/\.[^.]+$/, ''));
                    }
                  }}
                />
                {selectedFile && (
                  <p className="font-mono text-[11px] text-ink-secondary tabular-nums">
                    {selectedFile.name} ({formatBytes(selectedFile.size)})
                  </p>
                )}
              </div>
            </div>

            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <Label htmlFor="mat-link">Tautan URL (Opsional)</Label>
                {detectedPlatform && (
                  <Badge variant="gold" className="text-[10px]">
                    Terdeteksi: {detectedPlatform}
                  </Badge>
                )}
              </div>
              <Input
                id="mat-link"
                type="url"
                value={linkUrl}
                onChange={(e) => setLinkUrl(e.target.value)}
                placeholder="https://youtube.com/... atau https://drive.google.com/..."
              />
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label>Tautkan ke Tugas</Label>
                <Select value={taskId} onValueChange={setTaskId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Materi Umum (Tanpa Tugas)</SelectItem>
                    {courseTasks.map((t) => (
                      <SelectItem key={t.id} value={t.id}>
                        {t.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>Masukkan ke Paket Ujian</Label>
                <Select value={examId} onValueChange={setExamId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Tidak masuk paket</SelectItem>
                    {exams.map((ex) => (
                      <SelectItem key={ex.id} value={ex.id}>
                        {ex.exam_type.toUpperCase()} — {ex.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="mat-notes">Catatan Singkat</Label>
              <Textarea
                id="mat-notes"
                rows={2}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Ringkasan topik atau menit penting video..."
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setModalOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createUpload.isPending}>
                {createUpload.isPending ? 'Menyimpan...' : 'Simpan Materi'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Link to Task Modal */}
      <Dialog open={Boolean(linkTarget)} onOpenChange={(o) => !o && setLinkTarget(null)}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-xl font-normal">
              Tautkan Materi ke Tugas
            </DialogTitle>
            <DialogDescription>
              Hubungkan “{linkTarget?.title}” ke salah satu tugas pada mata kuliah ini.
            </DialogDescription>
          </DialogHeader>
          <Select value={linkTaskValue} onValueChange={setLinkTaskValue}>
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">Jadikan Materi Umum (Lepas Tugas)</SelectItem>
              {courseTasks.map((t) => (
                <SelectItem key={t.id} value={t.id}>
                  {t.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setLinkTarget(null)}>
              Batal
            </Button>
            <Button type="button" onClick={handleLinkSave} disabled={linkUpload.isPending}>
              {linkUpload.isPending ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(o) => !o && setDeleteTarget(null)}
        title="Hapus Materi?"
        description={`Materi "${deleteTarget?.title ?? ''}" akan dihapus dari mata kuliah ini.`}
        confirmLabel="Hapus Materi"
        destructive
        loading={deleteUpload.isPending}
        onConfirm={handleDelete}
      />

      <UploadProgressModal
        open={uploadState.active}
        fileName={uploadState.fileName}
        fileSize={uploadState.fileSize}
        progress={uploadState.progress}
        onCancel={() => abortRef.current?.abort()}
      />
    </div>
  );
}
