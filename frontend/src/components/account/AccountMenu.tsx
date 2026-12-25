'use client';

import Link from 'next/link';
import { useLogOut, useSession } from '@/hooks/useSession';

/** Shows a sign-in link to visitors, and the dashboard link with a sign-out button to members. */
export default function AccountMenu() {
  const { data: user, isPending } = useSession();
  const logOut = useLogOut();

  if (isPending) return <span className="w-14" aria-hidden="true" />;

  if (!user) {
    return (
      <Link href="/login" className="text-sm font-medium text-white hover:text-amber-300">
        Sign in
      </Link>
    );
  }
  return (
    <div className="flex items-center gap-3 text-sm">
      <Link href="/dashboard" title={user.email} className="font-medium text-white hover:text-amber-300">
        Dashboard
      </Link>
      <button
        type="button"
        onClick={() => logOut.mutate()}
        disabled={logOut.isPending}
        className="whitespace-nowrap text-gray-400 hover:text-white disabled:opacity-60"
      >
        {logOut.isError ? 'Sign out failed. Retry' : 'Sign out'}
      </button>
    </div>
  );
}
