import { FileUp, Loader2, X } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { formatBytes } from '@/lib/api/uploads';

interface UploadProgressModalProps {
  open: boolean;
  fileName: string;
  fileSize?: number;
  progress: number;
  onCancel?: () => void;
}

export function UploadProgressModal({
  open,
  fileName,
  fileSize,
  progress,
  onCancel,
}: UploadProgressModalProps) {
  const clamped = Math.max(0, Math.min(100, Math.round(progress)));
  const isFinalizing = clamped >= 100;

  return (
    <Dialog open={open} onOpenChange={() => {}}>
      <DialogContent
        className="sm:max-w-md"
        onPointerDownOutside={(e) => e.preventDefault()}
        onEscapeKeyDown={(e) => e.preventDefault()}
      >
        <DialogHeader>
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-subtle bg-elevated text-burgundy">
              {isFinalizing ? (
                <Loader2 className="h-4 w-4 animate-spin" strokeWidth={1.75} />
              ) : (
                <FileUp className="h-4 w-4" strokeWidth={1.75} />
              )}
            </div>
            <div>
              <DialogTitle className="font-display text-xl font-normal">
                Mengunggah Berkas
              </DialogTitle>
              <DialogDescription className="text-xs">
                {isFinalizing
                  ? 'Memvalidasi tipe berkas & menyimpan ke penyimpanan privat...'
                  : 'Jangan tutup jendela hingga unggahan selesai.'}
              </DialogDescription>
            </div>
          </div>
        </DialogHeader>

        <div className="space-y-3 py-2">
          <div className="flex items-center justify-between gap-3 rounded-lg border border-subtle bg-elevated px-3 py-2.5">
            <span className="truncate text-sm font-medium text-ink">{fileName || 'Berkas'}</span>
            {fileSize !== undefined && fileSize > 0 && (
              <span className="shrink-0 font-mono text-xs text-ink-secondary tabular-nums">
                {formatBytes(fileSize)}
              </span>
            )}
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center justify-between text-xs text-ink-secondary">
              <span>{isFinalizing ? 'Memproses di server...' : 'Mengirim data'}</span>
              <span className="font-mono font-medium text-ink tabular-nums">{clamped}%</span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-subtle/70">
              <div
                className="h-full rounded-full bg-burgundy transition-all duration-150 ease-out"
                style={{ width: `${clamped}%` }}
              />
            </div>
          </div>
        </div>

        {onCancel && !isFinalizing && (
          <DialogFooter>
            <Button type="button" variant="outline" size="sm" onClick={onCancel} className="gap-1.5">
              <X className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Batalkan Unggahan</span>
            </Button>
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}
