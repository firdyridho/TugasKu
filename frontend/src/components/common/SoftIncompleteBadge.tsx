import { AlertCircle } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

interface SoftIncompleteBadgeProps {
  show: boolean;
  label?: string;
  className?: string;
}

/**
 * Global UX Rule (PRD 3.4):
 * Soft Incomplete Badge (accent-gold) hanya muncul saat metadata inti belum lengkap,
 * bukan karena kolom notes kosong.
 */
export function SoftIncompleteBadge({
  show,
  label = 'Lengkapi detail',
  className,
}: SoftIncompleteBadgeProps) {
  if (!show) return null;

  return (
    <Badge variant="gold" className={cn('gap-1 font-medium', className)}>
      <AlertCircle className="h-3 w-3" strokeWidth={1.75} />
      <span>{label}</span>
    </Badge>
  );
}
