import { useQuery } from '@tanstack/react-query';
import { apiRequest } from './client';

export interface HealthPayload {
  status: 'ok' | 'degraded';
  database: {
    connected: boolean;
    latency_ms: number;
  };
  redis_status?: 'ok' | 'disabled' | 'unreachable';
  redis?: {
    status: 'ok' | 'disabled' | 'unreachable';
    latency_ms: number;
  };
  version: string;
  uptime_seconds: number;
  timestamp: string;
}

export function useHealthStatus() {
  return useQuery<HealthPayload>({
    queryKey: ['health'],
    queryFn: () => apiRequest<HealthPayload>('/health'),
    retry: 1,
    refetchInterval: 30_000,
  });
}
