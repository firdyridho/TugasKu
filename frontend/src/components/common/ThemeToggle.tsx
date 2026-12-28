import { Monitor, Moon, Sun } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useTheme, type ThemeMode } from './ThemeProvider';

interface ThemeToggleProps {
  onSelectMode?: (mode: ThemeMode) => void;
}

export function ThemeToggle({ onSelectMode }: ThemeToggleProps) {
  const { theme, resolvedTheme, setTheme } = useTheme();

  const handleSelect = (mode: ThemeMode) => {
    setTheme(mode);
    onSelectMode?.(mode);
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          aria-label="Ubah tema tampilan"
          className="h-9 w-9"
        >
          {resolvedTheme === 'dark' ? (
            <Moon className="h-4 w-4" strokeWidth={1.75} />
          ) : (
            <Sun className="h-4 w-4" strokeWidth={1.75} />
          )}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem
          onClick={() => handleSelect('light')}
          className={theme === 'light' ? 'font-semibold text-burgundy' : ''}
        >
          <Sun className="h-4 w-4" strokeWidth={1.75} />
          <span>Terang (Light)</span>
        </DropdownMenuItem>
        <DropdownMenuItem
          onClick={() => handleSelect('dark')}
          className={theme === 'dark' ? 'font-semibold text-burgundy' : ''}
        >
          <Moon className="h-4 w-4" strokeWidth={1.75} />
          <span>Gelap (Dark)</span>
        </DropdownMenuItem>
        <DropdownMenuItem
          onClick={() => handleSelect('system')}
          className={theme === 'system' ? 'font-semibold text-burgundy' : ''}
        >
          <Monitor className="h-4 w-4" strokeWidth={1.75} />
          <span>Ikuti Sistem</span>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
