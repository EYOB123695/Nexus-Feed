'use client';

import { useQuery } from '@tanstack/react-query';
import { fetchTelemetry } from '@/lib/api';

/** Engine and feed measurements, refreshed every second. */
export function useTelemetry() {
  return useQuery({
    queryKey: ['system-telemetry'],
    queryFn: fetchTelemetry,
    refetchInterval: 1000,
    retry: false,
  });
}
