import { MarketSymbol } from '@/types/market';
import { formatPct, formatPrice } from './format';
import { request } from './request';

export type AlertKind = 'price_above' | 'price_below' | 'profit_above';

export interface NewAlert {
  symbol: MarketSymbol;
  kind: AlertKind;
  threshold: number; // USDT for prices, percent for profit
}

/** Corresponds to alerts.Alert in Go. */
export interface Alert extends NewAlert {
  id: number;
  created_at: string;
  triggered_at: string | null; // Null while the alert is still waiting
  triggered_value: number | null;
}

export const ALERT_KINDS: Record<AlertKind, string> = {
  price_above: 'Price rises to',
  price_below: 'Price falls to',
  profit_above: 'Arbitrage profit reaches',
};

export const formatAlertValue = (kind: AlertKind, value: number) =>
  kind === 'profit_above' ? formatPct(value) : `$${formatPrice(value)}`;

const PATH = '/api/me/alerts';

export const fetchAlerts = () => request<Alert[]>(PATH);
export const createAlert = (alert: NewAlert) => request<Alert>(PATH, 'POST', alert);
export const deleteAlert = (id: number) => request<unknown>(`${PATH}/${id}`, 'DELETE');
