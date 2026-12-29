import * as React from 'react';
import {
  BookOpen,
  Bot,
  Calendar,
  Compass,
  LayoutDashboard,
  Plus,
  X,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

export interface TourStep {
  id: string;
  targetSelector?: string;
  title: string;
  description: string;
  icon: typeof LayoutDashboard;
}

const TOUR_STEPS: TourStep[] = [
  {
    id: 'dashboard',
    targetSelector: '[data-tour="nav-dashboard"]',
    title: 'Dashboard Ringkas & Navigasi',
    description:
      'Pantau ritme penyelesaian tugas & kebiasaan 7 hari terakhir, distribusi kategori aktif, jadwal hari ini, serta 5 tenggat terdekat dalam satu layar tenang.',
    icon: LayoutDashboard,
  },
  {
    id: 'quick-add',
    targetSelector: '[data-tour="quick-add"]',
    title: 'Catat Cepat (+) & My Inbox',
    description:
      'Tangkap ide atau tugas mendadak dalam hitungan detik dari tombol + di header atas. Item masuk ke Inbox dan dapat dipromosikan menjadi Tugas atau Goal kapan saja.',
    icon: Plus,
  },
  {
    id: 'academic-org',
    targetSelector: '[data-tour="nav-courses"]',
    title: 'Ruang Kuliah & Organisasi',
    description:
      'Kelola jadwal mata kuliah 7 hari, paket UTS/UAS, bank soal & kunci jawaban, notulensi rapat organisasi, serta lampiran berkas hingga 25 MB.',
    icon: BookOpen,
  },
  {
    id: 'planner',
    targetSelector: '[data-tour="nav-planner"]',
    title: 'Planner: Tasks, Habits, Goals & Bulanan',
    description:
      'Atur sesi kerja, kebiasaan biner/terukur dengan Rest Day, hierarki goal 2 tingkat, rutinitas mingguan, hingga rencana bulanan dengan Carry Forward eksplisit.',
    icon: Compass,
  },
  {
    id: 'calendar',
    targetSelector: '[data-tour="nav-calendar"]',
    title: 'Kalender Pleriva & Detail Harian',
    description:
      'Gabungkan 7 sumber jadwal dalam tampilan Hari, Minggu, atau Bulan lengkap dengan filter multi-modul serta halaman detail harian penuh tanpa kehilangan konteks.',
    icon: Calendar,
  },
  {
    id: 'ai-export',
    targetSelector: '[data-tour="pleriva-ai"]',
    title: 'Pleriva AI & Ekspor CSV',
    description:
      'Gunakan tombol Pleriva AI di kanan bawah untuk menyusun prioritas berdasarkan data studimu, atau unduh salinan data kapan saja melalui halaman Ekspor CSV.',
    icon: Bot,
  },
];

interface SpotlightTourContextValue {
  openTour: () => void;
  closeTour: () => void;
}

const SpotlightTourContext = React.createContext<SpotlightTourContextValue | null>(null);

export function useSpotlightTour() {
  const ctx = React.useContext(SpotlightTourContext);
  if (!ctx) {
    throw new Error('useSpotlightTour must be used inside SpotlightTourProvider');
  }
  return ctx;
}

export function SpotlightTourProvider({ children }: { children: React.ReactNode }) {
  const [open, setOpen] = React.useState(false);
  const [stepIndex, setStepIndex] = React.useState(0);
  const [highlightRect, setHighlightRect] = React.useState<{
    top: number;
    left: number;
    width: number;
    height: number;
  } | null>(null);

  const openTour = React.useCallback(() => {
    setStepIndex(0);
    setOpen(true);
  }, []);

  const closeTour = React.useCallback(() => {
    setOpen(false);
    setHighlightRect(null);
  }, []);

  const currentStep = TOUR_STEPS[stepIndex] ?? TOUR_STEPS[0]!;

  React.useEffect(() => {
    if (!open) {
      setHighlightRect(null);
      return;
    }

    const updateHighlight = () => {
      if (!currentStep.targetSelector) {
        setHighlightRect(null);
        return;
      }
      const el = document.querySelector<HTMLElement>(currentStep.targetSelector);
      if (!el) {
        setHighlightRect(null);
        return;
      }
      const rect = el.getBoundingClientRect();
      if (rect.width === 0 && rect.height === 0) {
        setHighlightRect(null);
        return;
      }
      setHighlightRect({
        top: Math.max(4, rect.top - 4),
        left: Math.max(4, rect.left - 4),
        width: rect.width + 8,
        height: rect.height + 8,
      });
    };

    updateHighlight();
    window.addEventListener('resize', updateHighlight);
    return () => window.removeEventListener('resize', updateHighlight);
  }, [open, currentStep]);

  const Icon = currentStep.icon;
  const isFirst = stepIndex === 0;
  const isLast = stepIndex === TOUR_STEPS.length - 1;

  return (
    <SpotlightTourContext.Provider value={{ openTour, closeTour }}>
      {children}

      {open && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center p-4"
          role="dialog"
          aria-modal="true"
          aria-label="Panduan Penggunaan Pleriva"
        >
          {/* Backdrop */}
          <div
            className="fixed inset-0 bg-ink/50 backdrop-blur-[2px] transition-opacity duration-200"
            onClick={closeTour}
            aria-hidden="true"
          />

          {/* Spotlight Ring on active element if visible on screen */}
          {highlightRect && (
            <div
              className="pointer-events-none fixed z-50 rounded-lg border-2 border-gold ring-4 ring-gold/25 transition-all duration-300"
              style={{
                top: `${highlightRect.top}px`,
                left: `${highlightRect.left}px`,
                width: `${highlightRect.width}px`,
                height: `${highlightRect.height}px`,
              }}
            />
          )}

          {/* Tour Modal Card */}
          <div
            className={cn(
              'relative z-[51] w-full max-w-md rounded-xl border border-subtle bg-elevated p-6 shadow-2xl',
              'animate-in fade-in-0 zoom-in-95 duration-200',
            )}
          >
            <button
              type="button"
              onClick={closeTour}
              aria-label="Tutup panduan"
              className="absolute right-4 top-4 rounded-md p-1.5 text-ink-secondary transition-colors hover:bg-canvas hover:text-ink"
            >
              <X className="h-4 w-4" strokeWidth={1.75} />
            </button>

            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-burgundy text-[#FFFDF9]">
                <Icon className="h-5 w-5" strokeWidth={1.75} />
              </div>
              <div>
                <p className="font-mono text-xs font-medium tabular-nums text-gold">
                  Langkah {stepIndex + 1} dari {TOUR_STEPS.length}
                </p>
                <h2 className="font-display text-2xl text-ink">{currentStep.title}</h2>
              </div>
            </div>

            <p className="mt-4 text-sm leading-relaxed text-ink-secondary">
              {currentStep.description}
            </p>

            {/* Step Dots */}
            <div className="mt-5 flex items-center gap-1.5">
              {TOUR_STEPS.map((st, idx) => (
                <button
                  key={st.id}
                  type="button"
                  onClick={() => setStepIndex(idx)}
                  aria-label={`Langkah ${idx + 1}`}
                  className={cn(
                    'h-1.5 rounded-full transition-all duration-200',
                    idx === stepIndex ? 'w-6 bg-burgundy' : 'w-2 bg-subtle hover:bg-ink-secondary/40',
                  )}
                />
              ))}
            </div>

            <div className="mt-6 flex items-center justify-between gap-2 border-t border-subtle pt-4">
              <Button type="button" variant="ghost" size="sm" onClick={closeTour}>
                Lewati
              </Button>

              <div className="flex items-center gap-2">
                {!isFirst && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => setStepIndex((i) => Math.max(0, i - 1))}
                  >
                    Kembali
                  </Button>
                )}
                <Button
                  type="button"
                  size="sm"
                  onClick={() => {
                    if (isLast) {
                      closeTour();
                    } else {
                      setStepIndex((i) => Math.min(TOUR_STEPS.length - 1, i + 1));
                    }
                  }}
                >
                  {isLast ? 'Selesai' : 'Lanjut'}
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </SpotlightTourContext.Provider>
  );
}
