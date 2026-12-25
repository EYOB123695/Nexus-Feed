'use client';

import { useCallback, useState } from 'react';
import { ArbitrageOpportunity, ConsolidatedBook, MarketSymbol, PriceLevel, Trade } from '@/types/market';
import { useMarketSocket } from './useMarketSocket';

// Enough to keep the chart exact between its refreshes.
const MAX_TRADES = 500;
const NO_TRADES: Trade[] = [];

/** Adds the cumulative volume up to each level. */
function withTotals(levels: PriceLevel[] | undefined): PriceLevel[] {
  let runningTotal = 0;
  return (levels ?? []).map((lvl) => {
    runningTotal += lvl.quantity;
    return { ...lvl, total: runningTotal };
  });
}

/** Streams one market's order book and trades, and the arbitrage alerts of every market. */
export function useMarketStream(symbol: MarketSymbol) {
  const [book, setBook] = useState<ConsolidatedBook | null>(null);
  const [arbitrageOpportunities, setArbitrageOpportunities] = useState<ArbitrageOpportunity[]>([]);
  const [trades, setTrades] = useState<Trade[]>([]);
  const [lastTickTime, setLastTickTime] = useState<number | null>(null);

  const connectionStatus = useMarketSocket([symbol], (message) => {
    if (message.type === 'book_update') {
      const update = message.data as ConsolidatedBook;
      if (update.symbol !== symbol) return;
      setBook({ ...update, bids: withTotals(update.bids), asks: withTotals(update.asks) });
      setLastTickTime(Date.now());
    } else if (message.type === 'trades') {
      const added = (message.data as Trade[]).filter((trade) => trade.symbol === symbol).reverse();
      // Trades of the previous market leave as soon as the new one has some.
      setTrades((prev) => [...added, ...prev.filter((trade) => trade.symbol === symbol)].slice(0, MAX_TRADES));
    } else if (message.type === 'arbitrage') {
      setArbitrageOpportunities((prev) => [message.data as ArbitrageOpportunity, ...prev].slice(0, 50));
    }
  });

  const clearArbitrageHistory = useCallback(() => setArbitrageOpportunities([]), []);

  return {
    // Never show the previous market's prices under the new market's name.
    book: book?.symbol === symbol ? book : null,
    /** Newest first. */
    trades: trades[0]?.symbol === symbol ? trades : NO_TRADES,
    arbitrageOpportunities,
    connectionStatus,
    clearArbitrageHistory,
    lastTickTime,
  };
}
