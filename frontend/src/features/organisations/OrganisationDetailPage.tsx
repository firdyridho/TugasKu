import * as React from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CalendarDays,
  CheckCircle2,
  Circle,
  Clock,
  ExternalLink,
  FileText,
  MapPin,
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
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
import { EntityReminderCard } from '@/components/common/EntityReminderCard';
import { SoftIncompleteBadge } from '@/components/common/SoftIncompleteBadge';
import { UploadProgressModal } from '@/components/common/UploadProgressModal';
import {
  getDeadlineUrgency,
  getNextQuickCycleStatus,
  getStatusLabel,
} from '@/features/tasks/taskUtils';
import {
  AGENDA_TYPE_OPTIONS,
  ORG_MATERIAL_TYPE_OPTIONS,
  ORG_TYPE_OPTIONS,
  useArchiveOrganisation,
  useCreateOrgAgenda,
  useCreateOrgMaterial,
  useDeleteOrgAgenda,
  useDeleteOrgMaterial,
  useDeleteOrganisation,
  useOrgAgendas,
  useOrganisationDetail,
  useOrgMaterials,
  useUpdateOrgAgenda,
  useUpdateOrganisation,
  useUpdateOrgMaterial,
  type AgendaStatus,
  type AgendaType,
  type OrgAgendaDTO,
  type OrgMaterialDTO,
  type OrgMaterialType,
  type OrgType,
} from '@/lib/api/organisations';
import {
  useCompleteTask,
  useCreateTask,
  useReopenTask,
  useTasks,
  useUpdateTask,
  type TaskPriority,
  type TaskStatus,
} from '@/lib/api/tasks';
import { formatBytes, getUploadStreamUrl, useCreateUpload } from '@/lib/api/uploads';
import { ApiError } from '@/lib/api/client';

const ORG_TYPE_LABELS: Record<OrgType, string> = {
  ukm: 'UKM',
  ormawa: 'Ormawa',
  community: 'Komunitas',
  other: 'Lainnya',
};

const AGENDA_TYPE_LABELS: Record<AgendaType, string> = {
  meeting: 'Rapat',
  event: 'Acara',
  deadline: 'Tenggat',
  other: 'Lainnya',
};

const MATERIAL_TYPE_LABELS: Record<OrgMaterialType, string> = {
  notulensi: 'Notulensi',
  ad_art: 'AD/ART',
  guide: 'Panduan',
  proposal: 'Proposal',
  other: 'Lainnya',
};

export function OrganisationDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const { data: org, isLoading, isError } = useOrganisationDetail(id);
  const updateOrg = useUpdateOrganisation();
  const archiveOrg = useArchiveOrganisation();
  const deleteOrg = useDeleteOrganisation();

  // Header Edit & Delete
  const [editOrgOpen, setEditOrgOpen] = React.useState(false);
  const [editName, setEditName] = React.useState('');
  const [editType, setEditType] = React.useState<OrgType>('community');
  const [editDesc, setEditDesc] = React.useState('');
  const [deleteOrgOpen, setDeleteOrgOpen] = React.useState(false);

  // Tab 1: Tasks
  const [taskStatusFilter, setTaskStatusFilter] = React.useState<TaskStatus | 'all'>('all');
  const [taskSearch, setTaskSearch] = React.useState('');
  const [createTaskOpen, setCreateTaskOpen] = React.useState(false);
  const [newTaskTitle, setNewTaskTitle] = React.useState('');
  const [newTaskDueDate, setNewTaskDueDate] = React.useState('');
  const [newTaskPriority, setNewTaskPriority] = React.useState<TaskPriority>('medium');

  const { data: tasksRes, isLoading: tasksLoading } = useTasks({
    org_id: id,
    status: taskStatusFilter === 'all' ? '' : taskStatusFilter,
    search: taskSearch,
    per_page: 50,
  });
  const tasks = tasksRes?.data ?? [];
  const createTask = useCreateTask();
  const updateTask = useUpdateTask();
  const completeTask = useCompleteTask();
  const reopenTask = useReopenTask();

  // Tab 2: Materials & Notulensi
  const [matTypeFilter, setMatTypeFilter] = React.useState<string>('all');
  const [matSearch, setMatSearch] = React.useState('');
  const [matDialogOpen, setMatDialogOpen] = React.useState(false);
  const [editingMat, setEditingMat] = React.useState<OrgMaterialDTO | null>(null);
  const [readMat, setReadMat] = React.useState<OrgMaterialDTO | null>(null);
  const [deleteMatTarget, setDeleteMatTarget] = React.useState<OrgMaterialDTO | null>(null);

  const [matTitle, setMatTitle] = React.useState('');
  const [matType, setMatType] = React.useState<OrgMaterialType>('notulensi');
  const [matDate, setMatDate] = React.useState('');
  const [matTaskId, setMatTaskId] = React.useState<string>('none');
  const [matLink, setMatLink] = React.useState('');
  const [matContent, setMatContent] = React.useState('');
  const [matFile, setMatFile] = React.useState<File | null>(null);
  const [uploadState, setUploadState] = React.useState({
    active: false,
    fileName: '',
    fileSize: 0,
    progress: 0,
  });
  const abortRef = React.useRef<AbortController | null>(null);

  const { data: materials = [], isLoading: materialsLoading } = useOrgMaterials(
    id,
    matTypeFilter === 'all' ? '' : matTypeFilter,
    matSearch,
  );
  const createUpload = useCreateUpload();
  const createMat = useCreateOrgMaterial();
  const updateMat = useUpdateOrgMaterial();
  const deleteMat = useDeleteOrgMaterial();

  // Tab 3: Agendas
  const [agendaTypeFilter, setAgendaTypeFilter] = React.useState<string>('all');
  const [agendaStatusFilter, setAgendaStatusFilter] = React.useState<string>('all');
  const [agendaDialogOpen, setAgendaDialogOpen] = React.useState(false);
  const [editingAgenda, setEditingAgenda] = React.useState<OrgAgendaDTO | null>(null);
  const [deleteAgendaTarget, setDeleteAgendaTarget] = React.useState<OrgAgendaDTO | null>(null);

  const [agTitle, setAgTitle] = React.useState('');
  const [agType, setAgType] = React.useState<AgendaType>('meeting');
  const [agDate, setAgDate] = React.useState('');
  const [agStart, setAgStart] = React.useState('');
  const [agEnd, setAgEnd] = React.useState('');
  const [agLocation, setAgLocation] = React.useState('');
  const [agDescription, setAgDescription] = React.useState('');

  const { data: agendas = [], isLoading: agendasLoading } = useOrgAgendas(
    id,
    agendaTypeFilter === 'all' ? '' : agendaTypeFilter,
    agendaStatusFilter === 'all' ? '' : agendaStatusFilter,
  );
  const createAgenda = useCreateOrgAgenda();
  const updateAgenda = useUpdateOrgAgenda();
  const deleteAgenda = useDeleteOrgAgenda();

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-32 w-full rounded-xl" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </div>
    );
  }

  if (isError || !org) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center py-12 text-center">
          <p className="font-display text-xl text-ink">Organisasi tidak ditemukan</p>
          <Button asChild variant="outline" className="mt-4">
            <Link to="/organisations">Kembali ke Organisasi</Link>
          </Button>
        </CardContent>
      </Card>
    );
  }

  const isIncomplete = !org.description?.trim();

  function openEditOrg() {
    if (!org) return;
    setEditName(org.name);
    setEditType(org.org_type);
    setEditDesc(org.description ?? '');
    setEditOrgOpen(true);
  }

  async function handleSaveOrg(e: React.FormEvent) {
    e.preventDefault();
    if (!org) return;
    try {
      await updateOrg.mutateAsync({
        id: org.id,
        data: {
          name: editName.trim(),
          org_type: editType,
          description: editDesc.trim() || null,
        },
      });
      toast.success('Data organisasi diperbarui.');
      setEditOrgOpen(false);
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal memperbarui organisasi.');
    }
  }

  async function handleToggleArchive() {
    if (!org) return;
    try {
      await archiveOrg.mutateAsync({ id: org.id, archived: !org.archived_at });
      toast.success(org.archived_at ? 'Organisasi dipulihkan.' : 'Organisasi diarsipkan.');
    } catch {
      toast.error('Gagal mengubah status arsip.');
    }
  }

  async function handleDeleteOrg() {
    if (!org) return;
    try {
      await deleteOrg.mutateAsync(org.id);
      toast.success('Organisasi dihapus.');
      navigate('/organisations', { replace: true });
    } catch {
      toast.error('Gagal menghapus organisasi.');
    }
  }

  async function handleCreateOrgTask(e: React.FormEvent) {
    e.preventDefault();
    if (!org || !newTaskTitle.trim()) return;
    try {
      await createTask.mutateAsync({
        title: newTaskTitle.trim(),
        org_id: org.id,
        priority: newTaskPriority,
        status: 'todo',
        due_date: newTaskDueDate || null,
      });
      toast.success('Tugas ditambahkan (otomatis masuk kategori Organisasi).');
      setCreateTaskOpen(false);
      setNewTaskTitle('');
      setNewTaskDueDate('');
      setNewTaskPriority('medium');
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal membuat tugas.');
    }
  }

  async function handleCycleTask(taskId: string, current: TaskStatus) {
    const next = getNextQuickCycleStatus(current);
    try {
      if (next === 'completed') await completeTask.mutateAsync(taskId);
      else if (current === 'completed') await reopenTask.mutateAsync({ id: taskId, status: next });
      else await updateTask.mutateAsync({ id: taskId, data: { status: next } });
    } catch {
      toast.error('Gagal memperbarui status tugas.');
    }
  }

  function openMaterialModal(existing?: OrgMaterialDTO) {
    if (existing) {
      setEditingMat(existing);
      setMatTitle(existing.title);
      setMatType(existing.material_type);
      setMatDate(existing.material_date ?? '');
      setMatTaskId(existing.task_id ?? 'none');
      setMatLink(existing.link_url ?? '');
      setMatContent(existing.content ?? '');
      setMatFile(null);
    } else {
      setEditingMat(null);
      setMatTitle('');
      setMatType('notulensi');
      setMatDate('');
      setMatTaskId('none');
      setMatLink('');
      setMatContent('');
      setMatFile(null);
    }
    setMatDialogOpen(true);
  }

  async function handleSaveMaterial(e: React.FormEvent) {
    e.preventDefault();
    if (!org || !matTitle.trim()) return;

    let uploadedId: string | null | undefined = editingMat ? editingMat.upload_id : null;
    if (matFile) {
      if (matFile.size > 25 * 1024 * 1024) {
        toast.error('Ukuran lampiran maksimal 25 MB.');
        return;
      }
      const controller = new AbortController();
      abortRef.current = controller;
      setUploadState({
        active: true,
        fileName: matFile.name,
        fileSize: matFile.size,
        progress: 0,
      });

      try {
        const uploaded = await createUpload.mutateAsync({
          payload: {
            org_id: org.id,
            task_id: matTaskId === 'none' ? null : matTaskId,
            upload_type: 'material',
            title: matTitle.trim(),
            file: matFile,
          },
          onProgress: (p) => setUploadState((prev) => ({ ...prev, progress: p })),
          signal: controller.signal,
        });
        uploadedId = uploaded.id;
      } catch (err) {
        setUploadState({ active: false, fileName: '', fileSize: 0, progress: 0 });
        abortRef.current = null;
        if (err instanceof DOMException && err.name === 'AbortError') {
          toast.info('Unggahan lampiran dibatalkan.');
        } else if (err instanceof ApiError) {
          toast.error(err.details[0]?.message ?? err.message);
        } else {
          toast.error('Gagal mengunggah lampiran.');
        }
        return;
      } finally {
        setUploadState({ active: false, fileName: '', fileSize: 0, progress: 0 });
        abortRef.current = null;
      }
    }

    const payload = {
      title: matTitle.trim(),
      material_type: matType,
      material_date: matDate || null,
      task_id: matTaskId === 'none' ? null : matTaskId,
      upload_id: uploadedId,
      link_url: matLink.trim() || null,
      content: matContent.trim() || null,
    };

    try {
      if (editingMat) {
        await updateMat.mutateAsync({ id: editingMat.id, orgId: org.id, data: payload });
        toast.success('Materi/notulensi diperbarui.');
      } else {
        await createMat.mutateAsync({ orgId: org.id, data: payload });
        toast.success('Materi/notulensi ditambahkan.');
      }
      setMatDialogOpen(false);
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal menyimpan materi organisasi.');
    }
  }

  function openAgendaModal(existing?: OrgAgendaDTO) {
    if (existing) {
      setEditingAgenda(existing);
      setAgTitle(existing.title);
      setAgType(existing.agenda_type);
      setAgDate(existing.agenda_date);
      setAgStart(existing.start_time ?? '');
      setAgEnd(existing.end_time ?? '');
      setAgLocation(existing.location ?? '');
      setAgDescription(existing.description ?? '');
    } else {
      setEditingAgenda(null);
      setAgTitle('');
      setAgType('meeting');
      setAgDate('');
      setAgStart('');
      setAgEnd('');
      setAgLocation('');
      setAgDescription('');
    }
    setAgendaDialogOpen(true);
  }

  async function handleSaveAgenda(e: React.FormEvent) {
    e.preventDefault();
    if (!org || !agTitle.trim() || !agDate) {
      toast.error('Judul dan tanggal agenda wajib diisi.');
      return;
    }
    const payload = {
      title: agTitle.trim(),
      agenda_type: agType,
      agenda_date: agDate,
      start_time: agStart || null,
      end_time: agEnd || null,
      location: agLocation.trim() || null,
      description: agDescription.trim() || null,
    };

    try {
      if (editingAgenda) {
        await updateAgenda.mutateAsync({ id: editingAgenda.id, orgId: org.id, data: payload });
        toast.success('Agenda diperbarui.');
      } else {
        await createAgenda.mutateAsync({ orgId: org.id, data: payload });
        toast.success('Agenda ditambahkan.');
      }
      setAgendaDialogOpen(false);
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.details[0]?.message ?? err.message);
      else toast.error('Gagal menyimpan agenda.');
    }
  }

  async function handleToggleAgendaStatus(agenda: OrgAgendaDTO) {
    if (!org) return;
    const nextStatus: AgendaStatus = agenda.status === 'completed' ? 'planned' : 'completed';
    try {
      await updateAgenda.mutateAsync({
        id: agenda.id,
        orgId: org.id,
        data: { status: nextStatus },
      });
    } catch {
      toast.error('Gagal memperbarui status agenda.');
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2 text-xs text-ink-secondary">
        <Link to="/organisations" className="inline-flex items-center gap-1 hover:text-ink">
          <ArrowLeft className="h-3.5 w-3.5" strokeWidth={1.75} />
          <span>Organisasi</span>
        </Link>
        <span>/</span>
        <span className="truncate font-medium text-ink">{org.name}</span>
      </div>

      {/* Org Header */}
      <Card>
        <CardContent className="flex flex-col gap-4 p-5 sm:flex-row sm:items-start sm:justify-between">
          <div className="space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="outline">{ORG_TYPE_LABELS[org.org_type]}</Badge>
              {org.archived_at && <Badge variant="secondary">Diarsipkan</Badge>}
              <SoftIncompleteBadge show={isIncomplete} label="Deskripsi belum diisi" />
            </div>

            <h1 className="font-display text-3xl tracking-tight text-ink">{org.name}</h1>

            {org.description && (
              <p className="max-w-2xl text-sm leading-relaxed text-ink-secondary">
                {org.description}
              </p>
            )}
          </div>

          <div className="flex shrink-0 flex-wrap items-center gap-2">
            <Button type="button" variant="outline" size="sm" onClick={openEditOrg} className="gap-1.5">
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
              {org.archived_at ? (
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
              onClick={() => setDeleteOrgOpen(true)}
              className="text-danger hover:text-danger"
            >
              <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 3 Tabs */}
      <Tabs defaultValue="tasks" className="space-y-4">
        <TabsList className="flex h-auto w-full flex-wrap justify-start gap-1 border border-subtle bg-surface p-1.5">
          <TabsTrigger value="tasks" className="gap-1.5">
            <span>Tugas</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({org.active_tasks_count})
            </span>
          </TabsTrigger>
          <TabsTrigger value="materials" className="gap-1.5">
            <span>Materi & Notulensi Rapat</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({materials.length})
            </span>
          </TabsTrigger>
          <TabsTrigger value="agendas" className="gap-1.5">
            <span>Agenda & Jadwal</span>
            <span className="font-mono text-[11px] opacity-80 tabular-nums">
              ({agendas.length})
            </span>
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
                  placeholder="Cari tugas organisasi..."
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
              <span>Tambah Tugas Organisasi</span>
            </Button>
          </div>

          {tasksLoading ? (
            <Skeleton className="h-36 w-full rounded-xl" />
          ) : tasks.length === 0 ? (
            <Card className="border-dashed">
              <CardContent className="py-10 text-center text-sm text-ink-secondary">
                Belum ada tugas organisasi. Tugas yang dibuat di sini otomatis masuk kategori Organisasi.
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

        {/* Tab 2: Materi & Notulensi Rapat */}
        <TabsContent value="materials" className="space-y-4">
          <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex flex-1 flex-col gap-2 sm:flex-row sm:items-center">
              <div className="relative flex-1 sm:max-w-xs">
                <Search
                  className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-ink-secondary"
                  strokeWidth={1.75}
                />
                <Input
                  value={matSearch}
                  onChange={(e) => setMatSearch(e.target.value)}
                  placeholder="Cari judul atau isi notulensi..."
                  className="h-9 pl-8 text-sm"
                />
              </div>
              <Select value={matTypeFilter} onValueChange={setMatTypeFilter}>
                <SelectTrigger className="h-9 w-full sm:w-44">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Semua Jenis</SelectItem>
                  {ORG_MATERIAL_TYPE_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <Button size="sm" onClick={() => openMaterialModal()} className="gap-1.5">
              <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Catat Notulensi / Materi</span>
            </Button>
          </div>

          {materialsLoading ? (
            <Skeleton className="h-36 w-full rounded-xl" />
          ) : materials.length === 0 ? (
            <Card className="border-dashed">
              <CardContent className="py-10 text-center text-sm text-ink-secondary">
                Belum ada catatan rapat atau dokumen organisasi.
              </CardContent>
            </Card>
          ) : (
            <div className="space-y-3">
              {materials.map((m) => (
                <Card key={m.id}>
                  <CardContent className="flex flex-col gap-3 p-4 sm:flex-row sm:items-start sm:justify-between">
                    <div className="min-w-0 space-y-1.5">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <Badge variant="gold" className="text-[11px]">
                          {MATERIAL_TYPE_LABELS[m.material_type]}
                        </Badge>
                        {m.material_date && (
                          <span className="font-mono text-xs text-ink-secondary tabular-nums">
                            {m.material_date}
                          </span>
                        )}
                        {m.task_title && (
                          <Badge variant="secondary" className="text-[11px]">
                            Tugas: {m.task_title}
                          </Badge>
                        )}
                      </div>

                      <button
                        type="button"
                        onClick={() => setReadMat(m)}
                        className="block text-left font-display text-xl text-ink hover:text-burgundy hover:underline"
                      >
                        {m.title}
                      </button>

                      {m.content && (
                        <p className="line-clamp-2 text-xs leading-relaxed text-ink-secondary">
                          {m.content}
                        </p>
                      )}

                      <div className="flex flex-wrap items-center gap-2 pt-1 text-xs">
                        {m.upload_id && (
                          <Link
                            to={`/materials/${m.upload_id}`}
                            className="inline-flex items-center gap-1 rounded-md border border-subtle bg-elevated px-2 py-1 text-burgundy hover:underline"
                          >
                            <FileText className="h-3.5 w-3.5" strokeWidth={1.75} />
                            <span>{m.upload_filename || 'Lampiran Berkas'}</span>
                            {m.upload_file_size ? (
                              <span className="font-mono text-[10px] text-ink-secondary tabular-nums">
                                ({formatBytes(m.upload_file_size)})
                              </span>
                            ) : null}
                          </Link>
                        )}
                        {m.link_url && (
                          <a
                            href={m.link_url}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex items-center gap-1 rounded-md border border-subtle bg-elevated px-2 py-1 text-burgundy hover:underline"
                          >
                            <ExternalLink className="h-3 w-3" strokeWidth={1.75} />
                            <span>Buka Tautan</span>
                          </a>
                        )}
                      </div>
                    </div>

                    <div className="flex shrink-0 items-center gap-1">
                      <Button type="button" variant="outline" size="sm" onClick={() => setReadMat(m)}>
                        Baca
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => openMaterialModal(m)}
                      >
                        <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setDeleteMatTarget(m)}
                        className="text-danger hover:text-danger"
                      >
                        <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>

        {/* Tab 3: Agenda & Jadwal */}
        <TabsContent value="agendas" className="space-y-4">
          <div className="flex flex-col gap-3 rounded-xl border border-subtle bg-surface p-3.5 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex flex-wrap items-center gap-2">
              <Select value={agendaTypeFilter} onValueChange={setAgendaTypeFilter}>
                <SelectTrigger className="h-9 w-36">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Semua Jenis</SelectItem>
                  {AGENDA_TYPE_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Select value={agendaStatusFilter} onValueChange={setAgendaStatusFilter}>
                <SelectTrigger className="h-9 w-40">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Semua Status</SelectItem>
                  <SelectItem value="planned">Direncanakan</SelectItem>
                  <SelectItem value="completed">Selesai</SelectItem>
                  <SelectItem value="cancelled">Dibatalkan</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <Button size="sm" onClick={() => openAgendaModal()} className="gap-1.5">
              <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Tambah Agenda</span>
            </Button>
          </div>

          {agendasLoading ? (
            <Skeleton className="h-36 w-full rounded-xl" />
          ) : agendas.length === 0 ? (
            <Card className="border-dashed">
              <CardContent className="py-10 text-center text-sm text-ink-secondary">
                Belum ada jadwal atau agenda pada filter ini.
              </CardContent>
            </Card>
          ) : (
            <div className="divide-y divide-subtle overflow-hidden rounded-xl border border-subtle bg-surface">
              {agendas.map((ag) => {
                const isDone = ag.status === 'completed';
                return (
                  <div
                    key={ag.id}
                    className="flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div className="flex min-w-0 items-start gap-3">
                      <button
                        type="button"
                        onClick={() => handleToggleAgendaStatus(ag)}
                        className="mt-0.5 shrink-0 text-ink-secondary hover:text-burgundy"
                        aria-label={`Ubah status ${ag.title}`}
                      >
                        {isDone ? (
                          <CheckCircle2 className="h-5 w-5 text-success" strokeWidth={1.75} />
                        ) : (
                          <Circle className="h-5 w-5" strokeWidth={1.75} />
                        )}
                      </button>

                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <Badge variant="outline" className="text-[11px]">
                            {AGENDA_TYPE_LABELS[ag.agenda_type]}
                          </Badge>
                          <span className="inline-flex items-center gap-1 font-mono text-xs text-burgundy tabular-nums">
                            <CalendarDays className="h-3 w-3" strokeWidth={1.75} />
                            <span>{ag.agenda_date}</span>
                          </span>
                          {(ag.start_time || ag.end_time) && (
                            <span className="inline-flex items-center gap-1 font-mono text-xs text-ink-secondary tabular-nums">
                              <Clock className="h-3 w-3" strokeWidth={1.75} />
                              <span>
                                {ag.start_time ?? '--:--'}
                                {ag.end_time ? `–${ag.end_time}` : ''}
                              </span>
                            </span>
                          )}
                          {ag.location && (
                            <span className="inline-flex items-center gap-1 text-xs text-ink-secondary">
                              <MapPin className="h-3 w-3" strokeWidth={1.75} />
                              <span>{ag.location}</span>
                            </span>
                          )}
                        </div>
                        <p
                          className={`text-sm font-medium ${
                            isDone ? 'text-ink-secondary line-through' : 'text-ink'
                          }`}
                        >
                          {ag.title}
                        </p>
                        {ag.description && (
                          <p className="text-xs text-ink-secondary">{ag.description}</p>
                        )}
                      </div>
                    </div>

                    <div className="flex shrink-0 items-center gap-1 self-end sm:self-auto">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => openAgendaModal(ag)}
                      >
                        <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setDeleteAgendaTarget(ag)}
                        className="text-danger hover:text-danger"
                      >
                        <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </Button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </TabsContent>
      </Tabs>

      {/* Edit Org Dialog */}
      <Dialog open={editOrgOpen} onOpenChange={setEditOrgOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Ubah Organisasi
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSaveOrg} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="eo-name">Nama Organisasi *</Label>
              <Input
                id="eo-name"
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-1.5">
              <Label>Jenis</Label>
              <Select value={editType} onValueChange={(v) => setEditType(v as OrgType)}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {ORG_TYPE_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="eo-desc">Deskripsi</Label>
              <Textarea
                id="eo-desc"
                rows={3}
                value={editDesc}
                onChange={(e) => setEditDesc(e.target.value)}
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setEditOrgOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={updateOrg.isPending}>
                {updateOrg.isPending ? 'Menyimpan...' : 'Simpan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Create Org Task Dialog */}
      <Dialog open={createTaskOpen} onOpenChange={setCreateTaskOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              Tambah Tugas Organisasi
            </DialogTitle>
            <DialogDescription>
              Tugas otomatis terikat ke {org.name} dan diberi kategori Organisasi.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreateOrgTask} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="ot-title">Judul Tugas *</Label>
              <Input
                id="ot-title"
                value={newTaskTitle}
                onChange={(e) => setNewTaskTitle(e.target.value)}
                placeholder="Contoh: Susun Rundown Mubes"
                required
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label htmlFor="ot-due">Tanggal Deadline</Label>
                <Input
                  id="ot-due"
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

      {/* Material / Notulensi Create & Edit Modal */}
      <Dialog open={matDialogOpen} onOpenChange={setMatDialogOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              {editingMat ? 'Ubah Materi / Notulensi' : 'Catat Notulensi / Materi Baru'}
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSaveMaterial} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="om-title">Judul *</Label>
              <Input
                id="om-title"
                value={matTitle}
                onChange={(e) => setMatTitle(e.target.value)}
                placeholder="Contoh: Notulensi Rapat Pleno I"
                required
              />
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="space-y-1.5">
                <Label>Jenis</Label>
                <Select value={matType} onValueChange={(v) => setMatType(v as OrgMaterialType)}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {ORG_MATERIAL_TYPE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="om-date">Tanggal</Label>
                <Input
                  id="om-date"
                  type="date"
                  value={matDate}
                  onChange={(e) => setMatDate(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-1.5">
                <Label>Terkait Tugas</Label>
                <Select value={matTaskId} onValueChange={setMatTaskId}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Umum Organisasi</SelectItem>
                    {tasks.map((t) => (
                      <SelectItem key={t.id} value={t.id}>
                        {t.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="om-content">Isi Teks / Ringkasan Keputusan</Label>
              <Textarea
                id="om-content"
                rows={5}
                value={matContent}
                onChange={(e) => setMatContent(e.target.value)}
                placeholder="Poin pembahasan, penanggung jawab, dan hasil keputusan..."
              />
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="om-link">Tautan Dokumen (Opsional)</Label>
                <Input
                  id="om-link"
                  type="url"
                  value={matLink}
                  onChange={(e) => setMatLink(e.target.value)}
                  placeholder="https://docs.google.com/..."
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="om-file">Lampiran Berkas (Maks 25 MB)</Label>
                <Input
                  id="om-file"
                  type="file"
                  onChange={(e) => setMatFile(e.target.files?.[0] ?? null)}
                />
              </div>
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setMatDialogOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createMat.isPending || updateMat.isPending}>
                {createMat.isPending || updateMat.isPending ? 'Menyimpan...' : 'Simpan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Full Read Modal for Org Material / Notulensi */}
      <Dialog open={Boolean(readMat)} onOpenChange={(o) => !o && setReadMat(null)}>
        <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <div className="flex items-center gap-2">
              {readMat && (
                <Badge variant="gold">{MATERIAL_TYPE_LABELS[readMat.material_type]}</Badge>
              )}
              {readMat?.material_date && (
                <span className="font-mono text-xs text-ink-secondary tabular-nums">
                  {readMat.material_date}
                </span>
              )}
            </div>
            <DialogTitle className="pt-1 font-display text-2xl font-normal">
              {readMat?.title}
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="rounded-lg border border-subtle bg-elevated p-4 text-sm leading-relaxed text-ink whitespace-pre-wrap">
              {readMat?.content || 'Tidak ada isi teks tertulis.'}
            </div>
            <div className="flex flex-wrap gap-2">
              {readMat?.upload_id && (
                <>
                  <Button asChild size="sm" variant="outline">
                    <Link to={`/materials/${readMat.upload_id}`}>Buka Halaman Berkas</Link>
                  </Button>
                  <Button asChild size="sm" variant="ghost">
                    <a href={getUploadStreamUrl(readMat.upload_id, 'attachment')}>
                      Unduh Lampiran
                    </a>
                  </Button>
                </>
              )}
              {readMat?.link_url && (
                <Button asChild size="sm">
                  <a href={readMat.link_url} target="_blank" rel="noreferrer">
                    Buka Tautan
                  </a>
                </Button>
              )}
            </div>
          </div>
        </DialogContent>
      </Dialog>

      {/* Agenda Create / Edit Modal */}
      <Dialog open={agendaDialogOpen} onOpenChange={setAgendaDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="font-display text-2xl font-normal">
              {editingAgenda ? 'Ubah Agenda' : 'Tambah Agenda'}
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSaveAgenda} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="ag-title">Judul Agenda *</Label>
              <Input
                id="ag-title"
                value={agTitle}
                onChange={(e) => setAgTitle(e.target.value)}
                required
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Jenis</Label>
                <Select value={agType} onValueChange={(v) => setAgType(v as AgendaType)}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {AGENDA_TYPE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ag-date">Tanggal *</Label>
                <Input
                  id="ag-date"
                  type="date"
                  value={agDate}
                  onChange={(e) => setAgDate(e.target.value)}
                  className="font-mono tabular-nums"
                  required
                />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label htmlFor="ag-start">Jam Mulai</Label>
                <Input
                  id="ag-start"
                  type="time"
                  value={agStart}
                  onChange={(e) => setAgStart(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ag-end">Jam Selesai</Label>
                <Input
                  id="ag-end"
                  type="time"
                  value={agEnd}
                  onChange={(e) => setAgEnd(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="ag-loc">Lokasi / Ruang</Label>
              <Input
                id="ag-loc"
                value={agLocation}
                onChange={(e) => setAgLocation(e.target.value)}
                placeholder="Sekretariat / Google Meet"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="ag-desc">Keterangan</Label>
              <Textarea
                id="ag-desc"
                rows={2}
                value={agDescription}
                onChange={(e) => setAgDescription(e.target.value)}
              />
            </div>
            {editingAgenda && (
              <EntityReminderCard
                sourceType="org_agenda"
                sourceId={editingAgenda.id}
                targetLabel={editingAgenda.title}
                hasAnchorTime={Boolean(editingAgenda.agenda_date)}
                compact
              />
            )}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setAgendaDialogOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createAgenda.isPending || updateAgenda.isPending}>
                {createAgenda.isPending || updateAgenda.isPending ? 'Menyimpan...' : 'Simpan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteOrgOpen}
        onOpenChange={setDeleteOrgOpen}
        title="Hapus Organisasi?"
        description={`Organisasi "${org.name}" akan dihapus beserta tugas dan catatannya.`}
        confirmLabel="Hapus Organisasi"
        destructive
        loading={deleteOrg.isPending}
        onConfirm={handleDeleteOrg}
      />

      <ConfirmDialog
        open={Boolean(deleteMatTarget)}
        onOpenChange={(o) => !o && setDeleteMatTarget(null)}
        title="Hapus Catatan?"
        description={`"${deleteMatTarget?.title ?? ''}" akan dihapus.`}
        confirmLabel="Hapus"
        destructive
        loading={deleteMat.isPending}
        onConfirm={async () => {
          if (!deleteMatTarget) return;
          await deleteMat.mutateAsync({ id: deleteMatTarget.id, orgId: org.id });
          toast.success('Materi organisasi dihapus.');
          setDeleteMatTarget(null);
        }}
      />

      <ConfirmDialog
        open={Boolean(deleteAgendaTarget)}
        onOpenChange={(o) => !o && setDeleteAgendaTarget(null)}
        title="Hapus Agenda?"
        description={`Agenda "${deleteAgendaTarget?.title ?? ''}" akan dihapus.`}
        confirmLabel="Hapus"
        destructive
        loading={deleteAgenda.isPending}
        onConfirm={async () => {
          if (!deleteAgendaTarget) return;
          await deleteAgenda.mutateAsync({ id: deleteAgendaTarget.id, orgId: org.id });
          toast.success('Agenda dihapus.');
          setDeleteAgendaTarget(null);
        }}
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
