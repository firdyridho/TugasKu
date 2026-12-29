import { topProgressTracker } from '@/components/common/TopProgressLine';

export interface FieldError {
  field: string;
  message: string;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  details?: FieldError[];
}

export class ApiError extends Error {
  status: number;
  code: string;
  details: FieldError[];

  constructor(status: number, body: ApiErrorBody) {
    super(body.message);
    this.name = 'ApiError';
    this.status = status;
    this.code = body.code;
    this.details = body.details ?? [];
  }
}

export interface ApiMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
}

interface DataEnvelope<T> {
  data: T;
  meta?: ApiMeta;
}

interface ErrorEnvelope {
  error: ApiErrorBody;
}

function getCookie(name: string): string | null {
  if (typeof document === 'undefined') return null;
  const match = document.cookie
    .split('; ')
    .find((row) => row.startsWith(`${name}=`));
  return match ? decodeURIComponent(match.split('=')[1] ?? '') : null;
}

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? '/api/v1').replace(/\/$/, '');

export function getApiBaseUrl(): string {
  return API_BASE;
}

let csrfPromise: Promise<string> | null = null;
let cachedCsrfToken: string | null = null;

export async function ensureCsrfToken(): Promise<string> {
  const existing = getCookie('pleriva_csrf') ?? cachedCsrfToken;
  if (existing) return existing;

  if (!csrfPromise) {
    csrfPromise = fetch(`${API_BASE}/auth/csrf`, {
      method: 'GET',
      credentials: 'include',
    })
      .then(async (res) => {
        if (!res.ok) {
          throw new Error('Gagal mengambil token CSRF.');
        }
        const json = (await res.json()) as DataEnvelope<{ csrf_token: string }>;
        cachedCsrfToken = json.data.csrf_token;
        return json.data.csrf_token;
      })
      .finally(() => {
        csrfPromise = null;
      });
  }

  return csrfPromise;
}

async function executeFetch<T>(
  path: string,
  options: RequestInit = {},
): Promise<DataEnvelope<T>> {
  const method = (options.method ?? 'GET').toUpperCase();
  const isMutation = !['GET', 'HEAD', 'OPTIONS'].includes(method);

  if (isMutation) {
    topProgressTracker.start();
  }

  try {
    const headers = new Headers(options.headers);
    if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }

    if (isMutation) {
      const csrfToken = await ensureCsrfToken();
      headers.set('X-CSRF-Token', csrfToken);
    }

    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      method,
      headers,
      credentials: 'include',
    });

    if (response.status === 204) {
      return { data: undefined as T };
    }

    const text = await response.text();
    const parsed = text ? JSON.parse(text) : null;

    if (!response.ok) {
      const errBody: ApiErrorBody = (parsed as ErrorEnvelope | null)?.error ?? {
        code: 'HTTP_ERROR',
        message: 'Terjadi kesalahan pada server.',
      };
      throw new ApiError(response.status, errBody);
    }

    return parsed as DataEnvelope<T>;
  } finally {
    if (isMutation) {
      topProgressTracker.done();
    }
  }
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const envelope = await executeFetch<T>(path, options);
  return envelope.data;
}

export async function apiRequestWithMeta<T>(
  path: string,
  options: RequestInit = {},
): Promise<{ data: T; meta: ApiMeta }> {
  const envelope = await executeFetch<T>(path, options);
  return {
    data: envelope.data,
    meta: envelope.meta ?? { page: 1, per_page: 20, total: 0, total_pages: 0 },
  };
}

export async function uploadWithProgress<T>(
  path: string,
  method: 'POST' | 'PATCH',
  formData: FormData,
  onProgress?: (percent: number) => void,
  signal?: AbortSignal,
): Promise<T> {
  topProgressTracker.start();
  try {
    const csrfToken = await ensureCsrfToken();

    return await new Promise<T>((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhr.open(method, `${API_BASE}${path}`, true);
      xhr.withCredentials = true;
      xhr.setRequestHeader('X-CSRF-Token', csrfToken);

      xhr.upload.onprogress = (event) => {
        if (event.lengthComputable && onProgress) {
          onProgress(Math.min(100, Math.round((event.loaded / event.total) * 100)));
        }
      };

      const onAbort = () => xhr.abort();
      if (signal) {
        if (signal.aborted) {
          xhr.abort();
          reject(new DOMException('Unggahan dibatalkan.', 'AbortError'));
          return;
        }
        signal.addEventListener('abort', onAbort, { once: true });
      }

      xhr.onload = () => {
        signal?.removeEventListener('abort', onAbort);
        let parsed: DataEnvelope<T> | ErrorEnvelope | null = null;
        try {
          parsed = xhr.responseText ? (JSON.parse(xhr.responseText) as DataEnvelope<T> | ErrorEnvelope) : null;
        } catch {
          parsed = null;
        }

        if (xhr.status >= 200 && xhr.status < 300 && parsed && 'data' in parsed) {
          resolve(parsed.data);
          return;
        }

        const errBody: ApiErrorBody =
          parsed && 'error' in parsed
            ? parsed.error
            : {
                code: xhr.status === 413 ? 'FILE_TOO_LARGE' : 'UPLOAD_ERROR',
                message:
                  xhr.status === 413
                    ? 'Ukuran berkas melebihi batas maksimal 25 MB.'
                    : 'Gagal mengunggah berkas ke server.',
              };
        reject(new ApiError(xhr.status || 500, errBody));
      };

      xhr.onerror = () => {
        signal?.removeEventListener('abort', onAbort);
        reject(
          new ApiError(0, {
            code: 'NETWORK_ERROR',
            message: 'Koneksi jaringan terputus saat mengunggah.',
          }),
        );
      };

      xhr.onabort = () => {
        signal?.removeEventListener('abort', onAbort);
        reject(new DOMException('Unggahan dibatalkan.', 'AbortError'));
      };

      xhr.send(formData);
    });
  } finally {
    topProgressTracker.done();
  }
}
