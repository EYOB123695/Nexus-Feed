'use client';

import { useCallback, useState } from 'react';
import { ArbitrageOpportunity, ConsolidatedBook, MarketSymbol, PriceLevel } from '@/types/market';
import { useMarketSocket } from './useMarketSocket';

/** Adds the cumulative volume up to each level. */
function withTotals(levels: PriceLevel[] | undefined): PriceLevel[] {
  let runningTotal = 0;
  return (levels ?? []).map((lvl) => {
    runningTotal += lvl.quantity;
    return { ...lvl, total: runningTotal };
  });
}

/** Streams one market's order book and the arbitrage alerts of every market. */
export function useMarketStream(symbol: MarketSymbol) {
  const [book, setBook] = useState<ConsolidatedBook | null>(null);
  const [arbitrageOpportunities, setArbitrageOpportunities] = useState<ArbitrageOpportunity[]>([]);
  const [lastTickTime, setLastTickTime] = useState<number | null>(null);

  const connectionStatus = useMarketSocket([symbol], (message) => {
    if (message.type === 'book_update') {
      const update = message.data as ConsolidatedBook;
      if (update.symbol !== symbol) return;
      setBook({ ...update, bids: withTotals(update.bids), asks: withTotals(update.asks) });
      setLastTickTime(Date.now());
    } else if (message.type === 'arbitrage') {
      setArbitrageOpportunities((prev) => [message.data as ArbitrageOpportunity, ...prev].slice(0, 50));
    }
  });

  const clearArbitrageHistory = useCallback(() => setArbitrageOpportunities([]), []);

  return {
    // Never show the previous market's prices under the new market's name.
    book: book?.symbol === symbol ? book : null,
    arbitrageOpportunities,
    connectionStatus,
    clearArbitrageHistory,
    lastTickTime,
  };
}
