'use client';

import { createContext, useContext } from 'react';
import { useMarketStream } from '@/hooks/useMarketStream';
import { ConsolidatedBook } from '@/types/market';

const LiveBookContext = createContext<ConsolidatedBook | null>(null);

/** Shares one live BTC-USDT stream with every section of the home page. */
export function LiveMarketProvider({ children }: { children: React.ReactNode }) {
  const { book, connectionStatus } = useMarketStream('BTC-USDT');
  // A book from a dropped connection is stale, so stop showing it.
  const liveBook = connectionStatus === 'CONNECTED' ? book : null;
  return <LiveBookContext.Provider value={liveBook}>{children}</LiveBookContext.Provider>;
}

/** The current live book, or null while the backend is unreachable. */
export const useLiveBook = () => useContext(LiveBookContext);
