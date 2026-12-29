import * as React from 'react';
import { FileText, HelpCircle } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { useModifyExamLinks, type CourseExamDTO } from '@/lib/api/courses';
import { useUploads } from '@/lib/api/uploads';
import { useQuestions } from '@/lib/api/questions';
import { cn } from '@/lib/utils';

interface ExamPackageModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  courseId: string;
  exam: CourseExamDTO | null;
}

export function ExamPackageModal({
  open,
  onOpenChange,
  courseId,
  exam,
}: ExamPackageModalProps) {
  const { data: uploadsRes } = useUploads({ course_id: courseId, per_page: 100 }, open);
  const { data: questionsRes } = useQuestions({ course_id: courseId, per_page: 100 }, open);
  const modifyLinks = useModifyExamLinks();

  const uploads = React.useMemo(() => uploadsRes?.data ?? [], [uploadsRes]);
  const questions = React.useMemo(() => questionsRes?.data ?? [], [questionsRes]);

  const [selectedUploads, setSelectedUploads] = React.useState<Set<string>>(new Set());
  const [selectedQuestions, setSelectedQuestions] = React.useState<Set<string>>(new Set());
  const seededExamIdRef = React.useRef<string | null>(null);

  React.useEffect(() => {
    if (!open || !exam) {
      seededExamIdRef.current = null;
      return;
    }
    if (!uploadsRes || !questionsRes || seededExamIdRef.current === exam.id) {
      return;
    }
    setSelectedUploads(
      new Set(uploads.filter((u) => u.exam_id === exam.id).map((u) => u.id)),
    );
    setSelectedQuestions(
      new Set(questions.filter((q) => q.exam_id === exam.id).map((q) => q.id)),
    );
    seededExamIdRef.current = exam.id;
  }, [open, exam, uploadsRes, questionsRes, uploads, questions]);

  function toggleSet(setFn: React.Dispatch<React.SetStateAction<Set<string>>>, id: string) {
    setFn((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  async function handleSave() {
    if (!exam) return;

    const initialUploadIds = new Set(uploads.filter((u) => u.exam_id === exam.id).map((u) => u.id));
    const initialQuestionIds = new Set(
      questions.filter((q) => q.exam_id === exam.id).map((q) => q.id),
    );

    const toLinkUploads = Array.from(selectedUploads).filter((id) => !initialUploadIds.has(id));
    const toUnlinkUploads = Array.from(initialUploadIds).filter((id) => !selectedUploads.has(id));
    const toLinkQuestions = Array.from(selectedQuestions).filter(
      (id) => !initialQuestionIds.has(id),
    );
    const toUnlinkQuestions = Array.from(initialQuestionIds).filter(
      (id) => !selectedQuestions.has(id),
    );

    try {
      if (toLinkUploads.length > 0 || toLinkQuestions.length > 0) {
        await modifyLinks.mutateAsync({
          examId: exam.id,
          courseId,
          action: 'link',
          upload_ids: toLinkUploads,
          question_ids: toLinkQuestions,
        });
      }
      if (toUnlinkUploads.length > 0 || toUnlinkQuestions.length > 0) {
        await modifyLinks.mutateAsync({
          examId: exam.id,
          courseId,
          action: 'unlink',
          upload_ids: toUnlinkUploads,
          question_ids: toUnlinkQuestions,
        });
      }
      toast.success(`Isi paket ${exam.exam_type.toUpperCase()} diperbarui.`);
      onOpenChange(false);
    } catch {
      toast.error('Gagal memperbarui isi paket ujian.');
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[88vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="font-display text-2xl font-normal">
            Kelola Isi Paket {exam?.exam_type.toUpperCase()}
          </DialogTitle>
          <DialogDescription>
            Centang materi dan soal yang ingin dimasukkan ke paket {exam?.title ?? 'ujian ini'}.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-5 py-1">
          {/* Materi */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <h4 className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                <FileText className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Materi & Berkas ({uploads.length})</span>
              </h4>
              <span className="font-mono text-xs text-ink tabular-nums">
                {selectedUploads.size} dipilih
              </span>
            </div>

            {uploads.length === 0 ? (
              <p className="rounded-lg border border-dashed border-subtle p-3 text-xs text-ink-secondary">
                Belum ada materi di mata kuliah ini.
              </p>
            ) : (
              <div className="max-h-52 space-y-1.5 overflow-y-auto rounded-lg border border-subtle bg-elevated p-2">
                {uploads.map((u) => {
                  const checked = selectedUploads.has(u.id);
                  const otherExam = u.exam_id && exam && u.exam_id !== exam.id ? u.exam_type : null;
                  return (
                    <label
                      key={u.id}
                      className={cn(
                        'flex cursor-pointer items-center justify-between gap-3 rounded-md border px-3 py-2 text-sm transition-colors',
                        checked
                          ? 'border-burgundy/50 bg-surface'
                          : 'border-transparent hover:bg-surface/60',
                      )}
                    >
                      <span className="flex min-w-0 items-center gap-2.5">
                        <input
                          type="checkbox"
                          checked={checked}
                          onChange={() => toggleSet(setSelectedUploads, u.id)}
                          className="h-4 w-4 rounded border-subtle accent-burgundy"
                        />
                        <span className="truncate font-medium text-ink">{u.title}</span>
                      </span>
                      <span className="flex shrink-0 items-center gap-1.5">
                        {u.platform_label && (
                          <Badge variant="outline" className="text-[10px]">
                            {u.platform_label}
                          </Badge>
                        )}
                        {otherExam && (
                          <Badge variant="gold" className="text-[10px] uppercase">
                            Saat ini: {otherExam}
                          </Badge>
                        )}
                      </span>
                    </label>
                  );
                })}
              </div>
            )}
          </div>

          {/* Bank Soal */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <h4 className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                <HelpCircle className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Bank Soal ({questions.length})</span>
              </h4>
              <span className="font-mono text-xs text-ink tabular-nums">
                {selectedQuestions.size} dipilih
              </span>
            </div>

            {questions.length === 0 ? (
              <p className="rounded-lg border border-dashed border-subtle p-3 text-xs text-ink-secondary">
                Belum ada soal di mata kuliah ini.
              </p>
            ) : (
              <div className="max-h-52 space-y-1.5 overflow-y-auto rounded-lg border border-subtle bg-elevated p-2">
                {questions.map((q) => {
                  const checked = selectedQuestions.has(q.id);
                  const otherExam = q.exam_id && exam && q.exam_id !== exam.id ? q.exam_type : null;
                  return (
                    <label
                      key={q.id}
                      className={cn(
                        'flex cursor-pointer items-center justify-between gap-3 rounded-md border px-3 py-2 text-sm transition-colors',
                        checked
                          ? 'border-burgundy/50 bg-surface'
                          : 'border-transparent hover:bg-surface/60',
                      )}
                    >
                      <span className="flex min-w-0 items-center gap-2.5">
                        <input
                          type="checkbox"
                          checked={checked}
                          onChange={() => toggleSet(setSelectedQuestions, q.id)}
                          className="h-4 w-4 rounded border-subtle accent-burgundy"
                        />
                        <span className="truncate font-medium text-ink">{q.title}</span>
                      </span>
                      <span className="flex shrink-0 items-center gap-1.5">
                        <Badge variant="outline" className="text-[10px]">
                          {q.difficulty}
                        </Badge>
                        {otherExam && (
                          <Badge variant="gold" className="text-[10px] uppercase">
                            Saat ini: {otherExam}
                          </Badge>
                        )}
                      </span>
                    </label>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Batal
          </Button>
          <Button type="button" onClick={handleSave} disabled={modifyLinks.isPending}>
            {modifyLinks.isPending ? 'Menyimpan...' : 'Simpan Isi Paket'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
