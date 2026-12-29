import * as React from 'react';
import {
  BookMarked,
  ChevronDown,
  ChevronUp,
  Download,
  ExternalLink,
  FileText,
  HelpCircle,
  Link2,
  Pencil,
  Plus,
  Search,
  Trash2,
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
  getQuestionFileStreamUrl,
  useCreateQuestion,
  useDeleteQuestion,
  useLinkQuestionToTask,
  useQuestions,
  useUpdateQuestion,
  type QuestionDifficulty,
  type QuestionScope,
  type StudyQuestionDTO,
} from '@/lib/api/questions';
import type { CourseExamDTO } from '@/lib/api/courses';
import type { TaskDTO } from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';
import { cn } from '@/lib/utils';

const SCOPE_OPTIONS: { value: QuestionScope; label: string }[] = [
  { value: 'all', label: 'Semua' },
  { value: 'task_linked', label: 'Terkait Tugas' },
  { value: 'self_practice', label: 'Latihan Mandiri' },
  { value: 'uts', label: 'Paket UTS' },
  { value: 'uas', label: 'Paket UAS' },
];

const DIFFICULTY_META: Record<
  QuestionDifficulty,
  { label: string; variant: 'success' | 'gold' | 'destructive' }
> = {
  easy: { label: 'Mudah', variant: 'success' },
  medium: { label: 'Sedang', variant: 'gold' },
  hard: { label: 'Sulit', variant: 'destructive' },
};

interface QuestionBankSectionProps {
  courseId: string;
  courseTasks: TaskDTO[];
  exams: CourseExamDTO[];
}

export function QuestionBankSection({
  courseId,
  courseTasks,
  exams,
}: QuestionBankSectionProps) {
  const [scope, setScope] = React.useState<QuestionScope>('all');
  const [difficultyFilter, setDifficultyFilter] = React.useState<QuestionDifficulty | 'all'>('all');
  const [search, setSearch] = React.useState('');
  const [expandedAnswerIds, setExpandedAnswerIds] = React.useState<Record<string, boolean>>({});

  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<StudyQuestionDTO | null>(null);
  const [deleteTarget, setDeleteTarget] = React.useState<StudyQuestionDTO | null>(null);

  const [linkModalTarget, setLinkModalTarget] = React.useState<StudyQuestionDTO | null>(null);
  const [linkTaskId, setLinkTaskId] = React.useState<string>('none');

  // Form fields
  const [title, setTitle] = React.useState('');
  const [difficulty, setDifficulty] = React.useState<QuestionDifficulty>('medium');
  const [sourceRef, setSourceRef] = React.useState('');
  const [taskId, setTaskId] = React.useState<string>('none');
  const [examId, setExamId] = React.useState<string>('none');
  const [questionText, setQuestionText] = React.useState('');
  const [questionLink, setQuestionLink] = React.useState('');
  const [questionFile, setQuestionFile] = React.useState<File | null>(null);
  const [removeQuestionFile, setRemoveQuestionFile] = React.useState(false);
  const [answerText, setAnswerText] = React.useState('');
  const [answerLink, setAnswerLink] = React.useState('');
  const [answerFile, setAnswerFile] = React.useState<File | null>(null);
  const [removeAnswerFile, setRemoveAnswerFile] = React.useState(false);
  const [notes, setNotes] = React.useState('');

  // Upload modal tracker
  const [uploadState, setUploadState] = React.useState<{
    active: boolean;
    fileName: string;
    fileSize: number;
    progress: number;
  }>({ active: false, fileName: '', fileSize: 0, progress: 0 });
  const abortRef = React.useRef<AbortController | null>(null);

  const { data: result, isLoading } = useQuestions({
    course_id: courseId,
    scope,
    difficulty: difficultyFilter,
    search,
    per_page: 50,
  });
  const questions = result?.data ?? [];

  const createQuestion = useCreateQuestion();
  const updateQuestion = useUpdateQuestion();
  const linkQuestion = useLinkQuestionToTask();
  const deleteQuestion = useDeleteQuestion();

  function openCreate() {
    setEditing(null);
    setTitle('');
    setDifficulty('medium');
    setSourceRef('');
    setTaskId('none');
    setExamId('none');
    setQuestionText('');
    setQuestionLink('');
    setQuestionFile(null);
    setRemoveQuestionFile(false);
    setAnswerText('');
    setAnswerLink('');
    setAnswerFile(null);
    setRemoveAnswerFile(false);
    setNotes('');
    setFormOpen(true);
  }

  function openEdit(item: StudyQuestionDTO) {
    setEditing(item);
    setTitle(item.title);
    setDifficulty(item.difficulty);
    setSourceRef(item.source_ref ?? '');
    setTaskId(item.task_id ?? 'none');
    setExamId(item.exam_id ?? 'none');
    setQuestionText(item.question_text ?? '');
    setQuestionLink(item.question_link ?? '');
    setQuestionFile(null);
    setRemoveQuestionFile(false);
    setAnswerText(item.answer_text ?? '');
    setAnswerLink(item.answer_link ?? '');
    setAnswerFile(null);
    setRemoveAnswerFile(false);
    setNotes(item.notes ?? '');
    setFormOpen(true);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    const hasFile = Boolean(questionFile || answerFile);
    const controller = new AbortController();
    abortRef.current = controller;

    if (hasFile) {
      const combinedName = [questionFile?.name, answerFile?.name].filter(Boolean).join(' + ');
      const combinedSize = (questionFile?.size ?? 0) + (answerFile?.size ?? 0);
      setUploadState({ active: true, fileName: combinedName, fileSize: combinedSize, progress: 0 });
    }

    const payload = {
      course_id: courseId,
      task_id: taskId === 'none' ? null : taskId,
      exam_id: examId === 'none' ? null : examId,
      title: title.trim(),
      difficulty,
      source_ref: sourceRef.trim() || null,
      question_text: questionText.trim() || null,
      question_link: questionLink.trim() || null,
      answer_text: answerText.trim() || null,
      answer_link: answerLink.trim() || null,
      notes: notes.trim() || null,
      question_file: questionFile,
      answer_file: answerFile,
      remove_question_file: removeQuestionFile,
      remove_answer_file: removeAnswerFile,
    };

    try {
      if (editing) {
        await updateQuestion.mutateAsync({
          id: editing.id,
          payload,
          onProgress: (p) => setUploadState((prev) => ({ ...prev, progress: p })),
          signal: controller.signal,
        });
        toast.success('Soal berhasil diperbarui.');
      } else {
        await createQuestion.mutateAsync({
          payload,
          onProgress: (p) => setUploadState((prev) => ({ ...prev, progress: p })),
          signal: controller.signal,
        });
        toast.success('Soal ditambahkan ke bank soal.');
      }
      setFormOpen(false);
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        toast.info('Unggahan soal dibatalkan.');
      } else if (err instanceof ApiError) {
        toast.error(err.details[0]?.message ?? err.message);
      } else {
        toast.error('Gagal menyimpan soal.');
      }
    } finally {
      setUploadState({ active: false, fileName: '', fileSize: 0, progress: 0 });
      abortRef.current = null;
    }
  }

  async function handleConfirmLink() {
    if (!linkModalTarget) return;
    try {
      await linkQuestion.mutateAsync({
        id: linkModalTarget.id,
        task_id: linkTaskId === 'none' ? null : linkTaskId,
      });
      toast.success(linkTaskId === 'none' ? 'Tautan tugas dilepas.' : 'Soal ditautkan ke tugas.');
      setLinkModalTarget(null);
    } catch {
      toast.error('Gagal menautkan soal ke tugas.');
    }
  }

  async function handleConfirmDelete() {
    if (!deleteTarget) return;
    try {
      await deleteQuestion.mutateAsync(deleteTarget.id);
      toast.success('Soal dihapus.');
      setDeleteTarget(null);
    } catch {
      toast.error('Gagal menghapus soal.');
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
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

          <Button onClick={openCreate} size="sm" className="gap-1.5 self-start sm:self-auto">
            <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>Tambah Soal</span>
          </Button>
        </div>

        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-ink-secondary"
              strokeWidth={1.75}
            />
            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Cari judul soal, isi soal, atau referensi sumber..."
              className="h-9 pl-8 text-sm"
            />
          </div>
          <Select
            value={difficultyFilter}
            onValueChange={(v) => setDifficultyFilter(v as QuestionDifficulty | 'all')}
          >
            <SelectTrigger className="h-9 w-full sm:w-44">
              <SelectValue placeholder="Kesulitan" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Semua Tingkat</SelectItem>
              <SelectItem value="easy">Mudah</SelectItem>
              <SelectItem value="medium">Sedang</SelectItem>
              <SelectItem value="hard">Sulit</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {[1, 2].map((i) => (
            <Skeleton key={i} className="h-32 w-full rounded-xl" />
          ))}
        </div>
      ) : questions.length === 0 ? (
        <Card className="border-dashed">
          <CardContent className="flex flex-col items-center justify-center py-10 text-center">
            <HelpCircle className="h-8 w-8 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-3 text-sm font-medium text-ink">
              Belum ada soal pada filter ini
            </p>
            <p className="mt-1 text-xs text-ink-secondary">
              Simpan soal latihan, kuis lampau, atau bank soal ujian beserta kunci jawabannya.
            </p>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-3">
          {questions.map((q) => {
            const diff = DIFFICULTY_META[q.difficulty];
            const isAnswerOpen = Boolean(expandedAnswerIds[q.id]);
            const hasAnswer = Boolean(q.answer_text || q.has_answer_file || q.answer_link);

            return (
              <Card key={q.id}>
                <CardContent className="space-y-3 p-4">
                  <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                    <div className="space-y-1">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <Badge variant={diff.variant}>{diff.label}</Badge>
                        {q.exam_type && (
                          <Badge variant="gold" className="uppercase">
                            Paket {q.exam_type}
                          </Badge>
                        )}
                        {q.task_title ? (
                          <Badge variant="secondary" className="gap-1">
                            <Link2 className="h-3 w-3" strokeWidth={1.75} />
                            <span>{q.task_title}</span>
                          </Badge>
                        ) : (
                          <Badge variant="outline">Latihan Mandiri</Badge>
                        )}
                        {q.source_ref && (
                          <span className="font-mono text-[11px] text-ink-secondary">
                            {q.source_ref}
                          </span>
                        )}
                      </div>
                      <h3 className="font-display text-lg text-ink">{q.title}</h3>
                    </div>

                    <div className="flex shrink-0 items-center gap-1">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                          setLinkModalTarget(q);
                          setLinkTaskId(q.task_id ?? 'none');
                        }}
                        title="Tautkan ke tugas"
                      >
                        <Link2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => openEdit(q)}
                        title="Ubah soal"
                      >
                        <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setDeleteTarget(q)}
                        title="Hapus soal"
                        className="text-danger hover:text-danger"
                      >
                        <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                    </div>
                  </div>

                  {/* Sisi Soal */}
                  <div className="space-y-2 rounded-lg border border-subtle bg-elevated p-3">
                    {q.question_text && (
                      <p className="whitespace-pre-wrap text-sm leading-relaxed text-ink">
                        {q.question_text}
                      </p>
                    )}
                    <div className="flex flex-wrap items-center gap-2">
                      {q.has_question_file && (
                        <div className="inline-flex items-center gap-1.5 rounded-md border border-subtle bg-surface px-2.5 py-1 text-xs">
                          <FileText className="h-3.5 w-3.5 text-burgundy" strokeWidth={1.75} />
                          <span className="max-w-[200px] truncate">{q.question_file_name}</span>
                          <a
                            href={getQuestionFileStreamUrl(q.id, 'question', 'inline')}
                            target="_blank"
                            rel="noreferrer"
                            className="text-burgundy hover:underline"
                          >
                            Buka
                          </a>
                          <a
                            href={getQuestionFileStreamUrl(q.id, 'question', 'attachment')}
                            className="text-ink-secondary hover:text-ink"
                            title="Unduh berkas soal"
                          >
                            <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                          </a>
                        </div>
                      )}
                      {q.question_link && (
                        <a
                          href={q.question_link}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center gap-1.5 rounded-md border border-subtle bg-surface px-2.5 py-1 text-xs text-burgundy hover:underline"
                        >
                          <ExternalLink className="h-3 w-3" strokeWidth={1.75} />
                          <span>{q.question_link_label || 'Tautan Soal'}</span>
                        </a>
                      )}
                    </div>
                  </div>

                  {/* Accordion Kunci Jawaban */}
                  <div className="rounded-lg border border-subtle bg-canvas/50">
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedAnswerIds((prev) => ({ ...prev, [q.id]: !prev[q.id] }))
                      }
                      className="flex w-full items-center justify-between px-3 py-2 text-left text-xs font-medium text-ink"
                    >
                      <span className="inline-flex items-center gap-1.5">
                        <BookMarked className="h-3.5 w-3.5 text-gold" strokeWidth={1.75} />
                        <span>
                          {hasAnswer
                            ? 'Kunci Jawaban & Pembahasan'
                            : 'Belum ada kunci jawaban'}
                        </span>
                      </span>
                      {hasAnswer &&
                        (isAnswerOpen ? (
                          <ChevronUp className="h-4 w-4 text-ink-secondary" />
                        ) : (
                          <ChevronDown className="h-4 w-4 text-ink-secondary" />
                        ))}
                    </button>

                    {hasAnswer && isAnswerOpen && (
                      <div className="space-y-2 border-t border-subtle px-3 py-2.5">
                        {q.answer_text && (
                          <p className="whitespace-pre-wrap text-sm leading-relaxed text-ink">
                            {q.answer_text}
                          </p>
                        )}
                        <div className="flex flex-wrap items-center gap-2">
                          {q.has_answer_file && (
                            <div className="inline-flex items-center gap-1.5 rounded-md border border-subtle bg-surface px-2.5 py-1 text-xs">
                              <FileText className="h-3.5 w-3.5 text-success" strokeWidth={1.75} />
                              <span className="max-w-[200px] truncate">{q.answer_file_name}</span>
                              <a
                                href={getQuestionFileStreamUrl(q.id, 'answer', 'inline')}
                                target="_blank"
                                rel="noreferrer"
                                className="text-burgundy hover:underline"
                              >
                                Buka
                              </a>
                              <a
                                href={getQuestionFileStreamUrl(q.id, 'answer', 'attachment')}
                                className="text-ink-secondary hover:text-ink"
                                title="Unduh berkas jawaban"
                              >
                                <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
                              </a>
                            </div>
                          )}
                          {q.answer_link && (
                            <a
                              href={q.answer_link}
                              target="_blank"
                              rel="noreferrer"
                              className="inline-flex items-center gap-1.5 rounded-md border border-subtle bg-surface px-2.5 py-1 text-xs text-burgundy hover:underline"
                            >
                              <ExternalLink className="h-3 w-3" strokeWidth={1.75} />
                              <span>{q.answer_link_label || 'Tautan Jawaban'}</span>
                            </a>
                          )}
                        </div>
                        {q.notes && (
                          <p className="border-t border-subtle pt-2 text-xs text-ink-secondary">
                            Catatan: {q.notes}
                          </p>
                        )}
                      </div>
                    )}
                  </div>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}

      {/* Create/Edit Question Dialog */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              {editing ? 'Ubah Soal' : 'Tambah Soal Baru'}
            </DialogTitle>
            <DialogDescription>
              Lengkapi sisi soal (teks, berkas, atau tautan) serta kunci jawaban jika sudah tersedia.
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="space-y-1.5 sm:col-span-2">
                <Label htmlFor="sq-title">Judul Soal *</Label>
                <Input
                  id="sq-title"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder="Contoh: Latihan Kompleksitas Rekursif"
                  required
                />
              </div>
              <div className="space-y-1.5">
                <Label>Kesulitan</Label>
                <Select value={difficulty} onValueChange={(v) => setDifficulty(v as QuestionDifficulty)}>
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

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="space-y-1.5">
                <Label htmlFor="sq-source">Referensi Sumber</Label>
                <Input
                  id="sq-source"
                  value={sourceRef}
                  onChange={(e) => setSourceRef(e.target.value)}
                  placeholder="Contoh: UTS 2025 No. 2"
                />
              </div>
              <div className="space-y-1.5">
                <Label>Tautkan Tugas</Label>
                <Select value={taskId} onValueChange={setTaskId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Latihan Mandiri</SelectItem>
                    {courseTasks.map((t) => (
                      <SelectItem key={t.id} value={t.id}>
                        {t.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>Paket Ujian</Label>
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

            {/* Sisi Soal */}
            <div className="space-y-2 rounded-lg border border-subtle bg-elevated p-3">
              <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                Sisi Soal
              </p>
              <Textarea
                rows={3}
                value={questionText}
                onChange={(e) => setQuestionText(e.target.value)}
                placeholder="Tulis teks pertanyaan..."
              />
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <Input
                  value={questionLink}
                  onChange={(e) => setQuestionLink(e.target.value)}
                  placeholder="Atau tautan soal (https://...)"
                />
                <Input
                  type="file"
                  onChange={(e) => {
                    setQuestionFile(e.target.files?.[0] ?? null);
                    setRemoveQuestionFile(false);
                  }}
                />
              </div>
              {editing?.has_question_file && !questionFile && !removeQuestionFile && (
                <div className="flex items-center justify-between text-xs text-ink-secondary">
                  <span>Berkas saat ini: {editing.question_file_name}</span>
                  <button
                    type="button"
                    onClick={() => setRemoveQuestionFile(true)}
                    className="text-danger hover:underline"
                  >
                    Hapus berkas soal
                  </button>
                </div>
              )}
            </div>

            {/* Sisi Jawaban */}
            <div className="space-y-2 rounded-lg border border-subtle bg-elevated p-3">
              <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                Kunci Jawaban & Pembahasan (Opsional)
              </p>
              <Textarea
                rows={3}
                value={answerText}
                onChange={(e) => setAnswerText(e.target.value)}
                placeholder="Tulis langkah penyelesaian atau kunci jawaban..."
              />
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <Input
                  value={answerLink}
                  onChange={(e) => setAnswerLink(e.target.value)}
                  placeholder="Atau tautan pembahasan (https://...)"
                />
                <Input
                  type="file"
                  onChange={(e) => {
                    setAnswerFile(e.target.files?.[0] ?? null);
                    setRemoveAnswerFile(false);
                  }}
                />
              </div>
              {editing?.has_answer_file && !answerFile && !removeAnswerFile && (
                <div className="flex items-center justify-between text-xs text-ink-secondary">
                  <span>Berkas saat ini: {editing.answer_file_name}</span>
                  <button
                    type="button"
                    onClick={() => setRemoveAnswerFile(true)}
                    className="text-danger hover:underline"
                  >
                    Hapus berkas jawaban
                  </button>
                </div>
              )}
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="sq-notes">Catatan Tambahan</Label>
              <Input
                id="sq-notes"
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Rumus cepat atau hal yang sering menjebak..."
              />
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createQuestion.isPending || updateQuestion.isPending}
              >
                {createQuestion.isPending || updateQuestion.isPending
                  ? 'Menyimpan...'
                  : editing
                    ? 'Simpan Perubahan'
                    : 'Simpan Soal'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Link to Task Dialog */}
      <Dialog open={Boolean(linkModalTarget)} onOpenChange={(o) => !o && setLinkModalTarget(null)}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-xl font-normal">
              Tautkan Soal ke Tugas
            </DialogTitle>
            <DialogDescription>
              Pilih tugas pada mata kuliah ini untuk menautkan soal “{linkModalTarget?.title}”.
            </DialogDescription>
          </DialogHeader>
          <Select value={linkTaskId} onValueChange={setLinkTaskId}>
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">Lepas dari tugas (Latihan Mandiri)</SelectItem>
              {courseTasks.map((t) => (
                <SelectItem key={t.id} value={t.id}>
                  {t.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setLinkModalTarget(null)}>
              Batal
            </Button>
            <Button type="button" onClick={handleConfirmLink} disabled={linkQuestion.isPending}>
              {linkQuestion.isPending ? 'Menyimpan...' : 'Simpan Tautan'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(o) => !o && setDeleteTarget(null)}
        title="Hapus Soal?"
        description={`Soal "${deleteTarget?.title ?? ''}" akan dihapus dari bank soal Anda.`}
        confirmLabel="Hapus Soal"
        destructive
        loading={deleteQuestion.isPending}
        onConfirm={handleConfirmDelete}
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
