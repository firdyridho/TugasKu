import { useEffect, useRef, useState } from 'react';
import { Bell, Settings } from 'lucide-react';
import { Link } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { useUnreadNotificationCount } from '@/lib/api/notifications';
import { NotificationListPanel } from './NotificationListPanel';

export function NotificationBellPopover() {
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const { data: unreadData } = useUnreadNotificationCount();
  const unreadCount = unreadData?.unread_count ?? 0;

  useEffect(() => {
    if (!open) return;
    const handlePointerDown = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [open]);

  return (
    <div ref={containerRef} className="relative hidden md:block">
      <Button
        type="button"
        variant="ghost"
        size="icon"
        className="relative h-9 w-9 text-ink-secondary hover:text-ink"
        aria-label={`Notifikasi (${unreadCount} belum dibaca)`}
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <Bell className="h-4 w-4" strokeWidth={1.75} />
        {unreadCount > 0 && (
          <span className="absolute -right-0.5 -top-0.5 inline-flex min-w-[18px] items-center justify-center rounded-full bg-burgundy px-1 py-0.5 font-mono text-[10px] font-semibold tabular-nums leading-none text-[#FFFDF9]">
            {unreadCount > 99 ? '99+' : unreadCount}
          </span>
        )}
      </Button>

      {open && (
        <div
          role="dialog"
          aria-label="Panel notifikasi"
          className="absolute right-0 top-11 z-40 w-[360px] rounded-xl border border-subtle bg-surface p-3.5 shadow-xl"
        >
          <NotificationListPanel compact onNavigate={() => setOpen(false)} />
          <div className="mt-3 flex justify-end border-t border-subtle pt-2.5">
            <Button
              asChild
              variant="ghost"
              size="sm"
              className="h-7 gap-1.5 text-xs text-ink-secondary hover:text-ink"
              onClick={() => setOpen(false)}
            >
              <Link to="/settings?tab=notifications">
                <Settings className="h-3.5 w-3.5" strokeWidth={1.75} />
                <span>Atur Preferensi Pengingat</span>
              </Link>
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
