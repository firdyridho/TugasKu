import * as React from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CalendarClock,
  CheckCircle2,
  Circle,
  Clock,
  FileText,
  FolderOpen,
  HelpCircle,
  History,
  Layers,
  MapPin,
  Pencil,
  Plus,
  Search,
  Trash2,
  User,
} from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { EntityReminderCard } from '@/components/common/EntityReminderCard';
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
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { CourseFormDialog } from '@/features/courses/CourseFormDialog';
import { CourseMaterialsSection } from '@/features/courses/CourseMaterialsSection';
import { QuestionBankSection } from '@/features/courses/QuestionBankSection';
import { ExamPackageModal } from '@/features/courses/ExamPackageModal';
import {
  getDeadlineUrgency,
  getNextQuickCycleStatus,
  getStatusLabel,
  toDatetimeLocalValue,
} from '@/features/tasks/taskUtils';
import {
  getDayOfWeekLabel,
  useArchiveCourse,
  useCourseDetail,
  useDeleteCourse,
  useUpsertCourseExam,
  type CourseExamDTO,
} from '@/lib/api/courses';
import {
  useCompleteTask,
  useCreateTask,
  useReopenTask,
  useTasks,
  useUpdateTask,
  type TaskPriority,
  type TaskStatus,
} from '@/lib/api/tasks';
import { formatBytes, useUploads } from '@/lib/api/uploads';
import { useQuestions } from '@/lib/api/questions';
import { ApiError } from '@/lib/api/client';

function formatCountdown(examAt: string | null): { label: string; sub: string } {
  if (!examAt) return { label: 'Jadwal belum diatur', sub: 'Atur tanggal ujian untuk memulai hitung mundur' };
  const target = new Date(examAt);
  const diffMs = target.getTime() - Date.now();
  const formattedDate = new Intl.DateTimeFormat('id-ID', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(target);

  if (diffMs < -3_600_000) {
    return { label: 'Sudah lewat', sub: formattedDate };
  }
  if (diffMs <= 0) {
    return { label: 'Berlangsung sekarang', sub: formattedDate };
  }
  const totalHours = Math.floor(diffMs / 3_600_000);
  const days = Math.floor(totalHours / 24);
  const hours = totalHours % 24;
  if (days === 0) {
    return { label: `${hours} jam lagi`, sub: formattedDate };
  }
  return { label: `${days} hari ${hours} jam lagi`, sub: formattedDate };
}

export function CourseDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: course, isLoading, isError } = useCourseDetail(id);
  const archiveCourse = useArchiveCourse();
  const deleteCourse = useDeleteCourse();
  const upsertExam = useUpsertCourseExam();

  // Course header actions
  const [editCourseOpen, setEditCourseOpen] = React.useState(false);
  const [deleteCourseOpen, setDeleteCourseOpen] = React.useState(false);

  // Tab 1: Tasks
  const [taskStatusFilter, setTaskStatusFilter] = React.useState<TaskStatus | 'all'>('all');
  const [taskSearch, setTaskSearch] = React.useState('');
  const [createTaskOpen, setCreateTaskOpen] = React.useState(false);
  const [newTaskTitle, setNewTaskTitle] = React.useState('');
  const [newTaskDueDate, setNewTaskDueDate] = React.useState('');
  const [newTaskPriority, setNewTaskPriority] = React.useState<TaskPriority>('medium');
  const [newTaskPortal, setNewTaskPortal] = React.useState('');

  const { data: tasksRes, isLoading: tasksLoading } = useTasks(
    {
      course_id: id,
      status: taskStatusFilter === 'all' ? '' : taskStatusFilter,
      search: taskSearch,
      per_page: 50,
    },
  );
  const tasks = tasksRes?.data ?? [];

  const createTask = useCreateTask();
  const updateTask = useUpdateTask();
  const completeTask = useCompleteTask();
  const reopenTask = useReopenTask();

  // Tab 3 & 5 supporting queries
  const { data: allUploadsRes } = useUploads({ course_id: id, per_page: 100 }, Boolean(id));
  const allUploads = allUploadsRes?.data ?? [];
  const { data: allQuestionsRes } = useQuestions({ course_id: id, per_page: 100 }, Boolean(id));
  const allQuestions = allQuestionsRes?.data ?? [];

  // Exam editor modal state
  const [examModalType, setExamModalType] = React.useState<'uts' | 'uas' | null>(null);
  const [examTitle, setExamTitle] = React.useState('');
  const [examAtLocal, setExamAtLocal] = React.useState('');
  const [examDescription, setExamDescription] = React.useState('');

  // Bulk exam package modal
  const [packageExam, setPackageExam] = React.useState<CourseExamDTO | null>(null);

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-32 w-full rounded-xl" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </div>
    );
  }

  if (isError || !course) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center py-12 text-center">
          <p className="font-display text-xl text-ink">Mata kuliah tidak ditemukan</p>
          <Button asChild variant="outline" className="mt-4">
            <Link to="/courses">Kembali ke Mata Kuliah</Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  const utsExam = course.exams.find((e) => e.exam_type === 'uts') ?? null;
  const uasExam = course.exams.find((e) => e.exam_type === 'uas') ?? null;
  const isIncomplete = !course.lecturer?.trim() || !course.room?.trim();

  async function handleToggleArchive() {
    if (!course) return;
    try {
      await archiveCourse.mutateAsync({
        id: course.id,
        archived: !course.archived_at,
      });
      toast.success(course.archived_at ? 'Mata kuliah dipulihkan.' : 'Mata kuliah diarsipkan.');
    } catch {
      toast.error('Gagal mengubah status arsip.');
    }
  }

  async function handleConfirmDeleteCourse() {
    if (!course) return;
    try {
      await deleteCourse.mutateAsync(course.id);
      toast.success('Mata kuliah dihapus.');
      navigate('/courses', { replace: true });
    } catch {
      toast.error('Gagal menghapus mata kuliah.');
    }
  }

  async function handleCreateCourseTask(e: React.FormEvent) {
    e.preventDefault();
    if (!course || !newTaskTitle.trim()) return;
    try {
      await createTask.mutateAsync({
        title: newTaskTitle.trim(),
        course_id: course.id,
        priority: newTaskPriority,
        status: 'todo',
        due_date: newTaskDueDate || null,
        submission_location: newTaskPortal.trim() || null,
      });
      toast.success('Tugas kuliah ditambahkan (otomatis masuk kategori Kuliah).');
      setCreateTaskOpen(false);
      setNewTaskTitle('');
      setNewTaskDueDate('');
      setNewTaskPriority('medium');
      setNewTaskPortal('');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal menambahkan tugas.');
    }
  }

  async function handleCycleTask(taskId: string, current: TaskStatus) {
    const next = getNextQuickCycleStatus(current);
    try {
      if (next === 'completed') {
        await completeTask.mutateAsync(taskId);
      } else if (current === 'completed') {
        await reopenTask.mutateAsync({ id: taskId, status: next });
      } else {
        await updateTask.mutateAsync({ id: taskId, data: { status: next } });
      }
    } catch {
      toast.error('Gagal memperbarui status tugas.');
    }
  }

  function openExamEditor(examType: 'uts' | 'uas', existing: CourseExamDTO | null) {
    setExamModalType(examType);
    setExamTitle(existing?.title ?? `${examType.toUpperCase()} ${course?.title ?? ''}`);
    setExamAtLocal(existing?.exam_at ? toDatetimeLocalValue(existing.exam_at) : '');
    setExamDescription(existing?.description ?? '');
  }

  async function handleSaveExam(e: React.FormEvent) {
    e.preventDefault();
    if (!course || !examModalType) return;
    try {
      await upsertExam.mutateAsync({
        courseId: course.id,
        examType: examModalType,
        data: {
          title: examTitle.trim(),
          exam_at: examAtLocal ? new Date(examAtLocal).toISOString() : null,
          description: examDescription.trim() || null,
        },
      });
      toast.success(`Data ${examModalType.toUpperCase()} berhasil disimpan.`);
      setExamModalType(null);
    } catch {
      toast.error('Gagal menyimpan data ujian.');
    }
  }

  return (
    <div className="space-y-6">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2 text-xs text-ink-secondary">
        <Link to="/courses" className="inline-flex items-center gap-1 hover:text-ink">
          <ArrowLeft className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>Mata Kuliah</span>
        </Link>
        <span>/</span>
        <span className="truncate font-medium text-ink">{course.title}</span>
      </div>

      {/* Course Header */}
      <Card
        className="overflow-hidden"
        style={{
          borderTopWidth: '3px',
          borderTopColor: course.color_hex || '#7773A3',
        }}
      >
        <CardContent className="flex flex-col gap-4 p-5 sm:flex-row sm:items-start sm:justify-between">
          <div className="space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              {course.class_code && (
                <Badge variant="outline" className="font-mono text-xs">
                  {course.class_code}
                </Badge>
              )}
              {course.archived_at && <Badge variant="secondary">Diarsipkan</Badge>}
              <SoftIncompleteBadge show={isIncomplete} label="Dosen/Ruang belum diisi" />
            </div>

            <h1 className="font-display text-3xl tracking-tight text-ink">{course.title}</h1>

            <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-sm text-ink-secondary">
              <span className="inline-flex items-center gap-1.5 font-medium text-ink">
                <Clock className="h-4 w-4 text-gold" strokeWidth={1.75} />
                <span>{getDayOfWeekLabel(course.day_of_week)}</span>
                <span className="font-mono tabular-nums">
                  {course.start_time}–{course.end_time}
                </span>
              </span>
              {course.room && (
                <span className="inline-flex items-center gap-1.5">
                  <MapPin className="h-4 w-4" strokeWidth={1.75} />
                  <span>{course.room}</span>
                </span>
              )}
              {course.lecturer && (
                <span className="inline-flex items-center gap-1.5">
                  <User className="h-4 w-4" strokeWidth={1.75} />
                  <span>{course.lecturer}</span>
                </span>
              )}
            </div>

            {course.notes && (
              <p className="max-w-2xl pt-1 text-sm text-ink-secondary">{course.notes}</p>
            )}
          </div>

          <div className="flex shrink-0 flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setEditCourseOpen(true)}
              className="gap-1.5"
            >
              <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Ubah</span>
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleToggleArchive}
              className="gap-1.5"
            >
              {course.archived_at ? (
                <>
                  <ArchiveRestore className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Pulihkan</span>
                </>
              ) : (
                <>
                  <Archive className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Arsipkan</span>
                </>
              )}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => setDeleteCourseOpen(true)}
              className="text-danger hover:text-danger"
            >
              <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 5 Tabs */}
      <Tabs defaultValue="tasks" className="space-y-4">
        <TabsList className="flex h-auto w-full flex-wrap justify-start gap-1 bg-surface p-1.5 border border-subtle">
          <TabsTrigger value="tasks" className="gap-1.5">
            <span>Tugas</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({course.active_tasks_count})
            </span>
          </TabsTrigger>
          <TabsTrigger value="materials" className="gap-1.5">
            <span>Materi</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({allUploads.length})
            </span>
          </TabsTrigger>
          <TabsTrigger value="exams" className="gap-1.5">
            <span>UTS & UAS</span>
          </TabsTrigger>
          <TabsTrigger value="questions" className="gap-1.5">
            <span>Bank Soal</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({allQuestions.length})
            </span>
          </TabsTrigger>
          <TabsTrigger value="history" className="gap-1.5">
            <span>Riwayat</span>
          </TabsTrigger>
        </TabsList>

        {/* Tab 1: Tugas */}
        <TabsContent value="tasks" className="space-y-4">
          <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex flex-1 flex-col gap-2 sm:flex-row sm:items-center">
              <div className="relative flex-1 sm:max-w-xs">
                <Search
                  className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-ink-secondary"
                  strokeWidth={1.75}
                />
                <Input
                  value={taskSearch}
                  onChange={(e) => setTaskSearch(e.target.value)}
                  placeholder="Cari tugas mata kuliah..."
                  className="h-9 pl-8 text-sm"
                />
              </div>
              <Select
                value={taskStatusFilter}
                onValueChange={(v) => setTaskStatusFilter(v as TaskStatus | 'all')}
              >
                <SelectTrigger className="h-9 w-full sm:w-44">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Semua Status</SelectItem>
                  <SelectItem value="todo">To Do</SelectItem>
                  <SelectItem value="in_progress">Sedang Dikerjakan</SelectItem>
                  <SelectItem value="completed">Selesai</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <Button size="sm" onClick={() => setCreateTaskOpen(true)} className="gap-1.5">
              <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Tambah Tugas Kuliah</span>
            </Button>
          </div>

          {tasksLoading ? (
            <Skeleton className="h-40 w-full rounded-xl" />
          ) : tasks.length === 0 ? (
            <Card className="border-dashed">
              <CardContent className="py-10 text-center text-sm text-ink-secondary">
                Belum ada tugas pada mata kuliah ini. Tugas baru otomatis masuk kategori Kuliah.
              </CardContent>
            </Card>
          ) : (
            <div className="divide-y divide-subtle overflow-hidden rounded-xl border border-subtle bg-surface">
              {tasks.map((task) => {
                const urgency = getDeadlineUrgency(task.due_date, task.due_at, task.status);
                const isDone = task.status === 'completed';

                return (
                  <div
                    key={task.id}
                    className="flex flex-col gap-3 px-4 py-3 transition-colors hover:bg-elevated/60 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div className="flex min-w-0 items-start gap-3">
                      <button
                        type="button"
                        onClick={() => handleCycleTask(task.id, task.status)}
                        aria-label={`Ubah status ${task.title}`}
                        className="mt-0.5 shrink-0 text-ink-secondary hover:text-burgundy"
                      >
                        {isDone ? (
                          <CheckCircle2 className="h-5 w-5 text-success" strokeWidth={1.75} />
                        ) : (
                          <Circle className="h-5 w-5" strokeWidth={1.75} />
                        )}
                      </button>

                      <div className="min-w-0 space-y-1">
                        <Link
                          to={`/tasks/${task.id}`}
                          className={`block truncate text-sm font-medium hover:text-burgundy hover:underline ${
                            isDone ? 'text-ink-secondary line-through' : 'text-ink'
                          }`}
                        >
                          {task.title}
                        </Link>
                        <div className="flex flex-wrap items-center gap-1.5 text-xs">
                          <Badge variant="outline" className="text-[11px]">
                            {getStatusLabel(task.status)}
                          </Badge>
                          {urgency && (
                            <Badge variant={urgency.tone} className="font-mono text-[11px] tabular-nums">
                              {urgency.label}
                            </Badge>
                          )}
                          <Badge variant="secondary" className="gap-1 font-mono text-[11px] tabular-nums">
                            <FileText className="h-3 w-3" strokeWidth={1.75} />
                            <span>{task.upload_count} berkas</span>
                          </Badge>
                          <Badge variant="secondary" className="gap-1 font-mono text-[11px] tabular-nums">
                            <HelpCircle className="h-3 w-3" strokeWidth={1.75} />
                            <span>{task.question_count} soal</span>
                          </Badge>
                        </div>
                      </div>
                    </div>

                    <Button asChild variant="ghost" size="sm" className="self-end sm:self-auto">
                      <Link to={`/tasks/${task.id}`}>Buka Detail</Link>
                    </Button>
                  </div>
                );
              })}
            </div>
          )}
        </TabsContent>

        {/* Tab 2: Materi */}
        <TabsContent value="materials">
          <CourseMaterialsSection courseId={course.id} courseTasks={tasks} exams={course.exams} />
        </TabsContent>

        {/* Tab 3: UTS & UAS */}
        <TabsContent value="exams">
          <div className="grid gap-4 md:grid-cols-2">
            {(['uts', 'uas'] as const).map((examType) => {
              const exam = examType === 'uts' ? utsExam : uasExam;
              const linkedUploads = exam
                ? allUploads.filter((u) => u.exam_id === exam.id)
                : [];
              const linkedQuestions = exam
                ? allQuestions.filter((q) => q.exam_id === exam.id)
                : [];
              const countdown = formatCountdown(exam?.exam_at ?? null);

              return (
                <Card key={examType} className="flex flex-col">
                  <CardHeader>
                    <div className="flex items-start justify-between gap-3">
                      <div>
                        <Badge variant="gold" className="uppercase">
                          {examType}
                        </Badge>
                        <CardTitle className="mt-2 font-display text-2xl font-normal">
                          {exam?.title ?? `Paket ${examType.toUpperCase()} ${course.title}`}
                        </CardTitle>
                        <CardDescription className="mt-1">
                          {exam?.description || 'Atur jadwal, cakupan materi, dan isi paket belajar ujian.'}
                        </CardDescription>
                      </div>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => openExamEditor(examType, exam)}
                        className="gap-1.5"
                      >
                        <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                        <span>{exam ? 'Atur Ujian' : 'Buat Paket'}</span>
                      </Button>
                    </div>
                  </CardHeader>

                  <CardContent className="flex flex-1 flex-col justify-between space-y-4">
                    <div className="space-y-3">
                      <div className="rounded-lg border border-subtle bg-elevated p-3">
                        <div className="flex items-center gap-2 text-xs text-ink-secondary">
                          <CalendarClock className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                          <span>Hitung Mundur</span>
                        </div>
                        <p className="mt-1 font-mono text-lg font-semibold text-ink tabular-nums">
                          {countdown.label}
                        </p>
                        <p className="font-mono text-xs text-ink-secondary tabular-nums">
                          {countdown.sub}
                        </p>
                      </div>

                      <div className="flex items-center gap-2">
                        <Badge variant="secondary" className="gap-1 font-mono tabular-nums">
                          <FolderOpen className="h-3 w-3" strokeWidth={1.75} />
                          <span>{linkedUploads.length} materi</span>
                        </Badge>
                        <Badge variant="secondary" className="gap-1 font-mono tabular-nums">
                          <HelpCircle className="h-3 w-3" strokeWidth={1.75} />
                          <span>{linkedQuestions.length} soal</span>
                        </Badge>
                      </div>

                      {(linkedUploads.length > 0 || linkedQuestions.length > 0) && (
                        <div className="space-y-1.5 rounded-lg border border-subtle bg-canvas/50 p-3 text-xs">
                          {linkedUploads.slice(0, 4).map((u) => (
                            <Link
                              key={u.id}
                              to={`/materials/${u.id}`}
                              className="flex items-center gap-1.5 truncate text-ink hover:text-burgundy hover:underline"
                            >
                              <FileText className="h-3.5 w-3.5 shrink-0 text-ink-secondary" />
                              <span className="truncate">{u.title}</span>
                            </Link>
                          ))}
                          {linkedQuestions.slice(0, 4).map((q) => (
                            <div
                              key={q.id}
                              className="flex items-center gap-1.5 truncate text-ink-secondary"
                            >
                              <HelpCircle className="h-3.5 w-3.5 shrink-0" />
                              <span className="truncate">{q.title}</span>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>

                    <Button
                      type="button"
                      variant={exam ? 'default' : 'outline'}
                      disabled={!exam}
                      onClick={() => exam && setPackageExam(exam)}
                      className="w-full gap-1.5"
                    >
                      <Layers className="h-4 w-4" strokeWidth={1.75} />
                      <span>
                        {exam
                          ? 'Kelola Isi Paket (Materi & Soal)'
                          : 'Simpan Jadwal/Ujian Terlebih Dahulu'}
                      </span>
                    </Button>

                    {exam && (
                      <EntityReminderCard
                        sourceType="exam"
                        sourceId={exam.id}
                        targetLabel={exam.title}
                        hasAnchorTime={Boolean(exam.exam_at)}
                        compact
                      />
                    )}
                  </CardContent>
                </Card>
              );
            })}
          </div>
        </TabsContent>

        {/* Tab 4: Bank Soal */}
        <TabsContent value="questions">
          <QuestionBankSection courseId={course.id} courseTasks={tasks} exams={course.exams} />
        </TabsContent>

        {/* Tab 5: Riwayat */}
        <TabsContent value="history">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 font-display text-xl font-normal">
                <History className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <span>Riwayat Unggahan Mata Kuliah</span>
              </CardTitle>
              <CardDescription>
                Urutan kronologis seluruh berkas dan tautan materi yang pernah ditambahkan.
              </CardDescription>
            </CardHeader>
            <CardContent>
              {allUploads.length === 0 ? (
                <p className="py-6 text-center text-sm text-ink-secondary">
                  Belum ada riwayat unggahan pada mata kuliah ini.
                </p>
              ) : (
                <div className="space-y-3 border-l-2 border-subtle pl-4">
                  {allUploads.map((item) => {
                    const timestamp = new Intl.DateTimeFormat('id-ID', {
                      day: 'numeric',
                      month: 'short',
                      year: 'numeric',
                      hour: '2-digit',
                      minute: '2-digit',
                      hour12: false,
                    }).format(new Date(item.created_at));
                    return (
                      <div key={item.id} className="flex flex-col justify-between gap-1 sm:flex-row sm:items-center">
                        <div className="min-w-0">
                          <Link
                            to={`/materials/${item.id}`}
                            className="text-sm font-medium text-ink hover:text-burgundy hover:underline"
                          >
                            {item.title}
                          </Link>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                            <span className="uppercase">{item.upload_type}</span>
                            {item.task_title && <span>· Tugas: {item.task_title}</span>}
                            {item.exam_type && (
                              <span className="uppercase">· Paket {item.exam_type}</span>
                            )}
                            {item.file_size > 0 && (
                              <span className="font-mono tabular-nums">
                                · {formatBytes(item.file_size)}
                              </span>
                            )}
                          </div>
                        </div>
                        <span className="shrink-0 font-mono text-xs text-ink-secondary tabular-nums">
                          {timestamp}
                        </span>
                      </div>
                    );
                  })}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Modals */}
      <CourseFormDialog
        open={editCourseOpen}
        onOpenChange={setEditCourseOpen}
        course={course}
      />

      <ConfirmDialog
        open={deleteCourseOpen}
        onOpenChange={setDeleteCourseOpen}
        title="Hapus Mata Kuliah?"
        description={`Mata kuliah "${course.title}" beserta relasinya akan dihapus.`}
        confirmLabel="Hapus Mata Kuliah"
        destructive
        loading={deleteCourse.isPending}
        onConfirm={handleConfirmDeleteCourse}
      />

      {/* Quick Create Course Task Dialog */}
      <Dialog open={createTaskOpen} onOpenChange={setCreateTaskOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Tambah Tugas Kuliah
            </DialogTitle>
            <DialogDescription>
              Tugas akan langsung terikat ke {course.title} dengan kategori Kuliah.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreateCourseTask} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="ct-title">Judul Tugas *</Label>
              <Input
                id="ct-title"
                value={newTaskTitle}
                onChange={(e) => setNewTaskTitle(e.target.value)}
                placeholder="Contoh: Kerjakan Modul Praktikum 3"
                required
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label htmlFor="ct-due">Tanggal Deadline</Label>
                <Input
                  id="ct-due"
                  type="date"
                  value={newTaskDueDate}
                  onChange={(e) => setNewTaskDueDate(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-1.5">
                <Label>Prioritas</Label>
                <Select
                  value={newTaskPriority}
                  onValueChange={(v) => setNewTaskPriority(v as TaskPriority)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="low">Rendah</SelectItem>
                    <SelectItem value="medium">Sedang</SelectItem>
                    <SelectItem value="high">Tinggi</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="ct-portal">Portal Pengumpulan (Opsional)</Label>
              <Input
                id="ct-portal"
                value={newTaskPortal}
                onChange={(e) => setNewTaskPortal(e.target.value)}
                placeholder="Link LMS / Google Classroom / Email dosen"
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setCreateTaskOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createTask.isPending}>
                {createTask.isPending ? 'Menyimpan...' : 'Simpan Tugas'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Upsert Exam Dialog */}
      <Dialog open={Boolean(examModalType)} onOpenChange={(o) => !o && setExamModalType(null)}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Atur Paket {examModalType?.toUpperCase()}
            </DialogTitle>
            <DialogDescription>
              Setiap mata kuliah memiliki maksimal 1 paket UTS dan 1 paket UAS.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSaveExam} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="ex-title">Judul Ujian *</Label>
              <Input
                id="ex-title"
                value={examTitle}
                onChange={(e) => setExamTitle(e.target.value)}
                required
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="ex-at">Jadwal Pelaksanaan</Label>
              <Input
                id="ex-at"
                type="datetime-local"
                value={examAtLocal}
                onChange={(e) => setExamAtLocal(e.target.value)}
                className="font-mono tabular-nums"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="ex-desc">Cakupan Materi / Catatan</Label>
              <Textarea
                id="ex-desc"
                rows={3}
                value={examDescription}
                onChange={(e) => setExamDescription(e.target.value)}
                placeholder="Bab 1–5, sifat ujian (Open Book / Closed Book), dll."
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setExamModalType(null)}>
                Batal
              </Button>
              <Button type="submit" disabled={upsertExam.isPending}>
                {upsertExam.isPending ? 'Menyimpan...' : 'Simpan Ujian'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ExamPackageModal
        open={Boolean(packageExam)}
        onOpenChange={(o) => !o && setPackageExam(null)}
        courseId={course.id}
        exam={packageExam}
      />
    </div>
  );
}
