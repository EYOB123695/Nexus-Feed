import { ConsolidatedBook } from '@/types/market';

/** The best quote sizes of both exchanges at one moment. */
export interface QuoteSlice {
  mid: number;
  /** Binance bid, Coinbase bid, Coinbase ask, Binance ask. */
  sizes: [number, number, number, number];
  simulated: boolean;
}

export function sliceFromBook(book: ConsolidatedBook): QuoteSlice {
  const quoteOf = (exchange: string) => book.quotes?.find((quote) => quote.exchange === exchange);
  const binance = quoteOf('binance');
  const coinbase = quoteOf('coinbase');
  return {
    mid: book.mid_price,
    sizes: [
      binance?.bid_quantity ?? 0,
      coinbase?.bid_quantity ?? 0,
      coinbase?.ask_quantity ?? 0,
      binance?.ask_quantity ?? 0,
    ],
    simulated: false,
  };
}

/** Made-up quotes for when the backend is unreachable. The scene draws them in grey. */
export function simulateSlice(previous: QuoteSlice | undefined): QuoteSlice {
  const drift = (Math.random() - 0.5) * 6;
  const walk = (value: number, max: number) =>
    Math.min(max, Math.max(0.02, value * (0.7 + Math.random() * 0.62)));
  const [a, b, c, d] = previous?.sizes ?? [4, 0.3, 0.3, 4];
  return {
    mid: (previous?.mid ?? 50000) + drift,
    sizes: [walk(a, 14), walk(b, 2), walk(c, 2), walk(d, 14)],
    simulated: true,
  };
}
