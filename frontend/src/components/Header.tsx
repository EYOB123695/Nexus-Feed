'use client';

import React from 'react';
import Link from 'next/link';
import AccountMenu from '@/components/account/AccountMenu';
import { useTelemetry } from '@/hooks/useTelemetry';
import { EXCHANGES, STATUS_DOT, STATUS_LABEL } from '@/lib/exchanges';
import { ConnectionStatus, MarketSymbol, SYMBOLS } from '@/types/market';
import { Radio, Zap } from 'lucide-react';

interface HeaderProps {
  activeSymbol: MarketSymbol;
  onSelectSymbol: (symbol: MarketSymbol) => void;
  connectionStatus: ConnectionStatus;
}

export default function Header({
  activeSymbol,
  onSelectSymbol,
  connectionStatus,
}: HeaderProps) {
  const { data: telemetry, isError } = useTelemetry();
  const feeds = isError ? undefined : telemetry?.feeds;

  return (
    <header className="border-b border-gray-800 bg-[#0B0E14]/95 backdrop-blur-md sticky top-0 z-50 px-4 py-2.5">
      <div className="max-w-[1920px] mx-auto flex flex-wrap items-center justify-between gap-x-4 gap-y-2.5">
        
        {/* 1. LEFT SECTION: BRANDING & SYMBOL SELECTOR */}
        <div className="contents sm:flex sm:items-center sm:gap-5">
          {/* Logo */}
          <Link href="/" className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-tr from-emerald-500 to-cyan-500 flex items-center justify-center shadow-lg shadow-emerald-500/20">
              <Zap className="w-5 h-5 text-black fill-black" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <span className="font-bold text-base tracking-wider text-white">
                  NEXUS<span className="text-emerald-400">FEED</span>
                </span>
                <span className="hidden sm:inline text-[10px] font-mono uppercase bg-emerald-950/80 text-emerald-400 border border-emerald-800/60 px-1.5 py-0.5 rounded font-semibold">
                  HFT Engine
                </span>
              </div>
              <p className="hidden sm:block text-[10px] text-gray-400">Cross-Exchange Market Arbitrage</p>
            </div>
          </Link>

          <div className="h-6 w-px bg-gray-800 hidden sm:block" />

          {/* Symbol Switcher Tabs */}
          <div className="order-last w-full sm:order-none sm:w-auto flex items-center bg-gray-900/90 p-1 rounded-lg border border-gray-800/80">
            {SYMBOLS.map((sym) => {
              const isActive = activeSymbol === sym;
              return (
                <button
                  key={sym}
                  type="button"
                  suppressHydrationWarning
                  onClick={() => onSelectSymbol(sym)}
                  className={`flex-1 whitespace-nowrap px-3 py-2 sm:py-1 rounded-md text-xs font-mono font-semibold transition-all duration-150 ${
                    isActive
                      ? 'bg-emerald-500 text-black shadow-md shadow-emerald-500/20 font-bold'
                      : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/50'
                  }`}
                >
                  {sym}
                </button>
              );
            })}
          </div>
        </div>

        {/* 2. RIGHT SECTION: EXCHANGE STATUS BADGES & WEBSOCKET STATUS */}
        <div className="flex items-center gap-4">
          
          {/* Exchange Feed Status Pills */}
          <div className="hidden md:flex items-center gap-1.5 text-[11px] font-mono">
            {EXCHANGES.map(({ id, name, color }) => {
              const status = feeds?.find((feed) => feed.exchange === id)?.status;
              return (
                <span key={id} className={`flex items-center gap-1.5 px-2 py-0.5 rounded border border-gray-800 ${color}`}>
                  <span className={`w-1.5 h-1.5 rounded-full ${status ? STATUS_DOT[status] : 'bg-gray-600'}`} />
                  {name} ({status ? STATUS_LABEL[status] : 'Unknown'})
                </span>
              );
            })}
          </div>

          <div className="h-5 w-px bg-gray-800 hidden md:block" />

          {/* WebSocket Connection Status Pill */}
          <div
            className={`flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-mono font-medium border ${
              connectionStatus === 'CONNECTED'
                ? 'bg-emerald-950/60 text-emerald-400 border-emerald-700/50'
                : connectionStatus === 'CONNECTING'
                ? 'bg-yellow-950/60 text-yellow-400 border-yellow-700/50'
                : 'bg-rose-950/60 text-rose-400 border-rose-700/50'
            }`}
          >
            <Radio
              className={`w-3.5 h-3.5 ${
                connectionStatus === 'CONNECTED' ? 'animate-pulse text-emerald-400' : ''
              }`}
            />
            <span className="hidden sm:inline">{connectionStatus}</span>
          </div>

          <AccountMenu />

        </div>

      </div>
    </header>
  );
}
