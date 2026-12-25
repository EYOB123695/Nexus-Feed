'use client';

import { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  CandlestickSeries,
  createChart,
  HistogramSeries,
  IChartApi,
  ISeriesApi,
  TickMarkType,
  UTCTimestamp,
} from 'lightweight-charts';
import { fetchCandles } from '@/lib/api';
import { Candle, Interval, INTERVALS, liveCandles } from '@/lib/candles';
import { MarketSymbol, Trade } from '@/types/market';

const UP = '#34d399';
const DOWN = '#fb7185';
const VISIBLE_CANDLES = 90;

const toBar = ({ time, open, high, low, close }: Candle) => ({
  time: time as UTCTimestamp,
  open,
  high,
  low,
  close,
});
const toVolume = ({ time, open, close, volume }: Candle) => ({
  time: time as UTCTimestamp,
  value: volume,
  color: close >= open ? `${UP}40` : `${DOWN}40`,
});

const localTime = (seconds: number, options: Intl.DateTimeFormatOptions) =>
  new Date(seconds * 1000).toLocaleString('en-US', options);

const TIME = { hour: '2-digit', minute: '2-digit', hour12: false } as const;
const DAY = { month: 'short', day: 'numeric' } as const;

interface ChartParts {
  chart: IChartApi;
  price: ISeriesApi<'Candlestick'>;
  volume: ISeriesApi<'Histogram'>;
}

interface PriceChartProps {
  symbol: MarketSymbol;
  liveTrades: Trade[];
}

export default function PriceChart({ symbol, liveTrades }: PriceChartProps) {
  const [interval, setInterval] = useState<Interval>('1m');
  const containerRef = useRef<HTMLDivElement>(null);
  const partsRef = useRef<ChartParts | null>(null);
  const shownRef = useRef('');

  const { data: history, isError } = useQuery({
    queryKey: ['candles', symbol, interval],
    queryFn: () => fetchCandles(symbol, interval),
    // Trades keep the chart moving in between. This corrects anything a dropped connection missed.
    refetchInterval: 15_000,
  });

  useEffect(() => {
    const chart = createChart(containerRef.current!, {
      autoSize: true,
      layout: { background: { color: 'transparent' }, textColor: '#9ca3af', fontSize: 11 },
      grid: { vertLines: { color: '#111827' }, horzLines: { color: '#111827' } },
      rightPriceScale: { borderColor: '#1f2937' },
      timeScale: {
        borderColor: '#1f2937',
        timeVisible: true,
        tickMarkFormatter: (time: UTCTimestamp, type: TickMarkType) =>
          localTime(time, type < TickMarkType.Time ? DAY : TIME),
      },
      localization: { timeFormatter: (time: UTCTimestamp) => localTime(time, { ...DAY, ...TIME }) },
    });
    const price = chart.addSeries(CandlestickSeries, {
      upColor: UP,
      downColor: DOWN,
      borderVisible: false,
      wickUpColor: UP,
      wickDownColor: DOWN,
    });
    const volume = chart.addSeries(HistogramSeries, {
      priceFormat: { type: 'volume' },
      priceScaleId: '',
      lastValueVisible: false,
      priceLineVisible: false,
    });
    volume.priceScale().applyOptions({ scaleMargins: { top: 0.8, bottom: 0 } });
    partsRef.current = { chart, price, volume };
    shownRef.current = '';
    return () => {
      chart.remove();
      partsRef.current = null;
    };
  }, []);

  useEffect(() => {
    const parts = partsRef.current;
    if (!parts) return;
    parts.price.setData((history?.candles ?? []).map(toBar));
    parts.volume.setData((history?.candles ?? []).map(toVolume));

    // Move the view only when another chart is opened, so a refresh never undoes the user's scrolling.
    const shown = `${symbol} ${interval}`;
    if (history && shownRef.current !== shown) {
      shownRef.current = shown;
      const count = history.candles.length;
      parts.chart.timeScale().setVisibleLogicalRange({ from: count - VISIBLE_CANDLES, to: count + 4 });
    }
  }, [history, symbol, interval]);

  useEffect(() => {
    const parts = partsRef.current;
    if (!parts || !history) return;
    for (const candle of liveCandles(history, liveTrades, interval)) {
      parts.price.update(toBar(candle));
      parts.volume.update(toVolume(candle));
    }
  }, [history, liveTrades, interval]);

  return (
    <section className="bg-[#0B0E14] border border-gray-800/80 rounded-xl overflow-hidden font-mono">
      <div className="px-4 py-3 border-b border-gray-800/80 flex items-center justify-between gap-3 bg-[#0D111A]">
        <h2 className="text-xs font-bold uppercase tracking-wider text-white">
          Price <span className="font-normal normal-case tracking-normal text-gray-400">Binance, local time</span>
        </h2>
        <div className="flex items-center gap-1 bg-gray-900/80 p-0.5 rounded border border-gray-800">
          {(Object.keys(INTERVALS) as Interval[]).map((option) => (
            <button
              key={option}
              type="button"
              onClick={() => setInterval(option)}
              aria-pressed={interval === option}
              className={`px-2 py-0.5 text-[11px] rounded font-semibold ${
                interval === option ? 'bg-emerald-500 text-black' : 'text-gray-400 hover:text-gray-200'
              }`}
            >
              {option}
            </button>
          ))}
        </div>
      </div>
      <div className="relative h-72 sm:h-80">
        <div ref={containerRef} className="absolute inset-0" />
        {!history && (
          <p className="absolute inset-0 flex items-center justify-center text-xs text-gray-400">
            {isError ? 'Price history is not available right now.' : 'Loading price history...'}
          </p>
        )}
      </div>
    </section>
  );
}
