'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { createAlert, deleteAlert, fetchAlerts } from '@/lib/alerts';
import { useSession } from './useSession';

const POLL_MS = 3000;

/** The signed-in user's alerts. They are undefined for visitors and while loading. */
export function useAlerts() {
  const queryClient = useQueryClient();
  const { data: user } = useSession();
  const queryKey = ['alerts', user?.email];
  const refresh = () => queryClient.invalidateQueries({ queryKey });

  const { data, error } = useQuery({
    queryKey,
    queryFn: fetchAlerts,
    enabled: !!user,
    // The server watches the market, so only ask again while something can still trigger.
    refetchInterval: ({ state }) => (state.data?.some((alert) => !alert.triggered_at) ? POLL_MS : false),
  });

  return {
    alerts: user ? data : undefined,
    loadError: error,
    create: useMutation({ mutationFn: createAlert, onSuccess: refresh }),
    remove: useMutation({ mutationFn: deleteAlert, onSettled: refresh }),
  };
}
