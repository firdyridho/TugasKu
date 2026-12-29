import * as React from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Bell, Eye, EyeOff, Lock, LogOut, Save, SlidersHorizontal, Tag, User } from 'lucide-react';
import { CategoryManager } from '@/features/settings/CategoryManager';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ConfirmDialog } from '@/components/common/ConfirmDialog';
import { useTheme, type ThemeMode } from '@/components/common/ThemeProvider';
import { useAuthMe, useLogout } from '@/lib/api/auth';
import {
  useReminderPreferences,
  useUpdateReminderPreferences,
} from '@/lib/api/notifications';
import {
  useChangePassword,
  useUpdatePreferences,
  useUpdateProfile,
} from '@/lib/api/users';
import { ApiError } from '@/lib/api/client';

const profileSchema = z.object({
  full_name: z.string().trim().min(1, 'Nama lengkap wajib diisi.'),
  student_id: z.string().trim().max(30).optional(),
  major: z.string().trim().max(120).optional(),
  cohort_year: z
    .string()
    .trim()
    .refine(
      (v) => v === '' || (/^\d{4}$/.test(v) && Number(v) >= 1990 && Number(v) <= 2035),
      'Masukkan tahun angkatan 4 digit yang valid.',
    ),
});

const passwordSchema = z
  .object({
    old_password: z.string().min(1, 'Kata sandi lama wajib diisi.'),
    new_password: z.string().min(8, 'Kata sandi baru minimal 8 karakter.'),
    confirm_password: z.string().min(1, 'Konfirmasi kata sandi wajib diisi.'),
  })
  .refine((v) => v.new_password === v.confirm_password, {
    message: 'Konfirmasi kata sandi baru tidak cocok.',
    path: ['confirm_password'],
  });

type ProfileFormValues = z.infer<typeof profileSchema>;
type PasswordFormValues = z.infer<typeof passwordSchema>;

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

export function SettingsPage() {
  const { data } = useAuthMe();
  const updateProfile = useUpdateProfile();
  const changePassword = useChangePassword();
  const updatePreferences = useUpdatePreferences();
  const logout = useLogout();
  const { setTheme } = useTheme();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const requestedTab = searchParams.get('tab');
  const activeTab =
    requestedTab === 'password' ||
    requestedTab === 'preferences' ||
    requestedTab === 'categories' ||
    requestedTab === 'notifications'
      ? requestedTab
      : 'profile';

  const { data: reminderPrefs } = useReminderPreferences();
  const updateReminderPrefs = useUpdateReminderPreferences();
  const [notifPrefState, setNotifPrefState] = React.useState({
    in_app_enabled: true,
    default_offset_minutes: 30,
    remind_tasks: true,
    remind_exams: true,
    remind_org_agendas: true,
    remind_personal_events: true,
  });

  React.useEffect(() => {
    if (reminderPrefs) {
      setNotifPrefState({
        in_app_enabled: reminderPrefs.in_app_enabled,
        default_offset_minutes: reminderPrefs.default_offset_minutes,
        remind_tasks: reminderPrefs.remind_tasks,
        remind_exams: reminderPrefs.remind_exams,
        remind_org_agendas: reminderPrefs.remind_org_agendas,
        remind_personal_events: reminderPrefs.remind_personal_events,
      });
    }
  }, [reminderPrefs]);

  const onSaveNotificationPrefs = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await updateReminderPrefs.mutateAsync(notifPrefState);
      toast.success('Preferensi notifikasi berhasil disimpan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan preferensi notifikasi.');
    }
  };

  const user = data?.user;
  const prefs = data?.preferences;

  const [logoutOpen, setLogoutOpen] = React.useState(false);
  const [showOldPw, setShowOldPw] = React.useState(false);
  const [showNewPw, setShowNewPw] = React.useState(false);
  const [showConfirmPw, setShowConfirmPw] = React.useState(false);

  const profileForm = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    values: {
      full_name: user?.full_name ?? '',
      student_id: user?.student_id ?? '',
      major: user?.major ?? '',
      cohort_year: user?.cohort_year ? String(user.cohort_year) : '',
    },
  });

  const passwordForm = useForm<PasswordFormValues>({
    resolver: zodResolver(passwordSchema),
    defaultValues: {
      old_password: '',
      new_password: '',
      confirm_password: '',
    },
  });

  const [prefState, setPrefState] = React.useState({
    timezone: prefs?.timezone ?? 'Asia/Jakarta',
    theme: (prefs?.theme ?? 'system') as ThemeMode,
    week_start: (prefs?.week_start ?? 'monday') as 'monday' | 'sunday',
    show_academic_space: prefs?.show_academic_space ?? true,
    show_org_space: prefs?.show_org_space ?? true,
  });

  React.useEffect(() => {
    if (prefs) {
      setPrefState({
        timezone: prefs.timezone,
        theme: prefs.theme,
        week_start: prefs.week_start,
        show_academic_space: prefs.show_academic_space,
        show_org_space: prefs.show_org_space,
      });
    }
  }, [prefs]);

  const newPwValue = passwordForm.watch('new_password') ?? '';
  const strength = getPasswordStrength(newPwValue);

  const onSaveProfile = async (values: ProfileFormValues) => {
    try {
      await updateProfile.mutateAsync({
        full_name: values.full_name,
        student_id: values.student_id || null,
        major: values.major || null,
        cohort_year: values.cohort_year ? Number(values.cohort_year) : null,
      });
      toast.success('Profil berhasil diperbarui.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui profil.');
    }
  };

  const onChangePassword = async (values: PasswordFormValues) => {
    try {
      await changePassword.mutateAsync(values);
      passwordForm.reset();
      toast.success('Kata sandi berhasil diperbarui.');
    } catch (err) {
      if (err instanceof ApiError) {
        err.details.forEach((d) => {
          if (
            d.field === 'old_password' ||
            d.field === 'new_password' ||
            d.field === 'confirm_password'
          ) {
            passwordForm.setError(d.field, { message: d.message });
          }
        });
        toast.error(err.message);
      } else {
        toast.error('Gagal mengubah kata sandi.');
      }
    }
  };

  const onSavePreferences = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await updatePreferences.mutateAsync(prefState);
      setTheme(res.preferences.theme);
      toast.success('Preferensi berhasil disimpan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan preferensi.');
    }
  };

  const handleLogout = async () => {
    try {
      await logout.mutateAsync();
      setLogoutOpen(false);
      toast.success('Anda telah keluar dari akun.');
      navigate('/auth', { replace: true });
    } catch {
      toast.error('Gagal menutup sesi.');
    }
  };

  const initial = (user?.full_name?.[0] ?? 'P').toUpperCase();

  return (
    <div className="space-y-6">
      <div className="space-y-1">
        <h1 className="font-display text-3xl text-ink md:text-4xl">Pengaturan Akun</h1>
        <p className="text-sm text-ink-secondary">
          Kelola identitas mahasiswa, keamanan kata sandi, tema tampilan, dan ruang kerja aktif.
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-[280px_1fr]">
        {/* Left Summary Card */}
        <div className="space-y-4">
          <Card>
            <CardContent className="flex flex-col items-center p-6 text-center">
              <div className="flex h-16 w-16 items-center justify-center rounded-full bg-burgundy font-display text-2xl text-[#FFFDF9]">
                {initial}
              </div>
              <h2 className="mt-4 text-base font-semibold text-ink">
                {user?.full_name ?? 'Mahasiswa'}
              </h2>
              <p className="mt-0.5 text-xs text-ink-secondary">{user?.email}</p>
              {(user?.student_id || user?.major) && (
                <div className="mt-3 space-y-0.5 text-xs text-ink-secondary">
                  {user?.student_id && (
                    <p className="font-mono tabular-nums">NIM {user.student_id}</p>
                  )}
                  {user?.major && (
                    <p>
                      {user.major}
                      {user.cohort_year ? ` • ${user.cohort_year}` : ''}
                    </p>
                  )}
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardContent className="space-y-3 p-5">
              <div className="space-y-1">
                <p className="text-sm font-semibold text-ink">Sesi Perangkat</p>
                <p className="text-xs leading-relaxed text-ink-secondary">
                  Akhiri sesi aktif jika Anda menggunakan perangkat bersama.
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                className="w-full justify-center border-danger/30 text-danger hover:bg-danger/10"
                onClick={() => setLogoutOpen(true)}
              >
                <LogOut className="h-4 w-4" strokeWidth={1.75} />
                <span>Keluar dari Akun</span>
              </Button>
            </CardContent>
          </Card>
        </div>

        {/* Right Tabs Area */}
        <Tabs
          value={activeTab}
          onValueChange={(val) => setSearchParams({ tab: val }, { replace: true })}
          className="w-full"
        >
          <TabsList className="flex w-full overflow-x-auto no-scrollbar sm:grid sm:grid-cols-5">
            <TabsTrigger value="profile" className="shrink-0">
              <User className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Edit Profil</span>
              <span className="sm:hidden">Profil</span>
            </TabsTrigger>
            <TabsTrigger value="password" className="shrink-0">
              <Lock className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Kata Sandi</span>
              <span className="sm:hidden">Sandi</span>
            </TabsTrigger>
            <TabsTrigger value="preferences" className="shrink-0">
              <SlidersHorizontal className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Preferensi</span>
              <span className="sm:hidden">Tema</span>
            </TabsTrigger>
            <TabsTrigger value="notifications" className="shrink-0">
              <Bell className="h-4 w-4" strokeWidth={1.75} />
              <span className="hidden sm:inline">Notifikasi</span>
              <span className="sm:hidden">Pengingat</span>
            </TabsTrigger>
            <TabsTrigger value="categories" className="shrink-0">
              <Tag className="h-4 w-4" strokeWidth={1.75} />
              <span>Kategori</span>
            </TabsTrigger>
          </TabsList>

          {/* Tab 1: Edit Profil */}
          <TabsContent value="profile">
            <Card>
              <CardHeader>
                <CardTitle>Informasi Profil</CardTitle>
                <CardDescription>
                  Perbarui nama lengkap, NIM, program studi, dan angkatan Anda.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form
                  onSubmit={profileForm.handleSubmit(onSaveProfile)}
                  className="space-y-4"
                  noValidate
                >
                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <Label htmlFor="p_full_name">Nama Lengkap</Label>
                      <Input id="p_full_name" {...profileForm.register('full_name')} />
                      {profileForm.formState.errors.full_name && (
                        <p className="text-xs text-danger">
                          {profileForm.formState.errors.full_name.message}
                        </p>
                      )}
                    </div>
                    <div className="space-y-1.5">
                      <Label htmlFor="p_student_id">NIM</Label>
                      <Input
                        id="p_student_id"
                        placeholder="Nomor Induk Mahasiswa"
                        {...profileForm.register('student_id')}
                      />
                    </div>
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <Label htmlFor="p_major">Jurusan / Program Studi</Label>
                      <Input
                        id="p_major"
                        placeholder="Contoh: Teknik Informatika"
                        {...profileForm.register('major')}
                      />
                    </div>
                    <div className="space-y-1.5">
                      <Label htmlFor="p_cohort_year">Angkatan</Label>
                      <Input
                        id="p_cohort_year"
                        type="number"
                        placeholder="2024"
                        {...profileForm.register('cohort_year')}
                      />
                      {profileForm.formState.errors.cohort_year && (
                        <p className="text-xs text-danger">
                          {profileForm.formState.errors.cohort_year.message}
                        </p>
                      )}
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="p_email">Alamat Email</Label>
                    <Input id="p_email" value={user?.email ?? ''} disabled />
                    <p className="text-xs text-ink-secondary">
                      Email tidak dapat diubah untuk menjaga keamanan akun.
                    </p>
                  </div>

                  <div className="flex justify-end pt-2">
                    <Button type="submit" disabled={updateProfile.isPending}>
                      <Save className="h-4 w-4" strokeWidth={1.75} />
                      <span>{updateProfile.isPending ? 'Menyimpan...' : 'Simpan Profil'}</span>
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Tab 2: Ubah Password */}
          <TabsContent value="password">
            <Card>
              <CardHeader>
                <CardTitle>Ubah Kata Sandi</CardTitle>
                <CardDescription>
                  Verifikasi kata sandi lama terlebih dahulu, lalu buat kata sandi baru minimal 8
                  karakter.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form
                  onSubmit={passwordForm.handleSubmit(onChangePassword)}
                  className="space-y-4"
                  noValidate
                >
                  <div className="space-y-1.5">
                    <Label htmlFor="old_password">Kata Sandi Lama</Label>
                    <div className="relative">
                      <Input
                        id="old_password"
                        type={showOldPw ? 'text' : 'password'}
                        placeholder="Masukkan kata sandi lama"
                        className="pr-10"
                        {...passwordForm.register('old_password')}
                      />
                      <button
                        type="button"
                        onClick={() => setShowOldPw((v) => !v)}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                        aria-label="Tampilkan atau sembunyikan kata sandi lama"
                      >
                        {showOldPw ? (
                          <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                        ) : (
                          <Eye className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>
                    </div>
                    {passwordForm.formState.errors.old_password && (
                      <p className="text-xs text-danger">
                        {passwordForm.formState.errors.old_password.message}
                      </p>
                    )}
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="new_password">Kata Sandi Baru</Label>
                    <div className="relative">
                      <Input
                        id="new_password"
                        type={showNewPw ? 'text' : 'password'}
                        placeholder="Minimal 8 karakter"
                        className="pr-10"
                        {...passwordForm.register('new_password')}
                      />
                      <button
                        type="button"
                        onClick={() => setShowNewPw((v) => !v)}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                        aria-label="Tampilkan atau sembunyikan kata sandi baru"
                      >
                        {showNewPw ? (
                          <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                        ) : (
                          <Eye className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>
                    </div>
                    {passwordForm.formState.errors.new_password && (
                      <p className="text-xs text-danger">
                        {passwordForm.formState.errors.new_password.message}
                      </p>
                    )}

                    {newPwValue.length > 0 && (
                      <div className="space-y-1.5 pt-1">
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
                          Kekuatan sandi:{' '}
                          <span className="font-semibold text-ink">{strength.label}</span>
                        </p>
                      </div>
                    )}
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="confirm_password">Konfirmasi Kata Sandi Baru</Label>
                    <div className="relative">
                      <Input
                        id="confirm_password"
                        type={showConfirmPw ? 'text' : 'password'}
                        placeholder="Ulangi kata sandi baru"
                        className="pr-10"
                        {...passwordForm.register('confirm_password')}
                      />
                      <button
                        type="button"
                        onClick={() => setShowConfirmPw((v) => !v)}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-ink-secondary hover:text-ink"
                        aria-label="Tampilkan atau sembunyikan konfirmasi kata sandi"
                      >
                        {showConfirmPw ? (
                          <EyeOff className="h-4 w-4" strokeWidth={1.75} />
                        ) : (
                          <Eye className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>
                    </div>
                    {passwordForm.formState.errors.confirm_password && (
                      <p className="text-xs text-danger">
                        {passwordForm.formState.errors.confirm_password.message}
                      </p>
                    )}
                  </div>

                  <div className="flex justify-end pt-2">
                    <Button type="submit" disabled={changePassword.isPending}>
                      <Lock className="h-4 w-4" strokeWidth={1.75} />
                      <span>
                        {changePassword.isPending ? 'Memperbarui...' : 'Simpan Kata Sandi'}
                      </span>
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Tab 3: Preferensi & Ruang Kerja */}
          <TabsContent value="preferences">
            <Card>
              <CardHeader>
                <CardTitle>Preferensi & Ruang Kerja</CardTitle>
                <CardDescription>
                  Sesuaikan tema warna, zona waktu, awal minggu, dan visibilitas ruang akademik.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form onSubmit={onSavePreferences} className="space-y-5">
                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <Label>Tema Tampilan</Label>
                      <Select
                        value={prefState.theme}
                        onValueChange={(val: 'light' | 'dark' | 'system') =>
                          setPrefState((s) => ({ ...s, theme: val }))
                        }
                      >
                        <SelectTrigger>
                          <SelectValue placeholder="Pilih tema" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="light">Terang (Cream & Ivory)</SelectItem>
                          <SelectItem value="dark">Gelap (Warm Espresso)</SelectItem>
                          <SelectItem value="system">Ikuti Sistem Perangkat</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>

                    <div className="space-y-1.5">
                      <Label>Awal Minggu Kalender & Habit</Label>
                      <Select
                        value={prefState.week_start}
                        onValueChange={(val: 'monday' | 'sunday') =>
                          setPrefState((s) => ({ ...s, week_start: val }))
                        }
                      >
                        <SelectTrigger>
                          <SelectValue placeholder="Pilih hari" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="monday">Senin</SelectItem>
                          <SelectItem value="sunday">Minggu</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <Label>Zona Waktu</Label>
                    <Select
                      value={prefState.timezone}
                      onValueChange={(val) => setPrefState((s) => ({ ...s, timezone: val }))}
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="Pilih zona waktu" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="Asia/Jakarta">WIB — Asia/Jakarta (UTC+07:00)</SelectItem>
                        <SelectItem value="Asia/Makassar">WITA — Asia/Makassar (UTC+08:00)</SelectItem>
                        <SelectItem value="Asia/Jayapura">WIT — Asia/Jayapura (UTC+09:00)</SelectItem>
                        <SelectItem value="UTC">UTC (Universal)</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-3 rounded-lg border border-subtle bg-canvas p-4">
                    <div className="flex items-center justify-between gap-4">
                      <div>
                        <p className="text-sm font-medium text-ink">Tampilkan Ruang Kuliah</p>
                        <p className="text-xs text-ink-secondary">
                          Menampilkan jadwal mata kuliah, UTS/UAS, dan bank soal di navigasi.
                        </p>
                      </div>
                      <Switch
                        checked={prefState.show_academic_space}
                        onCheckedChange={(checked) =>
                          setPrefState((s) => ({ ...s, show_academic_space: checked }))
                        }
                      />
                    </div>

                    <div className="border-t border-subtle pt-3">
                      <div className="flex items-center justify-between gap-4">
                        <div>
                          <p className="text-sm font-medium text-ink">Tampilkan Ruang Organisasi</p>
                          <p className="text-xs text-ink-secondary">
                            Menampilkan tugas organisasi, notulensi rapat, dan agenda kegiatan.
                          </p>
                        </div>
                        <Switch
                          checked={prefState.show_org_space}
                          onCheckedChange={(checked) =>
                            setPrefState((s) => ({ ...s, show_org_space: checked }))
                          }
                        />
                      </div>
                    </div>
                  </div>

                  <div className="flex justify-end pt-2">
                    <Button type="submit" disabled={updatePreferences.isPending}>
                      <Save className="h-4 w-4" strokeWidth={1.75} />
                      <span>
                        {updatePreferences.isPending ? 'Menyimpan...' : 'Simpan Preferensi'}
                      </span>
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Tab 4: Kategori */}
          <TabsContent value="categories">
            <CategoryManager />
          </TabsContent>

          {/* Tab 5: Notifikasi & Pengingat */}
          <TabsContent value="notifications">
            <Card>
              <CardHeader>
                <CardTitle>Notifikasi &amp; Pengingat</CardTitle>
                <CardDescription>
                  Atur pengiriman pengingat in-app via worker Asynq dan jenis aktivitas yang memicu notifikasi.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form onSubmit={onSaveNotificationPrefs} className="space-y-5">
                  <div className="flex items-center justify-between gap-4 rounded-lg border border-subtle bg-canvas p-4">
                    <div>
                      <p className="text-sm font-medium text-ink">Aktifkan Notifikasi In-App</p>
                      <p className="text-xs text-ink-secondary">
                        Menampilkan pemberitahuan di lonceng desktop &amp; panel Inbox seluler saat pengingat tiba.
                      </p>
                    </div>
                    <Switch
                      checked={notifPrefState.in_app_enabled}
                      onCheckedChange={(checked) =>
                        setNotifPrefState((s) => ({ ...s, in_app_enabled: checked }))
                      }
                    />
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="notif-default-offset">Offset Pengingat Bawaan</Label>
                    <Select
                      value={String(notifPrefState.default_offset_minutes)}
                      onValueChange={(val) =>
                        setNotifPrefState((s) => ({
                          ...s,
                          default_offset_minutes: Number(val),
                        }))
                      }
                    >
                      <SelectTrigger id="notif-default-offset" className="font-mono tabular-nums">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="0">Tepat saat jadwal (0 menit)</SelectItem>
                        <SelectItem value="15">15 menit sebelumnya</SelectItem>
                        <SelectItem value="30">30 menit sebelumnya</SelectItem>
                        <SelectItem value="60">1 jam sebelumnya</SelectItem>
                        <SelectItem value="1440">1 hari sebelumnya</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-3 rounded-lg border border-subtle bg-canvas p-4">
                    <p className="text-xs font-semibold uppercase tracking-wider text-ink-secondary">
                      Sumber Pengingat Aktif
                    </p>
                    {[
                      {
                        key: 'remind_tasks' as const,
                        label: 'Tugas & Deadline',
                        desc: 'Pengingat untuk tugas terjadwal (otomatis batal jika tugas selesai).',
                      },
                      {
                        key: 'remind_exams' as const,
                        label: 'Jadwal UTS & UAS',
                        desc: 'Pengingat sebelum ujian mata kuliah berlangsung.',
                      },
                      {
                        key: 'remind_org_agendas' as const,
                        label: 'Agenda Organisasi',
                        desc: 'Rapat, acara kepanitiaan, dan agenda UKM.',
                      },
                      {
                        key: 'remind_personal_events' as const,
                        label: 'Acara Pribadi Kalender',
                        desc: 'Acara pribadi yang Anda jadwalkan di kalender.',
                      },
                    ].map((row) => (
                      <div
                        key={row.key}
                        className="flex items-center justify-between gap-4 border-t border-subtle pt-3 first:border-t-0 first:pt-0"
                      >
                        <div>
                          <p className="text-sm font-medium text-ink">{row.label}</p>
                          <p className="text-xs text-ink-secondary">{row.desc}</p>
                        </div>
                        <Switch
                          checked={notifPrefState[row.key]}
                          disabled={!notifPrefState.in_app_enabled}
                          onCheckedChange={(checked) =>
                            setNotifPrefState((s) => ({ ...s, [row.key]: checked }))
                          }
                        />
                      </div>
                    ))}
                  </div>

                  <div className="flex justify-end pt-2">
                    <Button type="submit" disabled={updateReminderPrefs.isPending}>
                      <Save className="h-4 w-4" strokeWidth={1.75} />
                      <span>
                        {updateReminderPrefs.isPending
                          ? 'Menyimpan...'
                          : 'Simpan Pengaturan Notifikasi'}
                      </span>
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      <ConfirmDialog
        open={logoutOpen}
        onOpenChange={setLogoutOpen}
        title="Keluar dari Akun"
        description="Apakah Anda yakin ingin mengakhiri sesi Pleriva di perangkat ini?"
        confirmLabel="Ya, Keluar"
        destructive
        loading={logout.isPending}
        onConfirm={handleLogout}
      />
    </div>
  );
}
