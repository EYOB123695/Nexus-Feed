'use client';

import Link from 'next/link';
import { Zap } from 'lucide-react';
import AccountMenu from '@/components/account/AccountMenu';
import { usePreferences } from '@/hooks/usePreferences';
import { useSession } from '@/hooks/useSession';
import Alerts from './Alerts';
import FeeSettings from './FeeSettings';
import Watchlist from './Watchlist';

function Content() {
  const { data: user, isPending, error } = useSession();
  const { preferences, loadError, saveError, isSaved, update } = usePreferences();

  const problem = error ?? loadError;
  if (problem) return <p role="alert" className="text-rose-400">{problem.message}</p>;
  if (!isPending && !user) {
    return (
      <div>
        <p className="text-gray-400">Sign in to keep a watchlist, use your own fees and set alerts.</p>
        <Link
          href="/login"
          className="mt-6 inline-block rounded-md bg-amber-400 px-5 py-3 text-sm font-semibold text-black hover:bg-amber-300"
        >
          Sign in
        </Link>
      </div>
    );
  }
  if (!preferences) return <p className="text-gray-400">Loading your dashboard...</p>;

  return (
    <>
      {saveError && (
        <p role="alert" className="mb-8 text-sm text-rose-400">
          Your last change was not saved. {saveError.message}
        </p>
      )}
      <div className="grid gap-16 lg:grid-cols-[1fr_20rem]">
        <Watchlist
          symbols={preferences.watchlist}
          feesBps={preferences.fees_bps}
          onChange={(watchlist) => update({ watchlist })}
        />
        <FeeSettings
          feesBps={preferences.fees_bps}
          isSaved={isSaved}
          onSave={(fees_bps) => update({ fees_bps })}
        />
      </div>
      <Alerts />
    </>
  );
}

export default function Dashboard() {
  return (
    <div className="mx-auto max-w-6xl px-5">
      <header className="flex h-16 items-center justify-between gap-4 text-sm">
        <Link href="/" className="flex items-center gap-2 font-semibold text-white">
          <Zap className="h-5 w-5 fill-amber-400 text-amber-400" />
          Nexus-Feed
        </Link>
        <nav className="flex items-center gap-6">
          <Link href="/terminal" className="text-gray-300 hover:text-white">
            Terminal
          </Link>
          <AccountMenu />
        </nav>
      </header>
      <main className="py-10 md:py-14">
        <h1 className="mb-10 font-display text-3xl font-semibold tracking-tight text-white md:text-5xl">
          Your dashboard
        </h1>
        <Content />
      </main>
    </div>
  );
}
