import { Link } from 'react-router-dom';
import { cn } from '@/lib/utils';

interface BrandLogoProps {
  to?: string;
  className?: string;
  sizeClass?: string;
}

export function BrandLogo({ to = '/', className, sizeClass = 'text-2xl' }: BrandLogoProps) {
  return (
    <Link
      to={to}
      className={cn(
        'inline-flex items-baseline font-display tracking-tight text-ink select-none',
        sizeClass,
        className,
      )}
    >
      <span>Pleriva</span>
      <span className="italic text-burgundy">.</span>
    </Link>
  );
}
