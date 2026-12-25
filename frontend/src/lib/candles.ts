import { Trade } from '@/types/market';

/** Corresponds to candles.Candle in Go. */
export interface Candle {
  time: number; // Start, in Unix seconds
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

/** Includes every trade up to as_of_millis. Corresponds to candles.History in Go. */
export interface CandleHistory {
  as_of_millis: number;
  candles: Candle[];
}

export const INTERVALS = {
  '1m': 60,
  '5m': 300,
  '15m': 900,
  '1h': 3600,
  '1d': 86400,
};
export type Interval = keyof typeof INTERVALS;

/**
 * Applies the trades that happened after the history was loaded.
 * Returns only the candles that changed, oldest first: the last known one and any new ones.
 * The history comes from Binance, so other exchanges' trades are ignored.
 */
export function liveCandles(history: CandleHistory, trades: Trade[], interval: Interval): Candle[] {
  const last = history.candles.at(-1);
  if (!last) return [];

  const seconds = INTERVALS[interval];
  const changed = [{ ...last }];
  const newTrades = trades
    .filter((trade) => trade.exchange === 'binance' && trade.time_millis > history.as_of_millis)
    .sort((a, b) => a.time_millis - b.time_millis);

  for (const { price, quantity, time_millis } of newTrades) {
    const start = Math.floor(time_millis / 1000 / seconds) * seconds;
    const current = changed[changed.length - 1];
    if (start > current.time) {
      changed.push({ time: start, open: price, high: price, low: price, close: price, volume: quantity });
    } else {
      current.high = Math.max(current.high, price);
      current.low = Math.min(current.low, price);
      current.close = price;
      current.volume += quantity;
    }
  }
  return changed;
}
