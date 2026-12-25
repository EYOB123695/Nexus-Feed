'use client';

import { useLiveBook } from './LiveMarket';
import Reveal from './Reveal';

const formatPrice = (value: number) =>
  value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const formatPct = (value: number) => `${value >= 0 ? '+' : ''}${value.toFixed(3)}%`;

const EXCHANGE_NAMES: Record<string, string> = { binance: 'Binance', coinbase: 'Coinbase' };

function Offline() {
  return <p className="py-10 text-center text-sm text-gray-500">Waiting for the live feed.</p>;
}

function LadderVisual() {
  const book = useLiveBook();
  if (!book) return <Offline />;

  const rows = [
    ...book.asks.slice(0, 2).reverse().map((level) => ({ ...level, side: 'ask' })),
    ...book.bids.slice(0, 2).map((level) => ({ ...level, side: 'bid' })),
  ];
  return (
    <table className="w-full font-mono text-sm tabular-nums">
      <thead className="text-xs text-gray-500">
        <tr>
          <th className="pb-3 text-left font-normal">Exchange</th>
          <th className="pb-3 text-right font-normal">Price (USDT)</th>
          <th className="pb-3 text-right font-normal">Size (BTC)</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={`${row.side}-${row.exchange}-${row.price}`} className="border-t border-gray-800">
            <td className="py-2.5 text-gray-300">{EXCHANGE_NAMES[row.exchange] ?? row.exchange}</td>
            <td
              className={`py-2.5 text-right ${row.side === 'ask' ? 'text-rose-400' : 'text-emerald-400'}`}
            >
              {formatPrice(row.price)}
            </td>
            <td className="py-2.5 text-right text-gray-300">{row.quantity.toFixed(4)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function FeesVisual() {
  const route = useLiveBook()?.best_route;
  if (!route) return <Offline />;

  const rows = [
    { label: 'Price gap', value: formatPct(route.gross_pct), tone: 'text-gray-200' },
    { label: 'Trading fees', value: formatPct(-route.fees_pct), tone: 'text-gray-200' },
  ];
  const netTone = route.profit_pct > 0 ? 'text-emerald-400' : 'text-rose-400';
  return (
    <dl className="font-mono text-sm tabular-nums">
      <div className="pb-3 text-xs text-gray-500">
        Buy on {EXCHANGE_NAMES[route.buy_exchange] ?? route.buy_exchange}, sell on{' '}
        {EXCHANGE_NAMES[route.sell_exchange] ?? route.sell_exchange}
      </div>
      {rows.map((row) => (
        <div key={row.label} className="flex justify-between border-t border-gray-800 py-2.5">
          <dt className="text-gray-400">{row.label}</dt>
          <dd className={row.tone}>{row.value}</dd>
        </div>
      ))}
      <div className="flex items-baseline justify-between border-t border-gray-600 pt-3">
        <dt className="text-gray-200">Net result</dt>
        <dd className={`text-2xl ${netTone}`}>{formatPct(route.profit_pct)}</dd>
      </div>
    </dl>
  );
}

function BatchVisual() {
  return (
    <div aria-hidden="true">
      <div className="flex items-center gap-4">
        <div className="relative h-24 flex-1 overflow-hidden">
          {Array.from({ length: 18 }, (_, i) => (
            <span
              key={i}
              className="landing-tick absolute left-0 h-1 w-3 rounded-sm bg-gray-400"
              style={{ top: `${(i * 37) % 92}%`, animationDelay: `${-((i * 0.29) % 2.4)}s` }}
            />
          ))}
        </div>
        <div className="shrink-0 rounded border border-amber-400/60 px-3 py-6 font-mono text-sm text-amber-300">
          50 ms
        </div>
        <div className="relative h-24 flex-1 overflow-hidden">
          {[0, 1, 2].map((i) => (
            <span
              key={i}
              className="landing-tick absolute left-0 top-[18%] h-[64%] w-3 rounded-sm bg-amber-400"
              style={{ animationDelay: `${-i * 0.8}s` }}
            />
          ))}
        </div>
      </div>
      <div className="mt-3 flex justify-between text-xs text-gray-500">
        <span>Every exchange update</span>
        <span>Latest book, 20 times a second</span>
      </div>
    </div>
  );
}

const FEATURES = [
  {
    title: 'One book from two exchanges',
    body: 'Coinbase quotes in dollars and Binance quotes in USDT, which are close but not equal. Nexus-Feed converts with the live rate first, so prices in the same book can be compared.',
    visual: <LadderVisual />,
  },
  {
    title: 'Arbitrage that counts the costs',
    body: 'A price gap is not a profit. The engine subtracts the taker fee on both exchanges and only raises an alert when something is left. Most of the time nothing is, and it tells you so.',
    visual: <FeesVisual />,
  },
  {
    title: 'Fast feeds, readable screens',
    body: 'Exchanges can send hundreds of updates a second. The engine applies them as they arrive, then sends your browser only the latest book every 50 ms, so the screen stays current without redrawing for each one.',
    visual: <BatchVisual />,
  },
];

export default function Features() {
  return (
    <section id="features" className="max-w-6xl mx-auto px-5 py-20 md:py-28 scroll-mt-16">
      <h2 className="font-display text-3xl md:text-5xl font-semibold tracking-tight text-white max-w-2xl text-balance">
        What it does with the numbers
      </h2>
      <div className="mt-14 md:mt-20 space-y-16 md:space-y-24">
        {FEATURES.map((feature, index) => (
          <Reveal key={feature.title}>
            <div className="grid gap-8 md:grid-cols-2 md:gap-16 items-center">
              <div className={index % 2 ? 'md:order-2' : ''}>
                <h3 className="font-display text-xl md:text-2xl font-semibold text-white">
                  {feature.title}
                </h3>
                <p className="mt-3 text-gray-400 leading-relaxed max-w-md">{feature.body}</p>
              </div>
              <div className="rounded-lg border border-gray-800 bg-[#0B0E14] p-5 md:p-7">
                {feature.visual}
              </div>
            </div>
          </Reveal>
        ))}
      </div>
    </section>
  );
}
