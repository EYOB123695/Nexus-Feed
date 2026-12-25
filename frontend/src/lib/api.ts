import { CandleHistory, Interval } from '@/lib/candles';
import { ConsolidatedBook, HealthStatus, MarketSymbol, SystemTelemetry, Trade } from '@/types/market';

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ||
  (typeof window !== 'undefined' && window.location.hostname !== 'localhost'
    ? `http://${window.location.hostname}:8080`
    : 'http://localhost:8080');

/**
 * Fetch engine performance, conflation metrics, and active client counts.
 * GET /api/metrics
 */
export async function fetchTelemetry(): Promise<SystemTelemetry> {
  const res = await fetch(`${API_BASE_URL}/api/metrics`, {
    cache: 'no-store', // Always fetch fresh metrics
  });

  if (!res.ok) {
    throw new Error(`Failed to fetch system telemetry: ${res.statusText}`);
  }

  return res.json();
}

/**
 * Fetch instant consolidated order book snapshot for a specific symbol.
 * GET /api/book?symbol=BTC-USDT
 */
export async function fetchOrderBookSnapshot(symbol: string = 'BTC-USDT'): Promise<ConsolidatedBook> {
  const res = await fetch(`${API_BASE_URL}/api/book?symbol=${encodeURIComponent(symbol)}`, {
    cache: 'no-store',
  });

  if (!res.ok) {
    throw new Error(`Failed to fetch book snapshot for ${symbol}: ${res.statusText}`);
  }

  return res.json();
}

/** A market's latest trades, oldest first. */
export async function fetchRecentTrades(symbol: MarketSymbol): Promise<Trade[]> {
  const res = await fetch(`${API_BASE_URL}/api/trades?symbol=${symbol}`, { cache: 'no-store' });
  if (!res.ok) throw new Error(`Failed to fetch trades for ${symbol}`);
  return res.json();
}

/** A market's latest candles, oldest first. */
export async function fetchCandles(symbol: MarketSymbol, interval: Interval): Promise<CandleHistory> {
  const res = await fetch(`${API_BASE_URL}/api/candles?symbol=${symbol}&interval=${interval}`, {
    cache: 'no-store',
  });
  if (!res.ok) throw new Error(`Failed to fetch candles for ${symbol}`);
  return res.json();
}

/**
 * Health check endpoint.
 * GET /api/health
 */
export async function fetchHealth(): Promise<HealthStatus> {
  const res = await fetch(`${API_BASE_URL}/api/health`, {
    cache: 'no-store',
  });

  if (!res.ok) {
    throw new Error(`Backend health check failed: ${res.statusText}`);
  }

  return res.json();
}
