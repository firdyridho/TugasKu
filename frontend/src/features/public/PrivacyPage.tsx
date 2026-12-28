import { Link } from 'react-router-dom';
import { PublicLayout } from '@/features/public/PublicLayout';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Cookie, Database, FileCheck2, Lock, ShieldAlert, UserCheck } from 'lucide-react';

const POLICY_SECTIONS = [
  {
    icon: Database,
    title: '1. Data yang Kami Simpan',
    body: [
      'Saat Anda membuat akun Pleriva, kami hanya menyimpan informasi yang diperlukan agar ruang kerja Anda berfungsi: nama lengkap, alamat email, kata sandi yang telah di-hash, zona waktu, serta preferensi tampilan (tema dan bahasa).',
      'Catatan tugas, jadwal kuliah, target, dan lampiran yang Anda tambahkan sepenuhnya milik akun Anda dan hanya dapat diakses oleh sesi yang terautentikasi milik Anda.',
    ],
  },
  {
    icon: Lock,
    title: '2. Keamanan Kata Sandi & Sesi',
    body: [
      'Kata sandi Anda tidak pernah disimpan dalam bentuk teks biasa. Backend memprosesnya menggunakan fungsi hash kriptografis berbiaya tinggi sebelum disimpan ke PostgreSQL.',
      'Sesi masuk disimpan melalui token acak yang di-hash di basis data dan dikirimkan menggunakan cookie HttpOnly (SameSite=Lax) sehingga tidak dapat dibaca oleh skrip pihak ketiga di browser.',
    ],
  },
  {
    icon: Cookie,
    title: '3. Penggunaan Cookie & Proteksi CSRF',
    body: [
      'Pleriva hanya menggunakan cookie fungsional wajib tanpa pelacakan iklan lintas situs: cookie sesi autentikasi (pleriva_session, hingga 30 hari jika opsi Ingat Saya dipilih) dan token anti-CSRF double-submit (pleriva_csrf).',
      'Setiap permintaan perubahan data (POST, PATCH, PUT, DELETE) diverifikasi menggunakan pasangan cookie dan header X-CSRF-Token untuk melindungi akun Anda.',
    ],
  },
  {
    icon: UserCheck,
    title: '4. Kendali & Hak Pengguna',
    body: [
      'Anda dapat memperbarui nama, email, kata sandi, dan preferensi tema kapan saja melalui halaman Pengaturan setelah masuk ke akun.',
      'Permintaan pengakhiran sesi aktif (logout) langsung menandai sesi pada server sebagai berakhir sehingga token lama tidak dapat digunakan kembali.',
    ],
  },
  {
    icon: FileCheck2,
    title: '5. Lampiran & Penyimpanan Lokal',
    body: [
      'Lampiran dokumen atau berkas tugas yang diunggah ke ruang kerja disimpan secara terisolasi per pengguna pada volume penyimpanan server dan tidak dipublikasikan ke indeks mesin pencari.',
    ],
  },
  {
    icon: ShieldAlert,
    title: '6. Pembaruan Kebijakan & Pertanyaan',
    body: [
      'Perubahan penting pada kebijakan privasi akan dicatat pada halaman Catatan Rilis sesuai tanggal rilis pembaruan.',
    ],
  },
];

export function PrivacyPage() {
  return (
    <PublicLayout>
      <section className="mx-auto max-w-4xl px-4 py-14 sm:px-6 lg:py-20">
        <div className="space-y-3 pb-6">
          <h1 className="font-display text-4xl tracking-tight text-foreground sm:text-5xl">
            Kebijakan Privasi
          </h1>
          <p className="text-base text-muted-foreground">
            Transparansi cara Pleriva mengelola, mengamankan, dan melindungi data akademik maupun pribadi Anda.
          </p>
          <p className="font-mono text-xs tabular-nums text-muted-foreground"> {/* taste-skill-ignore */}
            Pembaruan terakhir: 2026-12-28
          </p>
        </div>

        <div className="mt-10 grid gap-5">
          {POLICY_SECTIONS.map((section) => {
            const Icon = section.icon;
            return (
              <Card key={section.title}>
                <CardHeader className="pb-3">
                  <CardTitle className="flex items-center gap-2.5 text-lg">
                    <Icon className="h-5 w-5 shrink-0 text-primary" />
                    {section.title}
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-3 text-sm leading-relaxed text-muted-foreground">
                  {section.body.map((paragraph) => (
                    <p key={paragraph}>{paragraph}</p>
                  ))}
                </CardContent>
              </Card>
            );
          })}
        </div>

        <div className="mt-10 rounded-lg border border-border bg-surface p-6 text-sm text-muted-foreground">
          Ingin melihat riwayat pembaruan sistem atau status server saat ini? Kunjungi{' '}
          <Link to="/changelog" className="font-medium text-primary underline underline-offset-4">
            Catatan Rilis
          </Link>{' '}
          atau{' '}
          <Link to="/status" className="font-medium text-primary underline underline-offset-4">
            Status Layanan
          </Link>
          .
        </div>
      </section>
    </PublicLayout>
  );
}
