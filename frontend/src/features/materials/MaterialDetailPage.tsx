import * as React from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  ArrowLeft,
  BookOpen,
  CheckSquare,
  Copy,
  Download,
  ExternalLink,
  FileText,
  Layers,
  Pencil,
  Plus,
  Trash2,
  Users,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import {
  extractYouTubeVideoId,
  formatBytes,
  getUploadStreamUrl,
  useDeleteUpload,
  useUpdateUpload,
  useUploadDetail,
  type ExtraLinkDTO,
  type UploadType,
} from '@/lib/api/uploads';
import { useTasks } from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';

export function MaterialDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: material, isLoading, isError } = useUploadDetail(id);
  const updateUpload = useUpdateUpload();
  const deleteUpload = useDeleteUpload();

  const { data: contextTasksRes } = useTasks(
    {
      course_id: material?.course_id ?? undefined,
      org_id: material?.org_id ?? undefined,
      per_page: 50,
    },
  );
  const contextTasks = contextTasksRes?.data ?? [];

  const [editOpen, setEditOpen] = React.useState(false);
  const [deleteOpen, setDeleteOpen] = React.useState(false);

  // Unified Edit Modal fields
  const [editTitle, setEditTitle] = React.useState('');
  const [editType, setEditType] = React.useState<UploadType>('material');
  const [editLinkUrl, setEditLinkUrl] = React.useState('');
  const [editNotes, setEditNotes] = React.useState('');
  const [editTaskId, setEditTaskId] = React.useState<string>('none');
  const [editExtraLinks, setEditExtraLinks] = React.useState<ExtraLinkDTO[]>([]);

  function openEdit() {
    if (!material) return;
    setEditTitle(material.title);
    setEditType(material.upload_type);
    setEditLinkUrl(material.link_url ?? '');
    setEditNotes(material.notes ?? '');
    setEditTaskId(material.task_id ?? 'none');
    setEditExtraLinks(material.extra_links.map((l) => ({ ...l })));
    setEditOpen(true);
  }

  async function handleCopy(url: string) {
    try {
      await navigator.clipboard.writeText(url);
      toast.success('Tautan disalin ke clipboard.');
    } catch {
      toast.error('Tidak dapat menyalin tautan.');
    }
  }

  async function handleSaveEdit(e: React.FormEvent) {
    e.preventDefault();
    if (!material) return;
    try {
      await updateUpload.mutateAsync({
        id: material.id,
        data: {
          title: editTitle.trim(),
          upload_type: editType,
          link_url: editLinkUrl.trim() || null,
          notes: editNotes.trim() || null,
          task_id: editTaskId === 'none' ? null : editTaskId,
          extra_links: editExtraLinks.filter((l) => l.url.trim() !== ''),
        },
      });
      toast.success('Materi berhasil diperbarui.');
      setEditOpen(false);
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal memperbarui materi.');
    }
  }

  async function handleDelete() {
    if (!material) return;
    try {
      await deleteUpload.mutateAsync(material.id);
      toast.success('Materi dihapus.');
      if (material.course_id) navigate(`/courses/${material.course_id}`, { replace: true });
      else if (material.org_id) navigate(`/organisations/${material.org_id}`, { replace: true });
      else navigate('/tasks', { replace: true });
    } catch {
      toast.error('Gagal menghapus materi.');
    }
  }

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </div>
    );
  }

  if (isError || !material) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center py-12 text-center">
          <p className="font-display text-xl text-ink">Materi tidak ditemukan</p>
          <Button asChild variant="outline" className="mt-4">
            <Link to="/courses">Kembali ke Mata Kuliah</Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  const ytId = extractYouTubeVideoId(material.link_url);
  const inlineUrl = material.has_file ? getUploadStreamUrl(material.id, 'inline') : null;
  const downloadUrl = material.has_file ? getUploadStreamUrl(material.id, 'attachment') : null;
  const mime = (material.mime_type ?? '').toLowerCase();
  const isPdf = mime.includes('pdf');
  const isImage = mime.startsWith('image/');
  const isVideo = mime.startsWith('video/');
  const isText = mime.startsWith('text/plain');

  const backHref = material.course_id
    ? `/courses/${material.course_id}`
    : material.org_id
      ? `/organisations/${material.org_id}`
      : '/tasks';
  const backLabel = material.course_title ?? material.org_name ?? 'Tugas';

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2 text-xs text-ink-secondary">
        <Link to={backHref} className="inline-flex items-center gap-1 hover:text-ink">
          <ArrowLeft className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>{backLabel}</span>
        </Link>
        <span>/</span>
        <span className="truncate font-medium text-ink">{material.title}</span>
      </div>

      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline" className="uppercase">
              {material.upload_type}
            </Badge>
            {material.platform_label && <Badge variant="gold">{material.platform_label}</Badge>}
            {material.exam_type && (
              <Badge variant="secondary" className="uppercase">
                Paket {material.exam_type}
              </Badge>
            )}
          </div>
          <h1 className="font-display text-3xl tracking-tight text-ink">{material.title}</h1>
          {material.original_filename && (
            <p className="text-xs text-ink-secondary">
              {material.original_filename}
              {material.file_size > 0 && (
                <span className="ml-2 font-mono tabular-nums">
                  ({formatBytes(material.file_size)})
                </span>
              )}
            </p>
          )}
        </div>

        <div className="flex shrink-0 flex-wrap items-center gap-2">
          {downloadUrl && (
            <Button asChild size="sm" className="gap-1.5">
              <a href={downloadUrl}>
                <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Unduh Berkas</span>
              </a>
            </Button>
          )}
          <Button type="button" variant="outline" size="sm" onClick={openEdit} className="gap-1.5">
            <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>Ubah Materi</span>
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => setDeleteOpen(true)}
            className="text-danger hover:text-danger"
          >
            <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
          </Button>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-12">
        {/* Main Smart Media Renderer */}
        <div className="space-y-6 lg:col-span-8">
          {/* 1. YouTube 16:9 Embed */}
          {ytId && (
            <Card className="overflow-hidden">
              <div className="aspect-video w-full bg-black">
                <iframe
                  title={material.title}
                  src={`https://www.youtube.com/embed/${ytId}`}
                  className="h-full w-full"
                  allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                  allowFullScreen
                />
              </div>
            </Card>
          )}

          {/* 2. External Link Card */}
          {material.link_url && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">Tautan Sumber Utama</CardTitle>
                <CardDescription className="truncate font-mono text-xs">
                  {material.link_url}
                </CardDescription>
              </CardHeader>
              <CardContent className="flex flex-wrap gap-2">
                <Button asChild size="sm" className="gap-1.5">
                  <a href={material.link_url} target="_blank" rel="noreferrer">
                    <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>Buka di {material.platform_label || 'Tab Baru'}</span>
                  </a>
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => material.link_url && handleCopy(material.link_url)}
                  className="gap-1.5"
                >
                  <Copy className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Salin Tautan</span>
                </Button>
              </CardContent>
            </Card>
          )}

          {/* 3. Inline File Stream Preview */}
          {material.has_file && inlineUrl && (
            <Card>
              <CardHeader className="pb-3">
                <div className="flex items-center justify-between gap-2">
                  <CardTitle className="flex items-center gap-2 text-base">
                    <FileText className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                    <span>Pratinjau Berkas</span>
                  </CardTitle>
                  <a
                    href={inlineUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-1 text-xs font-medium text-burgundy hover:underline"
                  >
                    <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                    <span>Buka Penuh</span>
                  </a>
                </div>
              </CardHeader>
              <CardContent>
                {isImage ? (
                  <img
                    src={inlineUrl}
                    alt={material.title}
                    className="max-h-[540px] w-full rounded-lg border border-subtle object-contain bg-elevated"
                  />
                ) : isPdf || isText ? (
                  <iframe
                    title={material.original_filename ?? material.title}
                    src={inlineUrl}
                    className="h-[560px] w-full rounded-lg border border-subtle bg-elevated"
                  />
                ) : isVideo ? (
                  <video
                    src={inlineUrl}
                    controls
                    className="max-h-[480px] w-full rounded-lg border border-subtle bg-black"
                  />
                ) : (
                  <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-subtle py-10 text-center">
                    <FileText className="h-8 w-8 text-ink-secondary" strokeWidth={1.5} />
                    <p className="mt-2 text-sm font-medium text-ink">
                      Pratinjau langsung tidak tersedia untuk format berkas ini
                    </p>
                    <p className="mt-1 text-xs text-ink-secondary">
                      Silakan unduh berkas untuk membukanya secara lokal.
                    </p>
                    {downloadUrl && (
                      <Button asChild size="sm" className="mt-4 gap-1.5">
                        <a href={downloadUrl}>
                          <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                          <span>Unduh ({formatBytes(material.file_size)})</span>
                        </a>
                      </Button>
                    )}
                  </div>
                )}
              </CardContent>
            </Card>
          )}

          {/* Notes */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Catatan Materi</CardTitle>
            </CardHeader>
            <CardContent>
              {material.notes ? (
                <p className="whitespace-pre-wrap text-sm leading-relaxed text-ink">
                  {material.notes}
                </p>
              ) : (
                <p className="text-xs text-ink-secondary">
                  Belum ada catatan. Gunakan tombol Ubah Materi untuk menambahkan ringkasan.
                </p>
              )}
            </CardContent>
          </Card>

          {/* Extra Links JSONB */}
          {material.extra_links.length > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Tautan Referensi Tambahan</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                {material.extra_links.map((item, idx) => (
                  <div
                    key={`${item.url}-${idx}`}
                    className="flex flex-col justify-between gap-2 rounded-lg border border-subtle bg-elevated px-3.5 py-2.5 sm:flex-row sm:items-center"
                  >
                    <div className="min-w-0">
                      <p className="text-sm font-medium text-ink">{item.label}</p>
                      <p className="truncate font-mono text-xs text-ink-secondary">{item.url}</p>
                    </div>
                    <div className="flex shrink-0 items-center gap-1.5">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => handleCopy(item.url)}
                      >
                        <Copy className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                      <Button asChild variant="outline" size="sm">
                        <a href={item.url} target="_blank" rel="noreferrer">
                          <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </a>
                      </Button>
                    </div>
                  </div>
                ))}
              </CardContent>
            </Card>
          )}
        </div>

        {/* Right Column: Context & Relation Card */}
        <div className="space-y-6 lg:col-span-4">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Relasi Akademik & Tugas</CardTitle>
              <CardDescription>
                Konteks tempat materi ini digunakan agar mudah ditelusuri kembali.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              {material.course_id && (
                <Link
                  to={`/courses/${material.course_id}`}
                  className="flex items-center gap-2.5 rounded-lg border border-subtle bg-elevated p-3 hover:border-burgundy/50"
                >
                  <BookOpen className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                  <div className="min-w-0">
                    <p className="text-[11px] uppercase tracking-wider text-ink-secondary">
                      Mata Kuliah
                    </p>
                    <p className="truncate font-medium text-ink">{material.course_title}</p>
                  </div>
                </Link>
              )}

              {material.org_id && (
                <Link
                  to={`/organisations/${material.org_id}`}
                  className="flex items-center gap-2.5 rounded-lg border border-subtle bg-elevated p-3 hover:border-burgundy/50"
                >
                  <Users className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                  <div className="min-w-0">
                    <p className="text-[11px] uppercase tracking-wider text-ink-secondary">
                      Organisasi
                    </p>
                    <p className="truncate font-medium text-ink">{material.org_name}</p>
                  </div>
                </Link>
              )}

              {material.task_id ? (
                <Link
                  to={`/tasks/${material.task_id}`}
                  className="flex items-center gap-2.5 rounded-lg border border-subtle bg-elevated p-3 hover:border-burgundy/50"
                >
                  <CheckSquare className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                  <div className="min-w-0">
                    <p className="text-[11px] uppercase tracking-wider text-ink-secondary">
                      Tugas Tertaut
                    </p>
                    <p className="truncate font-medium text-ink">{material.task_title}</p>
                  </div>
                </Link>
              ) : (
                <div className="rounded-lg border border-dashed border-subtle p-3 text-xs text-ink-secondary">
                  Belum ditautkan ke tugas spesifik (Materi Umum).
                </div>
              )}

              {material.exam_id && (
                <div className="flex items-center gap-2.5 rounded-lg border border-subtle bg-elevated p-3">
                  <Layers className="h-4 w-4 text-gold" strokeWidth={1.75} />
                  <div className="min-w-0">
                    <p className="text-[11px] uppercase tracking-wider text-ink-secondary">
                      Paket {material.exam_type?.toUpperCase()}
                    </p>
                    <p className="truncate font-medium text-ink">{material.exam_title}</p>
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Unified Edit Modal */}
      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">Ubah Materi</DialogTitle>
            <DialogDescription>
              Perbarui judul, tautan utama, catatan, tugas tertaut, maupun tautan referensi tambahan.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleSaveEdit} className="space-y-4">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="mu-title">Judul Materi *</Label>
                <Input
                  id="mu-title"
                  value={editTitle}
                  onChange={(e) => setEditTitle(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-1.5">
                <Label>Jenis</Label>
                <Select value={editType} onValueChange={(v) => setEditType(v as UploadType)}>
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
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="mu-link">Tautan Utama</Label>
              <Input
                id="mu-link"
                type="url"
                value={editLinkUrl}
                onChange={(e) => setEditLinkUrl(e.target.value)}
                placeholder="https://..."
              />
            </div>

            <div className="space-y-1.5">
              <Label>Tautkan ke Tugas</Label>
              <Select value={editTaskId} onValueChange={setEditTaskId}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Materi Umum (Tanpa Tugas)</SelectItem>
                  {contextTasks.map((t) => (
                    <SelectItem key={t.id} value={t.id}>
                      {t.title}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="mu-notes">Catatan</Label>
              <Textarea
                id="mu-notes"
                rows={3}
                value={editNotes}
                onChange={(e) => setEditNotes(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label>Tautan Tambahan</Label>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    setEditExtraLinks((prev) => [...prev, { label: '', url: '' }])
                  }
                  className="h-7 gap-1 px-2 text-xs"
                >
                  <Plus className="h-3 w-3" />
                  <span>Tambah Baris</span>
                </Button>
              </div>
              {editExtraLinks.map((row, idx) => (
                <div key={idx} className="grid grid-cols-1 gap-2 sm:grid-cols-12">
                  <Input
                    className="sm:col-span-4"
                    placeholder="Label (otomatis jika kosong)"
                    value={row.label}
                    onChange={(e) =>
                      setEditExtraLinks((prev) =>
                        prev.map((r, i) => (i === idx ? { ...r, label: e.target.value } : r)),
                      )
                    }
                  />
                  <Input
                    className="sm:col-span-7"
                    type="url"
                    placeholder="https://..."
                    value={row.url}
                    onChange={(e) =>
                      setEditExtraLinks((prev) =>
                        prev.map((r, i) => (i === idx ? { ...r, url: e.target.value } : r)),
                      )
                    }
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="sm:col-span-1 text-danger"
                    onClick={() =>
                      setEditExtraLinks((prev) => prev.filter((_, i) => i !== idx))
                    }
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              ))}
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setEditOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={updateUpload.isPending}>
                {updateUpload.isPending ? 'Menyimpan...' : 'Simpan Perubahan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Hapus Materi?"
        description={`Materi "${material.title}" akan dihapus secara permanen dari ruang aktif.`}
        confirmLabel="Hapus Materi"
        destructive
        loading={deleteUpload.isPending}
        onConfirm={handleDelete}
      />
    </div>
  );
}
