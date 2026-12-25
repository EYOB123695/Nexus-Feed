'use client';

import Link from 'next/link';
import { ArrowUpRight, Plus, X } from 'lucide-react';
import { useBooks } from '@/hooks/useBooks';
import { bestRoute } from '@/lib/arbitrage';
import { EXCHANGES } from '@/lib/exchanges';
import { formatPct, formatPrice } from '@/lib/format';
import { FeesBps } from '@/lib/preferences';
import { ConsolidatedBook, MarketSymbol, SYMBOLS } from '@/types/market';

const exchangeName = (id: string) => EXCHANGES.find((exchange) => exchange.id === id)?.name ?? id;

interface RowProps {
  symbol: MarketSymbol;
  book: ConsolidatedBook | undefined;
  feesBps: FeesBps;
  onRemove: () => void;
}

function Row({ symbol, book, feesBps, onRemove }: RowProps) {
  const route = book && bestRoute(book, feesBps);
  return (
    <li className="grid grid-cols-[1fr_auto] items-center gap-x-6 gap-y-3 border-t border-gray-800 py-5 md:grid-cols-[8rem_1fr_1.4fr_auto]">
      <h3 className="font-semibold text-white">{symbol.replace('-', ' / ')}</h3>
      <p className="text-right font-mono text-2xl tabular-nums text-white md:text-left">
        {formatPrice(book?.mid_price)}
      </p>
      <p className="text-sm text-gray-400">
        {route ? (
          <>
            Buy {exchangeName(route.buy_exchange)}, sell {exchangeName(route.sell_exchange)}{' '}
            <span
              className={`font-mono tabular-nums ${route.profit_pct > 0 ? 'text-emerald-400' : 'text-rose-400'}`}
            >
              {formatPct(route.profit_pct)}
            </span>
          </>
        ) : (
          'Waiting for both exchanges'
        )}
      </p>
      <div className="flex items-center justify-end gap-1">
        <Link
          href={`/terminal?symbol=${symbol}`}
          className="flex items-center gap-1 rounded-md px-2.5 py-2 text-sm font-medium text-white hover:text-amber-300"
        >
          Open
          <ArrowUpRight className="h-4 w-4" />
        </Link>
        <button
          type="button"
          onClick={onRemove}
          aria-label={`Remove ${symbol} from your watchlist`}
          className="rounded-md p-2.5 text-gray-500 hover:text-white"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
    </li>
  );
}

interface WatchlistProps {
  symbols: MarketSymbol[];
  feesBps: FeesBps;
  onChange: (symbols: MarketSymbol[]) => void;
}

export default function Watchlist({ symbols, feesBps, onChange }: WatchlistProps) {
  const { books } = useBooks(symbols);
  const available = SYMBOLS.filter((symbol) => !symbols.includes(symbol));

  return (
    <section>
      <h2 className="font-display text-2xl font-semibold text-white">Watchlist</h2>
      <p className="mt-2 text-sm text-gray-400">Live mid price in USDT, and the best trade after your fees.</p>
      <ul className="mt-5 border-b border-gray-800">
        {symbols.map((symbol) => (
          <Row
            key={symbol}
            symbol={symbol}
            book={books[symbol]}
            feesBps={feesBps}
            onRemove={() => onChange(symbols.filter((other) => other !== symbol))}
          />
        ))}
        {symbols.length === 0 && (
          <li className="border-t border-gray-800 py-8 text-gray-400">Add a market to start watching it.</li>
        )}
      </ul>
      {available.length > 0 && (
        <div className="mt-4 flex flex-wrap gap-2">
          {available.map((symbol) => (
            <button
              key={symbol}
              type="button"
              onClick={() => onChange([...symbols, symbol])}
              className="flex items-center gap-1.5 rounded-md border border-gray-700 px-3 py-2 text-sm text-gray-200 hover:border-gray-500"
            >
              <Plus className="h-4 w-4" />
              {symbol.replace('-', ' / ')}
            </button>
          ))}
        </div>
      )}
    </section>
  );
}
