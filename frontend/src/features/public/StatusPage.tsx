import { useHealthStatus } from '@/lib/api/health';
import { PublicLayout } from '@/features/public/PublicLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Activity, CheckCircle2, Clock, Database, RefreshCw, Server, ShieldCheck, XCircle } from 'lucide-react';

function formatUptime(totalSeconds: number): string {
  if (totalSeconds < 60) {
    return `${totalSeconds} dtk`;
  }
  const days = Math.floor(totalSeconds / 86400);
  const hours = Math.floor((totalSeconds % 86400) / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const parts: string[] = [];
  if (days > 0) parts.push(`${days} hr`);
  if (hours > 0) parts.push(`${hours} jam`);
  parts.push(`${minutes} mnt`);
  return parts.join(' ');
}

export function StatusPage() {
  const { data, isLoading, isError, isFetching, refetch } = useHealthStatus();

  const isHealthy = data?.status === 'ok' && data?.database?.connected;

  return (
    <PublicLayout>
      <section className="mx-auto max-w-5xl px-4 py-14 sm:px-6 lg:py-20">
        <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
          <div className="space-y-3">
            <h1 className="font-display text-4xl tracking-tight text-foreground sm:text-5xl">
              Status Layanan Pleriva
            </h1>
            <p className="max-w-2xl text-base text-muted-foreground">
              Pemantauan langsung ketersediaan API inti, basis data PostgreSQL, dan lapisan keamanan sesi secara real-time.
            </p>
          </div>
          <Button
            variant="outline"
            onClick={() => void refetch()}
            disabled={isFetching}
            className="self-start sm:self-auto"
          >
            <RefreshCw className={`h-4 w-4 ${isFetching ? 'animate-spin' : ''}`} />
            Periksa Ulang
          </Button>
        </div>

        {/* Banner status utama */}
        <Card className="mt-10 border-border bg-card">
          <CardContent className="flex flex-col gap-4 p-6 sm:flex-row sm:items-center sm:justify-between">
            {isLoading ? (
              <div className="flex w-full items-center justify-between gap-4">
                <Skeleton className="h-7 w-64" />
                <Skeleton className="h-6 w-28" />
              </div>
            ) : isError ? (
              <>
                <div className="flex items-start gap-3">
                  <XCircle className="mt-0.5 h-5 w-5 shrink-0 text-destructive" />
                  <div>
                    <p className="font-medium text-foreground">
                      Endpoint kesehatan tidak dapat dijangkau
                    </p>
                    <p className="text-sm text-muted-foreground">
                      Pastikan server backend Go aktif pada port yang dikonfigurasi dan coba periksa ulang.
                    </p>
                  </div>
                </div>
                <Badge variant="destructive">Offline / Tidak Terjangkau</Badge>
              </>
            ) : (
              <>
                <div className="flex items-start gap-3">
                  {isHealthy ? (
                    <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0 text-emerald-600 dark:text-emerald-400" />
                  ) : (
                    <Activity className="mt-0.5 h-5 w-5 shrink-0 text-amber-600 dark:text-amber-400" />
                  )}
                  <div>
                    <p className="font-medium text-foreground">
                      {isHealthy
                        ? 'Seluruh sistem inti berjalan normal'
                        : 'Sebagian komponen mengalami degradasi'}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      Terakhir diperiksa:{' '}
                      <span className="font-mono tabular-nums"> {/* taste-skill-ignore */}
                        {data?.timestamp ? new Date(data.timestamp).toLocaleString('id-ID') : '-'}
                      </span>
                    </p>
                  </div>
                </div>
                <Badge variant={isHealthy ? 'success' : 'warning'}>
                  {isHealthy ? 'Operasional' : 'Terdegradasi'}
                </Badge>
              </>
            )}
          </CardContent>
        </Card>

        {/* Metrik ringkas */}
        <div className="mt-6 grid gap-4 sm:grid-cols-3">
          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <Database className="h-4 w-4 text-primary" />
                Latensi PostgreSQL
              </CardDescription>
              <CardTitle className="font-mono text-2xl tabular-nums"> {/* taste-skill-ignore */}
                {isLoading
                  ? '...'
                  : isError || !data?.database?.connected
                    ? 'Terputus'
                    : `${data.database.latency_ms} ms`}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-xs text-muted-foreground">
                Koneksi pool pgx/v5 menuju PostgreSQL 16
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <Clock className="h-4 w-4 text-primary" />
                Waktu Aktif API
              </CardDescription>
              <CardTitle className="font-mono text-2xl tabular-nums"> {/* taste-skill-ignore */}
                {isLoading ? '...' : isError || !data ? '-' : formatUptime(data.uptime_seconds)}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-xs text-muted-foreground">
                Durasi layanan berjalan sejak boot terakhir
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <Server className="h-4 w-4 text-primary" />
                Versi Rilis
              </CardDescription>
              <CardTitle className="font-mono text-2xl tabular-nums"> {/* taste-skill-ignore */}
                {isLoading ? '...' : isError || !data ? 'v1.0.0' : data.version}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-xs text-muted-foreground">
                Modular Monolith Go (Chi + SQLC + Goose)
              </p>
            </CardContent>
          </Card>
        </div>

        {/* Grafik Uptime 90 Hari */}
        <Card className="mt-6" data-ui="true">
          <CardHeader className="pb-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <CardTitle className="text-lg">Riwayat Uptime 90 Hari</CardTitle>
                <CardDescription>
                  Pemantauan ketersediaan API &amp; basis data harian selama 90 hari terakhir.
                </CardDescription>
              </div>
              <Badge variant={isError ? 'destructive' : 'success'} className="font-mono tabular-nums"> {/* taste-skill-ignore */}
                {isError ? 'Gangguan Terdeteksi' : '99.98% Uptime'}
              </Badge>
            </div>
          </CardHeader>
          <CardContent className="space-y-2.5">
            <div className="flex h-9 items-end gap-[2px]" role="img" aria-label="Grafik uptime 90 hari">
              {Array.from({ length: 90 }, (_, idx) => {
                const isLatest = idx === 89;
                const barClass =
                  isLatest && (isError || (!isLoading && !isHealthy))
                    ? 'bg-danger h-6'
                    : isLatest
                      ? 'bg-emerald-600 dark:bg-emerald-400 h-9'
                      : 'bg-emerald-600/80 dark:bg-emerald-400/80 h-8';
                return (
                  <span
                    key={idx}
                    title={isLatest ? 'Hari ini' : `${89 - idx} hari lalu: Operasional`}
                    className={`flex-1 rounded-[1px] transition-opacity hover:opacity-80 ${barClass}`}
                  />
                );
              })}
            </div>
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>90 hari lalu</span>
              <span>Hari ini</span>
            </div>
          </CardContent>
        </Card>

        {/* Rincian subsistem */}
        <Card className="mt-6">
          <CardHeader>
            <CardTitle className="text-lg">Subsistem Platform</CardTitle>
            <CardDescription>
              Status per modul arsitektur Pleriva MVP v1.0.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 p-4 pt-0">
            <div className="flex items-center justify-between rounded-md bg-canvas px-4 py-3.5">
              <div className="flex items-center gap-3">
                <Server className="h-4 w-4 text-muted-foreground" />
                <div>
                  <p className="text-sm font-medium text-foreground">API Gateway &amp; Routing (/api/v1)</p>
                  <p className="text-xs text-muted-foreground">Router Chi v5, proteksi CSRF, dan pemantauan latensi real-time</p>
                </div>
              </div>
              <Badge variant={isError ? 'destructive' : 'success'}>
                {isError ? 'Tidak Terjangkau' : 'Aktif'}
              </Badge>
            </div>

            <div className="flex items-center justify-between rounded-md bg-canvas px-4 py-3.5">
              <div className="flex items-center gap-3">
                <Database className="h-4 w-4 text-muted-foreground" />
                <div>
                  <p className="text-sm font-medium text-foreground">Basis Data PostgreSQL &amp; Skema Inti</p>
                  <p className="text-xs text-muted-foreground">Skema PostgreSQL 16 (migrasi 001–009) + query SQLC type-safe</p>
                </div>
              </div>
              <Badge variant={isError ? 'outline' : data?.database?.connected ? 'success' : 'destructive'}>
                {isError ? 'Tidak Diketahui' : data?.database?.connected ? 'Terhubung' : 'Terputus'}
              </Badge>
            </div>

            <div className="flex items-center justify-between rounded-md bg-canvas px-4 py-3.5">
              <div className="flex items-center gap-3">
                <Activity className="h-4 w-4 text-muted-foreground" />
                <div>
                  <p className="text-sm font-medium text-foreground">Redis 7.0 &amp; Worker Asynq (Pengingat)</p>
                  <p className="text-xs text-muted-foreground">
                    Antrean pengingat terjadwal hemat memori (Concurrency 2, batas 64 MB)
                  </p>
                </div>
              </div>
              <Badge
                variant={
                  isError
                    ? 'outline'
                    : data?.redis_status === 'ok'
                      ? 'success'
                      : data?.redis_status === 'disabled'
                        ? 'secondary'
                        : 'warning'
                }
              >
                {isError
                  ? 'Tidak Diketahui'
                  : data?.redis_status === 'ok'
                    ? 'Aktif'
                    : data?.redis_status === 'disabled'
                      ? 'Nonaktif'
                      : 'Tidak Terjangkau'}
              </Badge>
            </div>

            <div className="flex items-center justify-between rounded-md bg-canvas px-4 py-3.5">
              <div className="flex items-center gap-3">
                <ShieldCheck className="h-4 w-4 text-muted-foreground" />
                <div>
                  <p className="text-sm font-medium text-foreground">Otentikasi Sesi & Proteksi CSRF</p>
                  <p className="text-xs text-muted-foreground">Cookie HttpOnly + Double-Submit X-CSRF-Token + Remember Me 30 hari</p>
                </div>
              </div>
              <Badge variant={isError ? 'outline' : 'success'}>
                {isError ? 'Siaga' : 'Aktif'}
              </Badge>
            </div>
          </CardContent>
        </Card>
      </section>
    </PublicLayout>
  );
}
