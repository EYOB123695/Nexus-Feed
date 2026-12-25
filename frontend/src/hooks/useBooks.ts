'use client';

import { useState } from 'react';
import { ConsolidatedBook, MarketSymbol } from '@/types/market';
import { useMarketSocket } from './useMarketSocket';

/** Streams the latest book of several markets at once. */
export function useBooks(symbols: MarketSymbol[]) {
  const [books, setBooks] = useState<Partial<Record<string, ConsolidatedBook>>>({});
  const status = useMarketSocket(symbols, (message) => {
    if (message.type !== 'book_update') return;
    const book = message.data as ConsolidatedBook;
    setBooks((previous) => ({ ...previous, [book.symbol]: book }));
  });
  // Books from a dropped connection are stale, so stop showing them.
  return { books: status === 'CONNECTED' ? books : {}, status };
}
