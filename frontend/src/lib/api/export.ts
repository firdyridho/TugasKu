import { useQuery } from '@tanstack/react-query';
import { topProgressTracker } from '@/components/common/TopProgressLine';
import { apiRequest, getApiBaseUrl } from './client';

export type ExportScope =
  | 'all'
  | 'tasks'
  | 'courses'
  | 'course_tasks'
  | 'org_tasks'
  | 'org_agendas'
  | 'weekly_routines'
  | 'habits';

export interface ScopeCountDTO {
  scope: ExportScope;
  label: string;
  count: number;
}

export interface CategoryCountDTO {
  category_name: string;
  color_hex: string;
  count: number;
}

export interface ExportSummaryDTO {
  total_records: number;
  columns: string[];
  scopes: ScopeCountDTO[];
  categories: CategoryCountDTO[];
}

export const EXPORT_SUMMARY_KEY = ['export', 'csv', 'summary'] as const;

export function useExportSummary() {
  return useQuery<ExportSummaryDTO>({
    queryKey: EXPORT_SUMMARY_KEY,
    queryFn: () => apiRequest<ExportSummaryDTO>('/export/csv/summary'),
  });
}

export async function downloadCSVFile(scope: ExportScope): Promise<string> {
  topProgressTracker.start();
  try {
    const res = await fetch(
      `${getApiBaseUrl()}/export/csv?scope=${encodeURIComponent(scope)}`,
      {
        method: 'GET',
        credentials: 'include',
      },
    );
    if (!res.ok) {
      throw new Error('Gagal mengunduh berkas CSV.');
    }

    const disposition = res.headers.get('Content-Disposition') ?? '';
    const match = disposition.match(/filename="?([^"]+)"?/i);
    const filename = match?.[1] ?? `pleriva-export-${scope}.csv`;

    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);

    return filename;
  } finally {
    topProgressTracker.done();
  }
}
