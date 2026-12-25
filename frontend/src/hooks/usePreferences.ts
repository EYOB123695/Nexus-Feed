'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { fetchPreferences, Preferences, savePreferences } from '@/lib/preferences';
import { useSession } from './useSession';

/** The signed-in user's saved settings. They are undefined for visitors and while loading. */
export function usePreferences() {
  const queryClient = useQueryClient();
  const { data: user } = useSession();
  const queryKey = ['preferences', user?.email];

  const { data, error } = useQuery({
    queryKey,
    queryFn: fetchPreferences,
    enabled: !!user,
    staleTime: Infinity,
  });
  const save = useMutation({
    mutationFn: savePreferences,
    // Saves run one at a time, so an older one can never overwrite a newer one.
    scope: { id: 'preferences' },
    // Show the change at once and go back to the saved settings if it fails.
    onMutate: (next) => queryClient.setQueryData(queryKey, next),
    onError: () => queryClient.invalidateQueries({ queryKey }),
  });

  const preferences = user ? data : undefined;
  return {
    preferences,
    loadError: error,
    saveError: save.error,
    isSaved: save.isSuccess,
    update: (changes: Partial<Preferences>) => {
      if (preferences) save.mutate({ ...preferences, ...changes });
    },
  };
}
