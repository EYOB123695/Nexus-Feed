import { MarketSymbol } from '@/types/market';
import { request } from './request';

/** Taker fees in basis points (10 is 0.1%). */
export type FeesBps = Record<'binance' | 'coinbase', number>;

/** Corresponds to preferences.Preferences in Go. */
export interface Preferences {
  watchlist: MarketSymbol[];
  last_symbol: MarketSymbol;
  fees_bps: FeesBps;
}

const PATH = '/api/me/preferences';

export const fetchPreferences = () => request<Preferences>(PATH);
export const savePreferences = (preferences: Preferences) => request<Preferences>(PATH, 'PUT', preferences);
