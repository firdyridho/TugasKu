import * as React from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { ArrowLeft, ArrowRight, Eye, EyeOff, Sparkles } from 'lucide-react';
import { toast } from 'sonner';
import { BrandLogo } from '@/components/common/BrandLogo';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useDemoLogin, useLogin, useRegister } from '@/lib/api/auth';
import { ApiError } from '@/lib/api/client';

const loginSchema = z.object({
  email: z.string().trim().email('Format alamat email tidak valid.'),
  password: z.string().min(1, 'Kata sandi wajib diisi.'),
  remember_me: z.boolean(),
});

const registerSchema = z
  .object({
    full_name: z.string().trim().min(1, 'Nama lengkap wajib diisi.'),
    email: z.string().trim().email('Format alamat email tidak valid.'),
    password: z.string().min(8, 'Kata sandi minimal 8 karakter.'),
    confirm_password: z.string().min(1, 'Konfirmasi kata sandi wajib diisi.'),
    remember_me: z.boolean(),
  })
  .refine((data) => data.password === data.confirm_password, {
    message: 'Konfirmasi kata sandi tidak cocok.',
    path: ['confirm_password'],
  });

type LoginFormValues = z.infer<typeof loginSchema>;
type RegisterFormValues = z.infer<typeof registerSchema>;

function getPasswordStrength(value: string): { score: number; label: string } {
  if (!value) return { score: 0, label: '' };
  let score = 0;
  if (value.length >= 8) score += 1;
  if (/[A-Z]/.test(value)) score += 1;
  if (/[0-9]/.test(value)) score += 1;
  if (/[^A-Za-z0-9]/.test(value)) score += 1;
  const labels = ['', 'Lemah', 'Sedang', 'Kuat', 'Sangat Kuat'];
  return { score, label: labels[score] ?? 'Lemah' };
}

export function AuthPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const isRegister = searchParams.get('mode') === 'register';
  const navigate = useNavigate();

  const loginMutation = useLogin();
  const demoLoginMutation = useDemoLogin();
  const registerMutation = useRegister();

  const [showLoginPw, setShowLoginPw] = React.useState(false);
  const [showRegPw, setShowRegPw] = React.useState(false);
  const [showRegConfirm, setShowRegConfirm] = React.useState(false);

  const loginForm = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '', remember_me: true },
  });

  const registerForm = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      full_name: '',
      email: '',
      password: '',
      confirm_password: '',
      remember_me: true,
    },
  });

  const regPasswordValue = registerForm.watch('password') ?? '';
  const strength = getPasswordStrength(regPasswordValue);

  const setMode = (mode: 'login' | 'register') => {
    setSearchParams({ mode }, { replace: true });
  };

  const onLoginSubmit = async (values: LoginFormValues) => {
    try {
      const res = await loginMutation.mutateAsync(values);
      toast.success(`Selamat datang kembali, ${res.user.full_name}.`);
      navigate('/dashboard', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal terhubung ke server.');
      }
    }
  };

  const onDemoLogin = async () => {
    try {
      const res = await demoLoginMutation.mutateAsync();
      toast.success(`Masuk ke akun demo (${res.user.full_name}).`);
      navigate('/dashboard', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message);
      } else {
        toast.error('Gagal terhubung ke server untuk akun demo.');
      }
    }
  };

  const onRegisterSubmit = async (values: RegisterFormValues) => {
    try {
      await registerMutation.mutateAsync({
        full_name: values.full_name,
        email: values.email,
        password: values.password,
        remember_me: values.remember_me,
      });
      toast.success('Akun berhasil dibuat. Selamat datang di Pleriva.');
      navigate('/dashboard', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        err.details.forEach((d) => {
          if (d.field === 'full_name' || d.field === 'email' || d.field === 'password') {
            registerForm.setError(d.field, { message: d.message });
          }
        });
        toast.error(err.message);
      } else {
        toast.error('Gagal mendaftarkan akun.');
      }
    }
  };

  return (
    <div className="flex min-h-screen flex-col bg-canvas text-ink">
      <div className="mx-auto flex w-full max-w-5xl items-center justify-between px-4 py-5 md:px-8">
        <Link
          to="/"
          className="inline-flex items-center gap-2 text-sm font-medium text-ink-secondary transition-colors hover:text-ink"
        >
          <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
          <span>Kembali ke Beranda</span>
        </Link>
        <ThemeToggle />
      </div>

      <div className="mx-auto flex w-full max-w-5xl flex-1 items-center justify-center px-4 pb-12 pt-2 md:px-8">
        <div className="relative w-full overflow-hidden rounded-xl border border-subtle bg-surface shadow-sm md:grid md:min-h-[600px] md:grid-cols-2">
          {/* Mobile Tab Switcher */}
          <div className="grid grid-cols-2 border-b border-subtle bg-canvas p-1.5 md:hidden">
            <button
              type="button"
              onClick={() => setMode('login')}
              className={`rounded-md py-2.5 text-sm font-semibold transition-colors ${
                !isRegister ? 'bg-surface text-ink shadow-sm' : 'text-ink-secondary'
              }`}
            >
              Masuk
            </button>
            <button
              type="button"
              onClick={() => setMode('register')}
              className={`rounded-md py-2.5 text-sm font-semibold transition-colors ${
                isRegister ? 'bg-surface text-ink shadow-sm' : 'text-ink-secondary'
              }`}
            >
              Daftar
            </button>
          </div>

          {/* Left Column: Register Form */}
          <div
            className={`flex flex-col justify-center p-6 sm:p-10 ${
              isRegister ? 'block' : 'hidden md:flex'
            }`}
          >
            <div className="mb-6">
              <BrandLogo to="/" sizeClass="text-2xl" />
              <h1 className="mt-4 font-display text-3xl text-ink">Buat Akun Baru</h1>
              <p className="mt-1.5 text-sm text-ink-secondary">
                Satukan jadwal kuliah, organisasi, kebiasaan, dan target dalam satu ruang tenang.
              </p>
            </div>

            <form
              onSubmit={registerForm.handleSubmit(onRegisterSubmit)}
              className="space-y-4"
              noValidate
            >
              <div className="space-y-1.5">
                <Label htmlFor="reg_full_name">Nama Lengkap</Label>
                <Input
                  id="reg_full_name"
                  placeholder="Contoh: Firdy Ridho"
                  autoComplete="name"
                  {...registerForm.register('full_name')}
                />
                {registerForm.formState.errors.full_name && (
                  <p className="text-xs text-danger">
                    {registerForm.formState.errors.full_name.message}
                  </p>
                )}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="reg_email">Alamat Email</Label>
                <Input
                  id="reg_email"
                  type="email"
                  placeholder="nama@kampus.ac.id"
                  autoComplete="email"
                  {...registerForm.register('email')}
                />
                {registerForm.formState.errors.email && (
                  <p className="text-xs text-danger">
                    {registerForm.formState.errors.email.message}
                  </p>
                )}
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="reg_password">Kata Sandi</Label>
                  <div className="relative">
                    <Input
                      id="reg_password"
                      type={showRegPw ? 'text' : 'password'}
                      placeholder="Min. 8 karakter"
                      autoComplete="new-password"
                      className="pr-10"
                      {...registerForm.register('password')}
                    />
                    <button
                      type="button"
                      onClick={() => setShowRegPw((v) => !v)}
                      aria-label="Tampilkan atau sembunyikan kata sandi"
                      className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                    >
                      {showRegPw ? (
                        <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                      ) : (
                        <Eye className="h-4 w-4" strokeWidth={1.75} />
                      )}
                    </button>
                  </div>
                  {registerForm.formState.errors.password && (
                    <p className="text-xs text-danger">
                      {registerForm.formState.errors.password.message}
                    </p>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="reg_confirm_password">Ulangi Sandi</Label>
                  <div className="relative">
                    <Input
                      id="reg_confirm_password"
                      type={showRegConfirm ? 'text' : 'password'}
                      placeholder="Konfirmasi"
                      autoComplete="new-password"
                      className="pr-10"
                      {...registerForm.register('confirm_password')}
                    />
                    <button
                      type="button"
                      onClick={() => setShowRegConfirm((v) => !v)}
                      aria-label="Tampilkan atau sembunyikan konfirmasi kata sandi"
                      className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                    >
                      {showRegConfirm ? (
                        <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                      ) : (
                        <Eye className="h-4 w-4" strokeWidth={1.75} />
                      )}
                    </button>
                  </div>
                  {registerForm.formState.errors.confirm_password && (
                    <p className="text-xs text-danger">
                      {registerForm.formState.errors.confirm_password.message}
                    </p>
                  )}
                </div>
              </div>

              {regPasswordValue.length > 0 && (
                <div className="space-y-1.5 pt-0.5">
                  <div className="grid grid-cols-4 gap-1.5">
                    {[1, 2, 3, 4].map((bar) => (
                      <div
                        key={bar}
                        className={`h-1.5 rounded-full transition-colors ${
                          bar <= strength.score
                            ? strength.score <= 1
                              ? 'bg-danger'
                              : strength.score === 2
                                ? 'bg-warning'
                                : 'bg-success'
                            : 'bg-subtle'
                        }`}
                      />
                    ))}
                  </div>
                  <p className="text-xs text-ink-secondary">
                    Kekuatan sandi: <span className="font-semibold text-ink">{strength.label}</span>
                  </p>
                </div>
              )}

              <label className="flex cursor-pointer items-center justify-between pt-1 text-sm text-ink-secondary">
                <span className="inline-flex items-center gap-2.5">
                  <input
                    type="checkbox"
                    className="h-4 w-4 rounded border-subtle accent-burgundy"
                    {...registerForm.register('remember_me')}
                  />
                  <span>Tetap masuk di perangkat ini</span>
                </span>
                <span className="font-mono text-xs tabular-nums text-gold">30 Hari</span>
              </label>

              <Button
                type="submit"
                className="w-full"
                disabled={registerMutation.isPending}
              >
                {registerMutation.isPending ? 'Mendaftarkan Akun...' : 'Daftar Akun'}
              </Button>

              <p className="text-center text-sm text-ink-secondary md:hidden">
                Sudah memiliki akun?{' '}
                <button
                  type="button"
                  onClick={() => setMode('login')}
                  className="font-semibold text-burgundy hover:underline"
                >
                  Masuk sekarang
                </button>
              </p>
            </form>
          </div>

          {/* Right Column: Login Form */}
          <div
            className={`flex flex-col justify-center p-6 sm:p-10 ${
              !isRegister ? 'block' : 'hidden md:flex'
            }`}
          >
            <div className="mb-6">
              <BrandLogo to="/" sizeClass="text-2xl" />
              <h1 className="mt-4 font-display text-3xl text-ink">Masuk ke Akun</h1>
              <p className="mt-1.5 text-sm text-ink-secondary">
                Lanjutkan rencana hari ini dengan tenang dan terukur.
              </p>
            </div>

            <form onSubmit={loginForm.handleSubmit(onLoginSubmit)} className="space-y-4" noValidate>
              <div className="space-y-1.5">
                <Label htmlFor="login_email">Alamat Email</Label>
                <Input
                  id="login_email"
                  type="email"
                  placeholder="nama@kampus.ac.id"
                  autoComplete="email"
                  {...loginForm.register('email')}
                />
                {loginForm.formState.errors.email && (
                  <p className="text-xs text-danger">
                    {loginForm.formState.errors.email.message}
                  </p>
                )}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="login_password">Kata Sandi</Label>
                <div className="relative">
                  <Input
                    id="login_password"
                    type={showLoginPw ? 'text' : 'password'}
                    placeholder="Masukkan kata sandi akun"
                    autoComplete="current-password"
                    className="pr-10"
                    {...loginForm.register('password')}
                  />
                  <button
                    type="button"
                    onClick={() => setShowLoginPw((v) => !v)}
                    aria-label="Tampilkan atau sembunyikan kata sandi"
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                  >
                    {showLoginPw ? (
                      <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                    ) : (
                      <Eye className="h-4 w-4" strokeWidth={1.75} />
                    )}
                  </button>
                </div>
                {loginForm.formState.errors.password && (
                  <p className="text-xs text-danger">
                    {loginForm.formState.errors.password.message}
                  </p>
                )}
              </div>

              <label className="flex cursor-pointer items-center justify-between pt-1 text-sm text-ink-secondary">
                <span className="inline-flex items-center gap-2.5">
                  <input
                    type="checkbox"
                    className="h-4 w-4 rounded border-subtle accent-burgundy"
                    {...loginForm.register('remember_me')}
                  />
                  <span>Tetap masuk di perangkat ini</span>
                </span>
                <span className="font-mono text-xs tabular-nums text-gold">30 Hari</span>
              </label>

              <Button
                type="submit"
                className="w-full"
                disabled={loginMutation.isPending || demoLoginMutation.isPending}
              >
                {loginMutation.isPending ? 'Memverifikasi Akun...' : 'Masuk Sekarang'}
              </Button>

              <div className="space-y-2.5 pt-1">
                <div className="flex items-center gap-3 text-xs text-ink-secondary">
                  <span className="h-px flex-1 bg-subtle" />
                  <span>atau coba langsung</span>
                  <span className="h-px flex-1 bg-subtle" />
                </div>

                <Button
                  type="button"
                  variant="outline"
                  className="w-full border-gold/50 bg-canvas hover:border-burgundy/50 hover:bg-elevated"
                  disabled={loginMutation.isPending || demoLoginMutation.isPending}
                  onClick={() => void onDemoLogin()}
                >
                  <Sparkles className="h-4 w-4 text-gold" strokeWidth={1.75} />
                  <span>
                    {demoLoginMutation.isPending
                      ? 'Menyiapkan Akun Demo...'
                      : 'Masuk dengan Akun Demo'}
                  </span>
                </Button>

                <p className="text-center text-xs text-ink-secondary">
                  Masuk sekali klik sebagai{' '}
                  <span className="font-mono text-ink">demo@pleriva.app</span> tanpa registrasi.
                </p>
              </div>

              <p className="text-center text-sm text-ink-secondary md:hidden">
                Belum punya akun?{' '}
                <button
                  type="button"
                  onClick={() => setMode('register')}
                  className="font-semibold text-burgundy hover:underline"
                >
                  Daftar sekarang
                </button>
              </p>
            </form>
          </div>

          {/* Desktop Sliding Editorial Panel */}
          <div
            className={`hidden md:flex md:flex-col md:justify-between md:p-10 md:transition-transform md:duration-500 md:ease-out ${
              isRegister ? 'md:translate-x-full' : 'md:translate-x-0'
            } pointer-events-auto absolute bottom-0 left-0 top-0 z-10 w-1/2 bg-deep-wine text-[#F5EFE8]`}
          >
            <div>
              <span className="font-display text-2xl text-[#F5EFE8]">
                Pleriva<span className="italic text-[#C9A46C]">.</span>
              </span>
            </div>

            <div className="space-y-4">
              {isRegister ? (
                <>
                  <p className="text-xs font-semibold uppercase tracking-wider text-[#C9A46C]">
                    Selamat Datang Kembali
                  </p>
                  <h2 className="font-display text-4xl leading-tight text-[#F5EFE8]">
                    Masa depanmu layak diperjuangkan, tanpa mengorbankan ketenanganmu.
                  </h2>
                  <p className="text-sm leading-relaxed text-[#B8ABA5]">
                    Sudah memiliki akun Pleriva? Masuk untuk meninjau jadwal hari ini dan progres
                    belajarmu.
                  </p>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => setMode('login')}
                    className="mt-2 border-[#C9A46C]/40 bg-transparent text-[#F5EFE8] hover:bg-[#FFFDF9]/10"
                  >
                    <ArrowLeft className="h-4 w-4" strokeWidth={1.75} />
                    <span>Masuk ke Akun</span>
                  </Button>
                </>
              ) : (
                <>
                  <p className="text-xs font-semibold uppercase tracking-wider text-[#C9A46C]">
                    Organize Today, Build Your Tomorrow
                  </p>
                  <h2 className="font-display text-4xl leading-tight text-[#F5EFE8]">
                    Satu ruang terpadu untuk kuliah, organisasi, dan ritme pribadimu.
                  </h2>
                  <p className="text-sm leading-relaxed text-[#B8ABA5]">
                    Belum punya akun? Buat akun gratis dalam hitungan detik dan mulai tata harimu.
                  </p>
                  <div className="flex flex-wrap gap-3 pt-2">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => setMode('register')}
                      className="border-[#C9A46C]/40 bg-transparent text-[#F5EFE8] hover:bg-[#FFFDF9]/10"
                    >
                      <span>Buat Akun Baru</span>
                      <ArrowRight className="h-4 w-4" strokeWidth={1.75} />
                    </Button>
                    <Button
                      type="button"
                      disabled={loginMutation.isPending || demoLoginMutation.isPending}
                      onClick={() => void onDemoLogin()}
                      className="bg-[#C9A46C] text-[#181315] hover:bg-[#C9A46C]/90"
                    >
                      <Sparkles className="h-4 w-4" strokeWidth={1.75} />
                      <span>
                        {demoLoginMutation.isPending ? 'Menyiapkan...' : 'Masuk Akun Demo'}
                      </span>
                    </Button>
                  </div>
                </>
              )}
            </div>

            <p className="text-xs text-[#B8ABA5]">
              Dilindungi enkripsi Bcrypt dan isolasi sesi per pengguna.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
