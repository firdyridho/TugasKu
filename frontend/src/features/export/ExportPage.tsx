import { useState } from 'react';
import { Check, Download, FileSpreadsheet, Layers, Table2 } from 'lucide-react';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import {
  downloadCSVFile,
  type ExportScope,
  useExportSummary,
} from '@/lib/api/export';
import { cn } from '@/lib/utils';

export function ExportPage() {
  const { data: summary, isLoading } = useExportSummary();
  const [selectedScope, setSelectedScope] = useState<ExportScope>('all');
  const [downloading, setDownloading] = useState(false);

  const selectedScopeInfo = summary?.scopes.find((s) => s.scope === selectedScope);

  const handleDownload = async () => {
    setDownloading(true);
    try {
      const filename = await downloadCSVFile(selectedScope);
      toast.success(`Berhasil mengunduh ${filename}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mengekspor data CSV.');
    } finally {
      setDownloading(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="font-display text-3xl text-ink">Ekspor Data CSV</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Unduh salinan jadwal, tugas, organisasi, rutinitas, dan kebiasaan dalam format CSV (UTF-8 BOM, siap dibuka rapi di Microsoft Excel &amp; Google Sheets).
          </p>
        </div>

        <Button
          type="button"
          disabled={downloading || isLoading}
          onClick={() => void handleDownload()}
          className="shrink-0"
        >
          <Download className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
          <span>{downloading ? 'Menyiapkan CSV...' : 'Unduh CSV Sekarang'}</span>
        </Button>
      </div>

      {isLoading || !summary ? (
        <div className="space-y-4">
          <Skeleton className="h-32 w-full rounded-xl" />
          <Skeleton className="h-64 w-full rounded-xl" />
        </div>
      ) : (
        <>
          {/* Category Breakdown Summary */}
          <Card>
            <CardHeader className="pb-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <CardTitle className="flex items-center gap-2 text-base">
                    <Layers className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                    <span>Ringkasan Record per Kategori</span>
                  </CardTitle>
                  <CardDescription>
                    Total data aktif milik akunmu yang siap diekspor saat ini.
                  </CardDescription>
                </div>
                <Badge variant="outline" className="font-mono text-xs tabular-nums">
                  {summary.total_records} total record
                </Badge>
              </div>
            </CardHeader>
            <CardContent>
              {summary.categories.length === 0 ? (
                <p className="py-4 text-sm text-ink-secondary">
                  Belum ada data aktif yang tercatat untuk diekspor.
                </p>
              ) : (
                <div className="flex flex-wrap gap-2">
                  {summary.categories.map((cat) => (
                    <div
                      key={cat.category_name}
                      className="inline-flex items-center gap-2 rounded-lg border border-subtle bg-canvas/60 px-3 py-2 text-sm"
                    >
                      <span
                        className="h-2.5 w-2.5 rounded-full"
                        style={{ backgroundColor: cat.color_hex }}
                      />
                      <span className="font-medium text-ink">{cat.category_name}</span>
                      <span className="font-mono text-xs font-semibold tabular-nums text-ink-secondary">
                        {cat.count}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          {/* 8 Scope Selector Grid */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-base">
                <FileSpreadsheet className="h-4 w-4 text-burgundy" strokeWidth={1.75} />
                <span>Pilih Cakupan Data (8 Scope)</span>
              </CardTitle>
              <CardDescription>
                Pilih satu cakupan ekspor. Angka menunjukkan jumlah baris data yang akan ditulis ke berkas CSV.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-4">
                {summary.scopes.map((sc) => {
                  const active = sc.scope === selectedScope;
                  return (
                    <button
                      key={sc.scope}
                      type="button"
                      onClick={() => setSelectedScope(sc.scope)}
                      className={cn(
                        'flex flex-col justify-between rounded-lg border p-3.5 text-left transition-colors duration-150',
                        active
                          ? 'border-burgundy bg-burgundy/10'
                          : 'border-subtle bg-canvas/40 hover:bg-canvas',
                      )}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="text-sm font-semibold text-ink">{sc.label}</span>
                        {active && <Check className="h-4 w-4 shrink-0 text-burgundy" strokeWidth={2} />}
                      </div>
                      <div className="mt-3 flex items-center justify-between">
                        <span className="font-mono text-[11px] text-ink-secondary">
                          {sc.scope}
                        </span>
                        <span className="font-mono text-sm font-semibold tabular-nums text-burgundy">
                          {sc.count}
                        </span>
                      </div>
                    </button>
                  );
                })}
              </div>

              <div className="flex flex-col gap-3 rounded-lg border border-subtle bg-canvas/50 p-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                  <p className="text-sm font-medium text-ink">
                    Cakupan terpilih: <strong>{selectedScopeInfo?.label}</strong>
                  </p>
                  <p className="font-mono text-xs tabular-nums text-ink-secondary">
                    Estimasi baris: {selectedScopeInfo?.count ?? 0} record
                  </p>
                </div>
                <Button
                  type="button"
                  disabled={downloading}
                  onClick={() => void handleDownload()}
                >
                  <Download className="mr-1.5 h-4 w-4" strokeWidth={1.75} />
                  <span>{downloading ? 'Mengunduh...' : 'Unduh CSV'}</span>
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* 8 Standard Columns Schema Preview */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-base">
                <Table2 className="h-4 w-4 text-gold" strokeWidth={1.75} />
                <span>Struktur 8 Kolom Standar CSV</span>
              </CardTitle>
              <CardDescription>
                Encoding UTF-8 dengan Byte Order Mark (<span className="font-mono">EF BB BF</span>) untuk kompatibilitas Excel otomatis.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="overflow-x-auto rounded-lg border border-subtle">
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-subtle bg-canvas font-semibold text-ink">
                    <tr>
                      {summary.columns.map((col) => (
                        <th key={col} className="whitespace-nowrap px-3 py-2.5">
                          {col}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="bg-surface text-ink-secondary">
                    <tr>
                      <td className="whitespace-nowrap px-3 py-2 font-medium text-ink">Kuliah</td>
                      <td className="whitespace-nowrap px-3 py-2">Contoh Judul Entri</td>
                      <td className="whitespace-nowrap px-3 py-2">Mata Kuliah / Tugas</td>
                      <td className="whitespace-nowrap px-3 py-2 font-mono tabular-nums">2026-12-30</td>
                      <td className="whitespace-nowrap px-3 py-2 font-mono tabular-nums">08:00 - 09:40</td>
                      <td className="whitespace-nowrap px-3 py-2">Gedung C R.302</td>
                      <td className="whitespace-nowrap px-3 py-2 font-mono">active</td>
                      <td className="whitespace-nowrap px-3 py-2">Catatan atau prioritas</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}
