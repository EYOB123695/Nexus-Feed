import { ArbitrageOpportunity, ConsolidatedBook } from '@/types/market';
import { FeesBps } from './preferences';

/**
 * The most profitable way to buy on one exchange and sell on another with the given fees.
 * Uses the same formula as BestRoute in the Go engine, which only knows the server's fees.
 */
export function bestRoute(book: ConsolidatedBook, feesBps: FeesBps): ArbitrageOpportunity | undefined {
  const fee = (exchange: string) => (feesBps[exchange as keyof FeesBps] ?? 0) / 10000;
  let best: ArbitrageOpportunity | undefined;

  for (const buy of book.quotes ?? []) {
    for (const sell of book.quotes ?? []) {
      if (buy.exchange === sell.exchange || buy.ask_price <= 0 || sell.bid_price <= 0) continue;

      const cost = buy.ask_price * (1 + fee(buy.exchange));
      const proceeds = sell.bid_price * (1 - fee(sell.exchange));
      const profitPct = ((proceeds - cost) / cost) * 100;
      if (best && profitPct <= best.profit_pct) continue;

      const spreadMargin = sell.bid_price - buy.ask_price;
      const grossPct = (spreadMargin / buy.ask_price) * 100;
      best = {
        symbol: book.symbol,
        buy_exchange: buy.exchange,
        sell_exchange: sell.exchange,
        buy_price: buy.ask_price,
        sell_price: sell.bid_price,
        spread_margin: spreadMargin,
        gross_pct: grossPct,
        fees_pct: grossPct - profitPct,
        profit_pct: profitPct,
        volume_available: Math.min(buy.ask_quantity, sell.bid_quantity),
        timestamp: book.last_updated,
      };
    }
  }
  return best;
}
