import * as React from 'react';
import { Link } from 'react-router-dom';
import {
  ChevronDown,
  ChevronUp,
  Download,
  ExternalLink,
  FileText,
  HelpCircle,
  Link2,
  Plus,
  Unlink,
  UploadCloud,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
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
import { UploadProgressModal } from '@/components/common/UploadProgressModal';
import {
  formatBytes,
  getUploadStreamUrl,
  useCreateUpload,
  useLinkUploadToTask,
  useUploads,
} from '@/lib/api/uploads';
import {
  getQuestionFileStreamUrl,
  useCreateQuestion,
  useLinkQuestionToTask,
  useQuestions,
  type QuestionDifficulty,
} from '@/lib/api/questions';
import type { TaskDetailDTO } from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';

interface TaskAttachmentsPanelProps {
  task: TaskDetailDTO;
}

export function TaskAttachmentsPanel({ task }: TaskAttachmentsPanelProps) {
  const { data: taskUploadsRes } = useUploads({ task_id: task.id, per_page: 50 });
  const { data: taskQuestionsRes } = useQuestions({ task_id: task.id, per_page: 50 });

  // General course materials / self-practice questions available to attach to this task
  const { data: generalCourseUploadsRes } = useUploads(
    { course_id: task.course_id ?? undefined, scope: 'general', per_page: 50 },
    Boolean(task.course_id),
  );
  const { data: selfQuestionsRes } = useQuestions(
    { course_id: task.course_id ?? undefined, scope: 'self_practice', per_page: 50 },
    Boolean(task.course_id),
  );

  const attachedUploads = taskUploadsRes?.data ?? [];
  const attachedQuestions = taskQuestionsRes?.data ?? [];
  const availableGeneralUploads = generalCourseUploadsRes?.data ?? [];
  const availableSelfQuestions = selfQuestionsRes?.data ?? [];

  const createUpload = useCreateUpload();
  const linkUpload = useLinkUploadToTask();
  const createQuestion = useCreateQuestion();
  const linkQuestion = useLinkQuestionToTask();

  const [expandedAnswerIds, setExpandedAnswerIds] = React.useState<Record<string, boolean>>({});
  const [uploadDialogOpen, setUploadDialogOpen] = React.useState(false);
  const [linkGeneralOpen, setLinkGeneralOpen] = React.useState(false);
  const [selectedGeneralUploadId, setSelectedGeneralUploadId] = React.useState('');

  const [questionDialogOpen, setQuestionDialogOpen] = React.useState(false);
  const [linkQuestionOpen, setLinkQuestionOpen] = React.useState(false);
  const [selectedSelfQuestionId, setSelectedSelfQuestionId] = React.useState('');

  // Upload form
  const [upTitle, setUpTitle] = React.useState('');
  const [upLink, setUpLink] = React.useState('');
  const [upFile, setUpFile] = React.useState<File | null>(null);
  const [uploadState, setUploadState] = React.useState({
    active: false,
    fileName: '',
    fileSize: 0,
    progress: 0,
  });
  const abortRef = React.useRef<AbortController | null>(null);

  // Quick Question form
  const [sqTitle, setSqTitle] = React.useState('');
  const [sqDifficulty, setSqDifficulty] = React.useState<QuestionDifficulty>('medium');
  const [sqQuestionText, setSqQuestionText] = React.useState('');
  const [sqAnswerText, setSqAnswerText] = React.useState('');

  async function handleUploadToTask(e: React.FormEvent) {
    e.preventDefault();
    if (!upFile && !upLink.trim()) {
      toast.error('Pilih berkas atau masukkan tautan URL.');
      return;
    }
    if (upFile && upFile.size > 25 * 1024 * 1024) {
      toast.error('Ukuran berkas melebihi batas maksimal 25 MB.');
      return;
    }
    const controller = new AbortController();
    abortRef.current = controller;
    if (upFile) {
      setUploadState({
        active: true,
        fileName: upFile.name,
        fileSize: upFile.size,
        progress: 0,
      });
    }

    try {
      await createUpload.mutateAsync({
        payload: {
          course_id: task.course_id,
          org_id: task.org_id,
          task_id: task.id,
          upload_type: 'submission',
          title: upTitle.trim() || upFile?.name || 'Lampiran Tugas',
          link_url: upLink.trim() || null,
          file: upFile,
        },
        onProgress: (p) => setUploadState((prev) => ({ ...prev, progress: p })),
        signal: controller.signal,
      });
      toast.success('Berkas ditautkan ke tugas.');
      setUploadDialogOpen(false);
      setUpTitle('');
      setUpLink('');
      setUpFile(null);
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        toast.info('Unggahan dibatalkan.');
      } else if (err instanceof ApiError) {
        toast.error(err.details[0]?.message ?? err.message);
      } else {
        toast.error('Gagal mengunggah berkas.');
      }
    } finally {
      setUploadState({ active: false, fileName: '', fileSize: 0, progress: 0 });
      abortRef.current = null;
    }
  }

  async function handleAddQuestionToTask(e: React.FormEvent) {
    e.preventDefault();
    if (!sqTitle.trim() || !sqQuestionText.trim()) {
      toast.error('Judul dan teks soal wajib diisi.');
      return;
    }
    try {
      await createQuestion.mutateAsync({
        payload: {
          course_id: task.course_id,
          org_id: task.org_id,
          task_id: task.id,
          title: sqTitle.trim(),
          difficulty: sqDifficulty,
          question_text: sqQuestionText.trim(),
          answer_text: sqAnswerText.trim() || null,
        },
      });
      toast.success('Soal ditambahkan ke tugas.');
      setQuestionDialogOpen(false);
      setSqTitle('');
      setSqQuestionText('');
      setSqAnswerText('');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal menambahkan soal.');
    }
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle className="flex items-center gap-2 text-base">
              <FileText className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
              <span>Bank Soal & Berkas Tertaut</span>
            </CardTitle>
            <CardDescription>
              Lampiran tugas (maks 25 MB), tautan materi umum MK, dan soal latihan terkait tugas ini.
            </CardDescription>
          </div>
        </div>
      </CardHeader>

      <CardContent className="space-y-6">
        {/* Berkas & Materi Tertaut */}
        <div className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
              Berkas & Tautan ({attachedUploads.length})
            </h3>
            <div className="flex flex-wrap gap-1.5">
              {task.course_id && availableGeneralUploads.length > 0 && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setSelectedGeneralUploadId(availableGeneralUploads[0]?.id ?? '');
                    setLinkGeneralOpen(true);
                  }}
                  className="h-8 gap-1 px-2.5 text-xs"
                >
                  <Link2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Tautkan Materi MK</span>
                </Button>
              )}
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => setUploadDialogOpen(true)}
                className="h-8 gap-1 px-2.5 text-xs"
              >
                <UploadCloud className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Unggah / Tautan Baru</span>
              </Button>
            </div>
          </div>

          {attachedUploads.length === 0 ? (
            <p className="rounded-lg border border-dashed border-subtle p-4 text-xs text-ink-secondary">
              Belum ada berkas atau tautan materi yang tertaut pada tugas ini.
            </p>
          ) : (
            <div className="space-y-2">
              {attachedUploads.map((u) => (
                <div
                  key={u.id}
                  className="flex flex-col justify-between gap-2 rounded-lg border border-subtle bg-canvas px-3.5 py-2.5 sm:flex-row sm:items-center"
                >
                  <div className="min-w-0 space-y-0.5">
                    <Link
                      to={`/materials/${u.id}`}
                      className="block truncate text-sm font-medium text-ink hover:text-burgundy hover:underline"
                    >
                      {u.title}
                    </Link>
                    <div className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                      {u.platform_label && (
                        <Badge variant="outline" className="text-[10px]">
                          {u.platform_label}
                        </Badge>
                      )}
                      {u.original_filename && (
                        <span className="max-w-[200px] truncate">{u.original_filename}</span>
                      )}
                      {u.file_size > 0 && (
                        <span className="font-mono tabular-nums">{formatBytes(u.file_size)}</span>
                      )}
                    </div>
                  </div>
                  <div className="flex shrink-0 items-center gap-1">
                    {u.has_file && (
                      <Button asChild variant="ghost" size="sm" title="Unduh">
                        <a href={getUploadStreamUrl(u.id, 'attachment')}>
                          <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </a>
                      </Button>
                    )}
                    {u.link_url && (
                      <Button asChild variant="ghost" size="sm" title="Buka tautan">
                        <a href={u.link_url} target="_blank" rel="noreferrer">
                          <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </a>
                      </Button>
                    )}
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      title="Lepas tautan dari tugas"
                      onClick={() =>
                        void linkUpload.mutateAsync({ id: u.id, task_id: null }).then(() => {
                          toast.success('Berkas dilepas dari tugas.');
                        })
                      }
                    >
                      <Unlink className="h-3.5 w-3.5 text-ink-secondary" strokeWidth={1.75} />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Bank Soal Tertaut */}
        <div className="space-y-3 border-t border-subtle pt-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
              Bank Soal Tertaut ({attachedQuestions.length})
            </h3>
            <div className="flex flex-wrap gap-1.5">
              {task.course_id && availableSelfQuestions.length > 0 && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setSelectedSelfQuestionId(availableSelfQuestions[0]?.id ?? '');
                    setLinkQuestionOpen(true);
                  }}
                  className="h-8 gap-1 px-2.5 text-xs"
                >
                  <Link2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Tautkan Soal MK</span>
                </Button>
              )}
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => setQuestionDialogOpen(true)}
                className="h-8 gap-1 px-2.5 text-xs"
              >
                <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Tambah Soal</span>
              </Button>
            </div>
          </div>

          {attachedQuestions.length === 0 ? (
            <p className="rounded-lg border border-dashed border-subtle p-4 text-xs text-ink-secondary">
              Belum ada soal yang ditautkan ke tugas ini.
            </p>
          ) : (
            <div className="space-y-2">
              {attachedQuestions.map((q) => {
                const isOpen = Boolean(expandedAnswerIds[q.id]);
                const hasAnswer = Boolean(q.answer_text || q.has_answer_file || q.answer_link);
                return (
                  <div key={q.id} className="rounded-lg border border-subtle bg-canvas p-3 space-y-2">
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <div className="flex items-center gap-1.5">
                          <Badge variant="outline" className="text-[10px]">
                            {q.difficulty}
                          </Badge>
                          <span className="text-sm font-medium text-ink">{q.title}</span>
                        </div>
                        {q.question_text && (
                          <p className="mt-1 whitespace-pre-wrap text-xs text-ink-secondary">
                            {q.question_text}
                          </p>
                        )}
                      </div>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        title="Lepas soal dari tugas"
                        onClick={() =>
                          void linkQuestion.mutateAsync({ id: q.id, task_id: null }).then(() => {
                            toast.success('Soal dilepas dari tugas.');
                          })
                        }
                      >
                        <Unlink className="h-3.5 w-3.5 text-ink-secondary" strokeWidth={1.75} />
                      </Button>
                    </div>

                    {hasAnswer && (
                      <div className="border-t border-subtle pt-2">
                        <button
                          type="button"
                          onClick={() =>
                            setExpandedAnswerIds((prev) => ({ ...prev, [q.id]: !prev[q.id] }))
                          }
                          className="inline-flex items-center gap-1 text-xs font-medium text-burgundy"
                        >
                          <HelpCircle className="h-3.5 w-3.5" strokeWidth={1.75} />
                          <span>{isOpen ? 'Sembunyikan Kunci Jawaban' : 'Lihat Kunci Jawaban'}</span>
                          {isOpen ? (
                            <ChevronUp className="h-3.5 w-3.5" />
                          ) : (
                            <ChevronDown className="h-3.5 w-3.5" />
                          )}
                        </button>
                        {isOpen && (
                          <div className="mt-2 space-y-1.5 rounded-md border border-subtle bg-elevated p-2.5 text-xs">
                            {q.answer_text && <p className="whitespace-pre-wrap text-ink">{q.answer_text}</p>}
                            {q.has_answer_file && (
                              <a
                                href={getQuestionFileStreamUrl(q.id, 'answer', 'inline')}
                                target="_blank"
                                rel="noreferrer"
                                className="inline-flex items-center gap-1 text-burgundy hover:underline"
                              >
                                <Download className="h-3 w-3" />
                                <span>{q.answer_file_name}</span>
                              </a>
                            )}
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </CardContent>

      {/* Dialog Unggah Lampiran Baru */}
      <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Unggah Berkas / Tautan ke Tugas
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleUploadToTask} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="tu-title">Judul Berkas / Tautan</Label>
              <Input
                id="tu-title"
                value={upTitle}
                onChange={(e) => setUpTitle(e.target.value)}
                placeholder="Otomatis dari nama berkas jika kosong"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="tu-file">Pilih Berkas (Maks 25 MB)</Label>
              <Input
                id="tu-file"
                type="file"
                onChange={(e) => setUpFile(e.target.files?.[0] ?? null)}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="tu-link">Atau Tautan URL</Label>
              <Input
                id="tu-link"
                type="url"
                value={upLink}
                onChange={(e) => setUpLink(e.target.value)}
                placeholder="https://..."
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setUploadDialogOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createUpload.isPending}>
                Simpan Lampiran
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Dialog Tautkan Materi Umum MK */}
      <Dialog open={linkGeneralOpen} onOpenChange={setLinkGeneralOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-xl font-normal">
              Tautkan Materi Umum Mata Kuliah
            </DialogTitle>
            <DialogDescription>
              Pilih materi umum dari {task.course_title} untuk dihubungkan ke tugas ini.
            </DialogDescription>
          </DialogHeader>
          <Select value={selectedGeneralUploadId} onValueChange={setSelectedGeneralUploadId}>
            <SelectTrigger>
              <SelectValue placeholder="Pilih materi..." />
            </SelectTrigger>
            <SelectContent>
              {availableGeneralUploads.map((u) => (
                <SelectItem key={u.id} value={u.id}>
                  {u.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setLinkGeneralOpen(false)}>
              Batal
            </Button>
            <Button
              type="button"
              disabled={!selectedGeneralUploadId || linkUpload.isPending}
              onClick={async () => {
                await linkUpload.mutateAsync({ id: selectedGeneralUploadId, task_id: task.id });
                toast.success('Materi ditautkan ke tugas.');
                setLinkGeneralOpen(false);
              }}
            >
              Tautkan
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Dialog Tambah Soal Cepat */}
      <Dialog open={questionDialogOpen} onOpenChange={setQuestionDialogOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Tambah Soal untuk Tugas Ini
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleAddQuestionToTask} className="space-y-4">
            <div className="grid grid-cols-3 gap-3">
              <div className="col-span-2 space-y-1.5">
                <Label htmlFor="tsq-title">Judul Soal *</Label>
                <Input
                  id="tsq-title"
                  value={sqTitle}
                  onChange={(e) => setSqTitle(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-1.5">
                <Label>Kesulitan</Label>
                <Select
                  value={sqDifficulty}
                  onValueChange={(v) => setSqDifficulty(v as QuestionDifficulty)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="easy">Mudah</SelectItem>
                    <SelectItem value="medium">Sedang</SelectItem>
                    <SelectItem value="hard">Sulit</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="tsq-q">Pertanyaan *</Label>
              <Textarea
                id="tsq-q"
                rows={3}
                value={sqQuestionText}
                onChange={(e) => setSqQuestionText(e.target.value)}
                required
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="tsq-a">Kunci Jawaban (Opsional)</Label>
              <Textarea
                id="tsq-a"
                rows={2}
                value={sqAnswerText}
                onChange={(e) => setSqAnswerText(e.target.value)}
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setQuestionDialogOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createQuestion.isPending}>
                Simpan Soal
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Dialog Tautkan Soal Latihan Mandiri */}
      <Dialog open={linkQuestionOpen} onOpenChange={setLinkQuestionOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-xl font-normal">
              Tautkan Soal Latihan Mandiri
            </DialogTitle>
            <DialogDescription>
              Pilih soal latihan mandiri dari {task.course_title} untuk tugas ini.
            </DialogDescription>
          </DialogHeader>
          <Select value={selectedSelfQuestionId} onValueChange={setSelectedSelfQuestionId}>
            <SelectTrigger>
              <SelectValue placeholder="Pilih soal..." />
            </SelectTrigger>
            <SelectContent>
              {availableSelfQuestions.map((q) => (
                <SelectItem key={q.id} value={q.id}>
                  {q.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setLinkQuestionOpen(false)}>
              Batal
            </Button>
            <Button
              type="button"
              disabled={!selectedSelfQuestionId || linkQuestion.isPending}
              onClick={async () => {
                await linkQuestion.mutateAsync({ id: selectedSelfQuestionId, task_id: task.id });
                toast.success('Soal ditautkan ke tugas.');
                setLinkQuestionOpen(false);
              }}
            >
              Tautkan
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <UploadProgressModal
        open={uploadState.active}
        fileName={uploadState.fileName}
        fileSize={uploadState.fileSize}
        progress={uploadState.progress}
        onCancel={() => abortRef.current?.abort()}
      />
    </Card>
  );
}
