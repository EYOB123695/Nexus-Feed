'use client';

import { useEffect, useState, useSyncExternalStore } from 'react';
import dynamic from 'next/dynamic';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { Eye, EyeOff, Zap } from 'lucide-react';
import { LiveMarketProvider } from '@/components/landing/LiveMarket';
import { useAuthenticate, useSession } from '@/hooks/useSession';
import { AuthAction } from '@/lib/auth';

const MarketScene = dynamic(() => import('@/components/landing/MarketScene'), { ssr: false });

const COPY = {
  login: {
    title: 'Sign in',
    submit: 'Sign in',
    busy: 'Signing in...',
    other: { text: 'New here?', label: 'Create an account', href: '/signup' },
  },
  signup: {
    title: 'Create your account',
    submit: 'Create account',
    busy: 'Creating account...',
    other: { text: 'Already have an account?', label: 'Sign in', href: '/login' },
  },
};

const WIDE = '(min-width: 768px)';

/** Avoids downloading the 3D scene on phones, where the form fills the screen. */
function useIsWide() {
  return useSyncExternalStore(
    (onChange) => {
      const query = window.matchMedia(WIDE);
      query.addEventListener('change', onChange);
      return () => query.removeEventListener('change', onChange);
    },
    () => window.matchMedia(WIDE).matches,
    () => false,
  );
}

const inputClass =
  'mt-1.5 w-full rounded-md border border-gray-700 bg-[#0B0E14] px-3.5 py-3 text-base text-white outline-none focus-visible:border-amber-400 focus-visible:ring-1 focus-visible:ring-amber-400';

export default function AuthPage({ action }: { action: AuthAction }) {
  const router = useRouter();
  const { data: user } = useSession();
  const { mutate, isPending, error } = useAuthenticate(action);
  const [showPassword, setShowPassword] = useState(false);
  const isWide = useIsWide();
  const copy = COPY[action];

  // Covers both a successful sign-in and opening this page while already signed in.
  useEffect(() => {
    if (user) router.replace('/dashboard');
  }, [user, router]);

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    mutate({ email: String(form.get('email')), password: String(form.get('password')) });
  };

  return (
    <main className="relative min-h-svh overflow-hidden flex flex-col">
      {isWide && (
        <LiveMarketProvider>
          <MarketScene />
        </LiveMarketProvider>
      )}
      <div className="absolute inset-0 pointer-events-none bg-gradient-to-r from-[#080B10] from-35% via-[#080B10]/75 via-55% to-transparent" />

      <div className="relative w-full max-w-6xl mx-auto px-5 flex-1 flex flex-col">
        <Link href="/" className="h-16 flex items-center gap-2 text-sm font-semibold text-white w-fit">
          <Zap className="w-5 h-5 fill-amber-400 text-amber-400" />
          Nexus-Feed
        </Link>

        <div className="flex-1 flex items-center py-10">
          <div className="w-full max-w-sm">
            <h1 className="font-display text-3xl md:text-4xl font-semibold tracking-tight text-white">
              {copy.title}
            </h1>

            <form onSubmit={handleSubmit} className="mt-8 space-y-5">
              <label className="block text-sm text-gray-300">
                Email
                <input
                  className={inputClass}
                  type="email"
                  name="email"
                  autoComplete="email"
                  maxLength={254}
                  required
                />
              </label>

              <div>
                <label htmlFor="password" className="block text-sm text-gray-300">
                  Password
                </label>
                <div className="relative">
                  <input
                    id="password"
                    className={`${inputClass} pr-12`}
                    type={showPassword ? 'text' : 'password'}
                    name="password"
                    autoComplete={action === 'signup' ? 'new-password' : 'current-password'}
                    minLength={action === 'signup' ? 8 : undefined}
                    maxLength={128}
                    aria-describedby={action === 'signup' ? 'password-hint' : undefined}
                    required
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword((shown) => !shown)}
                    aria-label={showPassword ? 'Hide password' : 'Show password'}
                    className="absolute right-1 top-2.5 p-2.5 text-gray-400 hover:text-white"
                  >
                    {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  </button>
                </div>
                {action === 'signup' && (
                  <p id="password-hint" className="mt-1.5 text-xs text-gray-400">
                    At least 8 characters.
                  </p>
                )}
              </div>

              <p role="alert" className="text-sm text-rose-400 empty:hidden">
                {error?.message}
              </p>

              <button
                type="submit"
                disabled={isPending}
                className="w-full rounded-md bg-amber-400 px-5 py-3 text-sm font-semibold text-black transition-colors hover:bg-amber-300 disabled:opacity-60"
              >
                {isPending ? copy.busy : copy.submit}
              </button>
            </form>

            <p className="mt-6 text-sm text-gray-400">
              {copy.other.text}{' '}
              <Link href={copy.other.href} className="text-white underline underline-offset-4 hover:text-amber-300">
                {copy.other.label}
              </Link>
            </p>
            <p className="mt-3 text-sm text-gray-400">
              Just looking?{' '}
              <Link href="/terminal" className="text-white underline underline-offset-4 hover:text-amber-300">
                Open the terminal without an account
              </Link>
            </p>
          </div>
        </div>
      </div>
    </main>
  );
}
