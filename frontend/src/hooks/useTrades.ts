'use client';

import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { fetchRecentTrades } from '@/lib/api';
import { MarketSymbol, Trade } from '@/types/market';

/** Joins the live trades with those that happened just before the page opened, newest first. */
export function useTrades(symbol: MarketSymbol, liveTrades: Trade[]): Trade[] {
  const { data: earlier } = useQuery({
    queryKey: ['recent-trades', symbol],
    queryFn: () => fetchRecentTrades(symbol),
    // Load again on every visit, but never refresh, because live trades take over.
    staleTime: Infinity,
    gcTime: 0,
  });

  return useMemo(() => {
    const live = new Set(liveTrades.map((trade) => trade.exchange + trade.id));
    const missing = (earlier ?? []).filter((trade) => !live.has(trade.exchange + trade.id));
    return [...liveTrades, ...missing.reverse()];
  }, [earlier, liveTrades]);
}
