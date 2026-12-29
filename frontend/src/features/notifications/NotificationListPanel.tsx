import { Bell, Calendar, CheckCheck, CheckSquare, GraduationCap, Trash2, Users } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import {
  type NotificationDTO,
  type NotificationSourceType,
  useDeleteNotification,
  useMarkAllNotificationsRead,
  useMarkNotificationRead,
  useNotifications,
  useUnreadNotificationCount,
} from '@/lib/api/notifications';
import { cn } from '@/lib/utils';

interface NotificationListPanelProps {
  onNavigate?: () => void;
  compact?: boolean;
}

const SOURCE_META: Record<
  NotificationSourceType,
  { label: string; icon: typeof Bell }
> = {
  task: { label: 'Tugas', icon: CheckSquare },
  exam: { label: 'Ujian', icon: GraduationCap },
  org_agenda: { label: 'Organisasi', icon: Users },
  personal_event: { label: 'Kalender', icon: Calendar },
  system: { label: 'Sistem', icon: Bell },
};

function formatNotifTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return d.toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function NotificationListPanel({
  onNavigate,
  compact = false,
}: NotificationListPanelProps) {
  const navigate = useNavigate();
  const { data: unreadData } = useUnreadNotificationCount();
  const { data, isLoading } = useNotifications({ page: 1, per_page: 25 });
  const markRead = useMarkNotificationRead();
  const markAllRead = useMarkAllNotificationsRead();
  const deleteNotification = useDeleteNotification();

  const items = data?.items ?? [];
  const unreadCount = unreadData?.unread_count ?? 0;

  const handleOpenItem = async (item: NotificationDTO) => {
    if (!item.is_read) {
      try {
        await markRead.mutateAsync(item.id);
      } catch {
        // Ignore silent read failure when navigating
      }
    }
    if (item.action_url) {
      onNavigate?.();
      navigate(item.action_url);
    }
  };

  const handleMarkAll = async () => {
    try {
      await markAllRead.mutateAsync();
      toast.success('Semua notifikasi ditandai sudah dibaca.');
    } catch {
      toast.error('Gagal menandai seluruh notifikasi.');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteNotification.mutateAsync(id);
    } catch {
      toast.error('Gagal menghapus notifikasi.');
    }
  };

  return (
    <div className="flex flex-col">
      <div className="flex items-center justify-between gap-2 border-b border-subtle pb-2.5">
        <div className="flex items-center gap-2">
          <span className="text-xs font-semibold text-ink">
            Notifikasi In-App
          </span>
          {unreadCount > 0 && (
            <Badge variant="gold" className="px-1.5 py-0 font-mono text-[11px] tabular-nums">
              {unreadCount} baru
            </Badge>
          )}
        </div>
        {unreadCount > 0 && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-7 gap-1 px-2 text-xs text-burgundy hover:bg-burgundy/10 hover:text-burgundy"
            disabled={markAllRead.isPending}
            onClick={() => void handleMarkAll()}
          >
            <CheckCheck className="h-3.5 w-3.5" strokeWidth={1.75} />
            <span>Tandai semua</span>
          </Button>
        )}
      </div>

      <div className={cn('space-y-2 pt-3', compact ? 'max-h-[360px] overflow-y-auto pr-1' : '')}>
        {isLoading ? (
          <>
            <Skeleton className="h-16 w-full rounded-lg" />
            <Skeleton className="h-16 w-full rounded-lg" />
          </>
        ) : items.length === 0 ? (
          <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-subtle bg-canvas/50 px-4 py-10 text-center">
            <Bell className="h-6 w-6 text-ink-secondary/60" strokeWidth={1.5} />
            <p className="mt-2 text-sm font-medium text-ink">Belum ada notifikasi</p>
            <p className="mt-1 text-xs leading-relaxed text-ink-secondary">
              Pengingat tugas, ujian, agenda organisasi, dan acara kalender akan muncul di sini sesuai waktunya.
            </p>
          </div>
        ) : (
          items.map((item) => {
            const meta = SOURCE_META[item.source_type] ?? SOURCE_META.system;
            const Icon = meta.icon;
            return (
              <div
                key={item.id}
                className={cn(
                  'group relative rounded-xl border p-3 transition-colors',
                  item.is_read
                    ? 'border-subtle bg-surface'
                    : 'border-burgundy/30 bg-burgundy/[0.04]',
                )}
              >
                <div className="flex items-start justify-between gap-2">
                  <button
                    type="button"
                    onClick={() => void handleOpenItem(item)}
                    className="flex min-w-0 flex-1 items-start gap-2.5 text-left"
                  >
                    <div
                      className={cn(
                        'mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border',
                        item.is_read
                          ? 'border-subtle bg-canvas text-ink-secondary'
                          : 'border-burgundy/25 bg-burgundy/10 text-burgundy',
                      )}
                    >
                      <Icon className="h-3.5 w-3.5" strokeWidth={1.75} />
                    </div>
                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex items-center gap-1.5">
                        <span className="truncate text-xs font-semibold text-ink">
                          {item.title}
                        </span>
                        {!item.is_read && (
                          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-burgundy" />
                        )}
                      </div>
                      <p className="line-clamp-2 text-xs leading-relaxed text-ink-secondary">
                        {item.body}
                      </p>
                      <div className="flex items-center gap-2 text-[11px] text-ink-secondary">
                        <span>{meta.label}</span>
                        <span>•</span>
                        <span className="font-mono tabular-nums">
                          {formatNotifTime(item.created_at)}
                        </span>
                      </div>
                    </div>
                  </button>

                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    className="h-7 w-7 shrink-0 text-ink-secondary opacity-80 hover:text-danger"
                    aria-label="Hapus notifikasi"
                    onClick={() => void handleDelete(item.id)}
                  >
                    <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} />
                  </Button>
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
