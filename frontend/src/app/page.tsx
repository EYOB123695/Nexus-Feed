import Link from 'next/link';
import { ArrowRight, Zap } from 'lucide-react';
import AccountMenu from '@/components/account/AccountMenu';
import DemoVideo from '@/components/landing/DemoVideo';
import Features from '@/components/landing/Features';
import Hero from '@/components/landing/Hero';
import { LiveMarketProvider } from '@/components/landing/LiveMarket';
import Pipeline from '@/components/landing/Pipeline';

const GITHUB_URL = 'https://github.com/EYOB123695/Nexus-Feed';

export default function Home() {
  return (
    <LiveMarketProvider>
      <header className="absolute inset-x-0 top-0 z-10">
        <nav className="max-w-6xl mx-auto px-5 h-16 flex items-center justify-between text-sm">
          <Link href="/" className="flex items-center gap-2 font-semibold text-white">
            <Zap className="w-5 h-5 fill-amber-400 text-amber-400" />
            Nexus-Feed
          </Link>
          <div className="flex items-center gap-6 text-gray-300">
            <a href="#features" className="hidden sm:inline hover:text-white">
              Features
            </a>
            <a href="#how-it-works" className="hidden sm:inline hover:text-white">
              How it works
            </a>
            <a href={GITHUB_URL} className="hover:text-white">
              GitHub
            </a>
            <AccountMenu />
          </div>
        </nav>
      </header>

      <main>
        <Hero />
        <DemoVideo />
        <Features />
        <Pipeline />

        <section className="max-w-6xl mx-auto px-5 py-24 md:py-32">
          <h2 className="font-display text-3xl md:text-5xl font-semibold tracking-tight text-white max-w-2xl text-balance">
            Watch the market for yourself
          </h2>
          <p className="mt-4 text-gray-400">BTC, ETH and SOL, live. No account needed.</p>
          <Link
            href="/terminal"
            className="mt-8 inline-flex items-center gap-2 rounded-md bg-amber-400 px-5 py-3 text-sm font-semibold text-black transition-colors hover:bg-amber-300"
          >
            Open the live terminal
            <ArrowRight className="w-4 h-4" />
          </Link>
        </section>
      </main>

      <footer className="border-t border-gray-800">
        <div className="max-w-6xl mx-auto px-5 py-8 flex flex-wrap justify-between gap-3 text-xs text-gray-500">
          <span>Built with Go, Next.js and Three.js.</span>
          <span>A demonstration project, not trading advice.</span>
        </div>
      </footer>
    </LiveMarketProvider>
  );
}
