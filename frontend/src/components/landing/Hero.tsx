'use client';

import dynamic from 'next/dynamic';
import Link from 'next/link';
import { ArrowRight, Play } from 'lucide-react';
import { useLiveBook } from './LiveMarket';

const MarketScene = dynamic(() => import('./MarketScene'), { ssr: false });

const formatPrice = (value: number) =>
  value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export default function Hero() {
  const book = useLiveBook();

  return (
    <section className="relative min-h-[max(100svh,640px)] flex flex-col justify-end md:justify-center overflow-hidden">
      <MarketScene />
      <div className="absolute inset-0 pointer-events-none bg-gradient-to-t from-[#080B10] from-45% via-[#080B10]/70 via-65% to-transparent md:bg-gradient-to-r md:from-20% md:via-[#080B10]/65 md:via-50%" />
      <div className="absolute inset-x-0 bottom-0 h-40 pointer-events-none bg-gradient-to-t from-[#080B10] to-transparent" />

      <div className="relative w-full max-w-6xl mx-auto px-5 pt-24 pb-14 md:py-24">
        <h1 className="font-display text-[clamp(2.05rem,6.2vw,4.75rem)] leading-[1.02] font-semibold tracking-tight text-white">
          <span className="block">Two exchanges.</span>
          <span className="block">One honest price.</span>
        </h1>
        <p className="mt-6 max-w-lg text-base md:text-lg leading-relaxed text-gray-300">
          Nexus-Feed merges live Binance and Coinbase quotes into one order book, then shows what a
          trade between them would really earn after currency conversion and fees.
        </p>

        <div className="mt-8 flex flex-wrap gap-3">
          <Link
            href="/terminal"
            className="inline-flex items-center gap-2 rounded-md bg-amber-400 px-5 py-3 text-sm font-semibold text-black transition-colors hover:bg-amber-300"
          >
            Open the live terminal
            <ArrowRight className="w-4 h-4" />
          </Link>
          <a
            href="#demo"
            className="inline-flex items-center gap-2 rounded-md border border-gray-600 bg-[#080B10]/60 px-5 py-3 text-sm font-semibold text-white transition-colors hover:border-gray-400"
          >
            <Play className="w-4 h-4" />
            Watch the demo
          </a>
        </div>

        <div className="mt-10 font-mono text-xs text-gray-400 flex flex-wrap items-center gap-x-6 gap-y-2 min-h-5">
          {book ? (
            <>
              <span className="text-gray-200">BTC-USDT, live</span>
              <span>
                Bid <span className="text-emerald-400">{formatPrice(book.best_bid)}</span>
              </span>
              <span>
                Ask <span className="text-rose-400">{formatPrice(book.best_ask)}</span>
              </span>
            </>
          ) : (
            <span>Connecting to the live feed...</span>
          )}
        </div>
        <p className="mt-2 text-xs text-gray-400 max-w-md">
          Each row is one moment. Green bars are bids, red bars are asks, and height is the size
          quoted. Grey rows are placeholders, not market data.
        </p>
      </div>
    </section>
  );
}
