import * as React from 'react';
import { Link } from 'react-router-dom';
import { Menu, X } from 'lucide-react';
import { BrandLogo } from '@/components/common/BrandLogo';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { Button } from '@/components/ui/button';
import { useAuthMe } from '@/lib/api/auth';

interface PublicLayoutProps {
  children: React.ReactNode;
}

export function PublicLayout({ children }: PublicLayoutProps) {
  const { data } = useAuthMe();
  const isLoggedIn = Boolean(data?.user);
  const [drawerOpen, setDrawerOpen] = React.useState(false);

  return (
    <div className="flex min-h-svh flex-col bg-canvas text-ink">
      {/* Clean editorial header — no glassmorphism bar clutter */}
      <header className="bg-surface">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 md:px-8">
          <div className="flex items-center gap-6">
            <BrandLogo to="/" sizeClass="text-2xl" />
            <nav aria-label="Navigasi publik" className="hidden items-center gap-6 md:flex">
              <a
                href="/#fitur"
                className="text-sm font-medium text-ink-secondary transition-colors hover:text-ink"
              >
                Fitur
              </a>
              <Link
                to="/status"
                className="text-sm font-medium text-ink-secondary transition-colors hover:text-ink"
              >
                Status
              </Link>
              <Link
                to="/changelog"
                className="text-sm font-medium text-ink-secondary transition-colors hover:text-ink"
              >
                Catatan Rilis
              </Link>
              <Link
                to="/privacy"
                className="text-sm font-medium text-ink-secondary transition-colors hover:text-ink"
              >
                Privasi
              </Link>
            </nav>
          </div>

          <div className="flex items-center gap-2">
            <ThemeToggle />
            <div className="hidden items-center gap-2 md:flex">
              {isLoggedIn ? (
                <Button asChild size="sm">
                  <Link to="/dashboard">Buka Dashboard</Link>
                </Button>
              ) : (
                <>
                  <Button asChild variant="ghost" size="sm">
                    <Link to="/auth">Masuk</Link>
                  </Button>
                  <Button asChild size="sm">
                    <Link to="/auth?mode=register">Mulai Gratis</Link>
                  </Button>
                </>
              )}
            </div>

            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="md:hidden"
              onClick={() => setDrawerOpen(true)}
              aria-label="Buka menu navigasi"
            >
              <Menu className="h-5 w-5" strokeWidth={1.75} />
            </Button>
          </div>
        </div>
      </header>

      {/* Mobile Navigation Drawer */}
      {drawerOpen && (
        <div className="fixed inset-0 z-50 md:hidden" role="dialog" aria-modal="true">
          <div
            className="fixed inset-0 bg-ink/40"
            onClick={() => setDrawerOpen(false)}
            aria-hidden="true"
          />
          <div className="fixed bottom-0 right-0 top-0 flex w-72 max-w-[85vw] flex-col justify-between bg-surface p-6">
            <div className="space-y-6">
              <div className="flex items-center justify-between">
                <BrandLogo to="/" sizeClass="text-2xl" />
                <button
                  type="button"
                  onClick={() => setDrawerOpen(false)}
                  aria-label="Tutup menu"
                  className="rounded-md p-1.5 text-ink-secondary hover:bg-canvas hover:text-ink"
                >
                  <X className="h-5 w-5" strokeWidth={1.75} />
                </button>
              </div>
              <nav className="flex flex-col space-y-2">
                <a
                  href="/#fitur"
                  onClick={() => setDrawerOpen(false)}
                  className="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-canvas"
                >
                  Fitur Utama
                </a>
                <Link
                  to="/status"
                  onClick={() => setDrawerOpen(false)}
                  className="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-canvas"
                >
                  Status Sistem
                </Link>
                <Link
                  to="/changelog"
                  onClick={() => setDrawerOpen(false)}
                  className="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-canvas"
                >
                  Catatan Rilis
                </Link>
                <Link
                  to="/privacy"
                  onClick={() => setDrawerOpen(false)}
                  className="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-canvas"
                >
                  Kebijakan Privasi
                </Link>
              </nav>
            </div>

            <div className="space-y-2 pt-4">
              {isLoggedIn ? (
                <Button asChild className="w-full">
                  <Link to="/dashboard" onClick={() => setDrawerOpen(false)}>
                    Buka Dashboard
                  </Link>
                </Button>
              ) : (
                <>
                  <Button asChild variant="outline" className="w-full">
                    <Link to="/auth" onClick={() => setDrawerOpen(false)}>
                      Masuk
                    </Link>
                  </Button>
                  <Button asChild className="w-full">
                    <Link to="/auth?mode=register" onClick={() => setDrawerOpen(false)}>
                      Daftar Akun Baru
                    </Link>
                  </Button>
                </>
              )}
            </div>
          </div>
        </div>
      )}

      <main className="flex-1">{children}</main>

      {/* Editorial Footer */}
      <footer className="bg-surface">
        <div className="mx-auto max-w-6xl px-4 py-12 md:px-8">
          <div className="grid gap-10 md:grid-cols-[1.5fr_1fr_1fr]">
            <div className="space-y-3">
              <BrandLogo to="/" sizeClass="text-3xl" />
              <p className="max-w-sm text-sm leading-relaxed text-ink-secondary">
                Organize Today, Build Your Tomorrow. Ruang kerja tenang bagi mahasiswa untuk
                mengelola perkuliahan, organisasi, kebiasaan, dan target hidup.
              </p>
            </div>

            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-ink">Platform</h3>
              <ul className="space-y-2 text-sm text-ink-secondary">
                <li>
                  <a href="/#fitur" className="hover:text-ink">
                    Kemampuan Utama
                  </a>
                </li>
                <li>
                  <Link to="/auth" className="hover:text-ink">
                    Masuk atau Daftar
                  </Link>
                </li>
                <li>
                  <Link to="/status" className="hover:text-ink">
                    Status Sistem
                  </Link>
                </li>
              </ul>
            </div>

            <div className="space-y-3">
              <h3 className="text-sm font-semibold text-ink">Transparansi</h3>
              <ul className="space-y-2 text-sm text-ink-secondary">
                <li>
                  <Link to="/changelog" className="hover:text-ink">
                    Catatan Rilis
                  </Link>
                </li>
                <li>
                  <Link to="/privacy" className="hover:text-ink">
                    Kebijakan Privasi
                  </Link>
                </li>
              </ul>
            </div>
          </div>

          <div className="mt-10 flex flex-col items-start justify-between gap-2 pt-6 text-[13px] text-ink-secondary sm:flex-row sm:items-center">
            <span>&copy; 2026 Pleriva. Seluruh hak cipta dilindungi.</span>
            <span>Bebas iklan, fokus pada proses belajar Anda.</span>
          </div>
        </div>
      </footer>
    </div>
  );
}
