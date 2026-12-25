import { useTrades } from '@/hooks/useTrades';
import { EXCHANGES } from '@/lib/exchanges';
import { formatPrice } from '@/lib/format';
import { MarketSymbol, Trade } from '@/types/market';

const VISIBLE_TRADES = 40;

interface TradeTapeProps {
  symbol: MarketSymbol;
  liveTrades: Trade[];
}

/** Lists completed trades from both exchanges, newest first. */
export default function TradeTape({ symbol, liveTrades }: TradeTapeProps) {
  const trades = useTrades(symbol, liveTrades).slice(0, VISIBLE_TRADES);

  return (
    <section className="bg-[#0B0E14] border border-gray-800/80 rounded-xl overflow-hidden font-mono text-xs">
      <div className="px-4 py-3 border-b border-gray-800/80 bg-[#0D111A]">
        <h2 className="font-bold uppercase tracking-wider text-white">
          Trades{' '}
          <span className="font-normal normal-case tracking-normal text-gray-400">
            <span className="text-emerald-400">bought</span> or <span className="text-rose-400">sold</span>
          </span>
        </h2>
      </div>
      <div className="h-64 overflow-y-auto">
        <table className="w-full tabular-nums">
          <thead className="sticky top-0 bg-[#090C12] text-[10px] uppercase tracking-wider text-gray-400">
            <tr>
              <th className="px-4 py-2 text-left font-semibold">Time</th>
              <th className="py-2 text-left font-semibold">Exchange</th>
              <th className="py-2 text-right font-semibold">Price (USDT)</th>
              <th className="px-4 py-2 text-right font-semibold">Size</th>
            </tr>
          </thead>
          <tbody>
            {trades.map((trade) => {
              const exchange = EXCHANGES.find(({ id }) => id === trade.exchange);
              return (
                <tr key={trade.exchange + trade.id}>
                  <td className="px-4 py-1 text-gray-400">
                    {new Date(trade.time_millis).toLocaleTimeString('en-US', { hour12: false })}
                  </td>
                  <td className={`py-1 ${exchange?.color}`}>{exchange?.name}</td>
                  <td className={`py-1 text-right ${trade.side === 'buy' ? 'text-emerald-400' : 'text-rose-400'}`}>
                    {formatPrice(trade.price)}
                  </td>
                  <td className="px-4 py-1 text-right text-gray-200">
                    {trade.quantity.toLocaleString('en-US', { maximumFractionDigits: 8 })}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {trades.length === 0 && <p className="py-10 text-center text-gray-400">Waiting for the next trade.</p>}
      </div>
    </section>
  );
}
