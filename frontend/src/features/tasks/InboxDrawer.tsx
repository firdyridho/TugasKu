import * as React from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { ArrowRight, Inbox, Plus, Target, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import {
  useConvertTaskToGoal,
  useDeleteTask,
  useTasks,
  useUpdateTask,
  type TaskDTO,
} from '@/lib/api/tasks';
import { ApiError } from '@/lib/api/client';

interface InboxDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onOpenQuickAddInbox: () => void;
}

export function InboxDrawer({
  open,
  onOpenChange,
  onOpenQuickAddInbox,
}: InboxDrawerProps) {
  const navigate = useNavigate();
  const { data, isLoading } = useTasks({ status: 'inbox', archived: 'active', per_page: 50 });
  const updateTask = useUpdateTask();
  const deleteTask = useDeleteTask();
  const convertToGoal = useConvertTaskToGoal();

  const [deleteTarget, setDeleteTarget] = React.useState<TaskDTO | null>(null);
  const items = data?.data ?? [];

  const handlePromoteToTodo = async (task: TaskDTO) => {
    try {
      await updateTask.mutateAsync({
        id: task.id,
        data: { status: 'todo' },
      });
      toast.success(`"${task.title}" dipindahkan ke daftar Tasks.`);
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal memindahkan item Inbox.');
      }
    }
  };

  const handleConvertToGoal = async (task: TaskDTO) => {
    try {
      const res = await convertToGoal.mutateAsync({ taskId: task.id });
      toast.success(`"${task.title}" diubah menjadi Goal.`, {
        action: (
          <button
            type="button"
            onClick={() => {
              onOpenChange(false);
              navigate(`/goals/${res.goal_id}`);
            }}
            className="rounded-md bg-burgundy px-2.5 py-1 text-xs font-medium text-[#FFFDF9]"
          >
            Buka Goal
          </button>
        ),
      });
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal mengonversi item Inbox menjadi Goal.');
      }
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await deleteTask.mutateAsync(deleteTarget.id);
      toast.success('Item Inbox dihapus.');
      setDeleteTarget(null);
    } catch {
      toast.error('Gagal menghapus item Inbox.');
    }
  };

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent side="right" className="flex flex-col p-0">
          <div className="border-b border-subtle p-6 pb-4">
            <SheetHeader>
              <SheetTitle className="flex items-center gap-2">
                <Inbox className="h-5 w-5 text-burgundy" strokeWidth={1.75} />
                <span>My Inbox</span>
                <span className="rounded-md bg-burgundy/10 px-2 py-0.5 font-mono text-xs tabular-nums text-burgundy">
                  {items.length}
                </span>
              </SheetTitle>
              <SheetDescription>
                Tampung ide dan catatan mentah terlebih dahulu, lalu rapikan menjadi Tugas saat
                Anda siap.
              </SheetDescription>
            </SheetHeader>
          </div>

          <div className="flex-1 space-y-3 overflow-y-auto p-6">
            {isLoading ? (
              <div className="space-y-3">
                <Skeleton className="h-20 w-full" />
                <Skeleton className="h-20 w-full" />
              </div>
            ) : items.length === 0 ? (
              <div className="rounded-lg border border-dashed border-subtle bg-canvas p-6 text-center">
                <Inbox className="mx-auto h-7 w-7 text-ink-secondary/60" strokeWidth={1.5} />
                <p className="mt-3 text-sm font-medium text-ink">Inbox Anda bersih</p>
                <p className="mt-1 text-xs leading-relaxed text-ink-secondary">
                  Ada ide atau tugas mendadak? Tangkap cepat di sini agar pikiran tetap tenang.
                </p>
                <Button
                  type="button"
                  size="sm"
                  className="mt-4"
                  onClick={() => {
                    onOpenChange(false);
                    onOpenQuickAddInbox();
                  }}
                >
                  <Plus className="h-4 w-4" strokeWidth={1.75} />
                  <span>Tangkap Ide Baru</span>
                </Button>
              </div>
            ) : (
              items.map((item) => (
                <div
                  key={item.id}
                  className="space-y-3 rounded-lg border border-subtle bg-surface p-4"
                >
                  <div className="space-y-1">
                    <Link
                      to={`/tasks/${item.id}`}
                      onClick={() => onOpenChange(false)}
                      className="block text-sm font-semibold text-ink hover:text-burgundy hover:underline"
                    >
                      {item.title}
                    </Link>
                    {item.category_name && (
                      <span className="inline-flex items-center gap-1.5 text-xs text-ink-secondary">
                        <span
                          className="h-2 w-2 rounded-full"
                          style={{ backgroundColor: item.category_color_hex ?? '#A9824C' }}
                        />
                        {item.category_name}
                      </span>
                    )}
                    <p className="font-mono text-[11px] tabular-nums text-ink-secondary">
                      Dicatat {new Date(item.created_at).toLocaleDateString('id-ID')}
                    </p>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2 border-t border-subtle pt-3">
                    <div className="flex flex-wrap gap-2">
                      <Button
                        type="button"
                        size="sm"
                        disabled={updateTask.isPending}
                        onClick={() => void handlePromoteToTodo(item)}
                      >
                        <ArrowRight className="h-3.5 w-3.5" strokeWidth={1.75} />
                        <span>Jadikan Tugas</span>
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={convertToGoal.isPending}
                        onClick={() => void handleConvertToGoal(item)}
                      >
                        <Target className="h-3.5 w-3.5" strokeWidth={1.75} />
                        <span>Jadikan Goal</span>
                      </Button>
                      <Button asChild variant="outline" size="sm">
                        <Link to={`/tasks/${item.id}`} onClick={() => onOpenChange(false)}>
                          Detail
                        </Link>
                      </Button>
                    </div>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-ink-secondary hover:text-danger"
                      aria-label="Hapus item inbox"
                      onClick={() => setDeleteTarget(item)}
                    >
                      <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                    </Button>
                  </div>
                </div>
              ))
            )}
          </div>

          <div className="border-t border-subtle bg-surface px-6 py-4">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2 text-xs text-ink-secondary">
                <Target className="h-3.5 w-3.5 text-gold" strokeWidth={1.75} />
                <span>Promosikan ke Tugas atau ubah menjadi Goal</span>
              </div>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => {
                  onOpenChange(false);
                  onOpenQuickAddInbox();
                }}
              >
                <Plus className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Catat Cepat</span>
              </Button>
            </div>
          </div>
        </SheetContent>
      </Sheet>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(v) => {
          if (!v) setDeleteTarget(null);
        }}
        title="Hapus Item Inbox"
        description={`Apakah Anda yakin ingin menghapus "${deleteTarget?.title ?? ''}" dari Inbox?`}
        confirmLabel="Ya, Hapus"
        destructive
        loading={deleteTask.isPending}
        onConfirm={handleConfirmDelete}
      />
    </>
  );
}
