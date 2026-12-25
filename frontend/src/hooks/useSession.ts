'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AuthAction, authenticate, fetchSession, logOut } from '@/lib/auth';

const SESSION_KEY = ['session'];

/** The signed-in user. It is null for visitors and undefined while loading. */
export function useSession() {
  return useQuery({ queryKey: SESSION_KEY, queryFn: fetchSession, staleTime: 60_000 });
}

export function useAuthenticate(action: AuthAction) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) =>
      authenticate(action, email, password),
    onSuccess: (user) => queryClient.setQueryData(SESSION_KEY, user),
  });
}

export function useLogOut() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: logOut,
    onSuccess: () => queryClient.setQueryData(SESSION_KEY, null),
  });
}
