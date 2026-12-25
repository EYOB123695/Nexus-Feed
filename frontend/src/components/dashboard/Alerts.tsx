'use client';

import { useState } from 'react';
import { X } from 'lucide-react';
import { useAlerts } from '@/hooks/useAlerts';
import { Alert, ALERT_KINDS, AlertKind, formatAlertValue } from '@/lib/alerts';
import { MarketSymbol, SYMBOLS } from '@/types/market';

const FIELD =
  'w-full rounded-md border border-gray-700 bg-[#0B0E14] px-3 py-2.5 text-base text-white outline-none focus-visible:border-amber-400';

interface AlertListProps {
  title: string;
  emptyText: string;
  alerts: Alert[];
  onRemove: (id: number) => void;
}

function AlertList({ title, emptyText, alerts, onRemove }: AlertListProps) {
  return (
    <div>
      <h3 className="text-sm font-semibold text-white">{title}</h3>
      {alerts.length === 0 && <p className="mt-3 text-sm text-gray-400">{emptyText}</p>}
      <ul className="mt-2 divide-y divide-gray-800">
        {alerts.map((alert) => (
          <li key={alert.id} className="flex items-center justify-between gap-4 py-3 text-sm">
            <div>
              <p className="text-gray-200">
                <span className="font-semibold text-white">{alert.symbol}</span> {ALERT_KINDS[alert.kind].toLowerCase()}{' '}
                <span className="font-mono">{formatAlertValue(alert.kind, alert.threshold)}</span>
              </p>
              {alert.triggered_at && (
                <p className="mt-1 text-gray-400">
                  Reached {formatAlertValue(alert.kind, alert.triggered_value!)} on{' '}
                  {new Date(alert.triggered_at).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'medium' })}
                </p>
              )}
            </div>
            <button
              type="button"
              onClick={() => onRemove(alert.id)}
              aria-label={`Remove ${alert.symbol} alert`}
              className="p-2 text-gray-400 hover:text-white"
            >
              <X className="h-4 w-4" />
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

export default function Alerts() {
  const { alerts, loadError, create, remove } = useAlerts();
  const [kind, setKind] = useState<AlertKind>('price_above');
  const isProfit = kind === 'profit_above';

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    create.mutate(
      { symbol: values.get('symbol') as MarketSymbol, kind, threshold: Number(values.get('threshold')) },
      { onSuccess: () => form.reset() },
    );
  };

  const problem = create.error ?? remove.error ?? loadError;
  return (
    <section className="mt-16">
      <h2 className="font-display text-2xl font-semibold text-white">Alerts</h2>
      <p className="mt-2 text-sm text-gray-400">
        The server watches the market for you. Each alert triggers once and stays in your history.
      </p>

      <form onSubmit={handleSubmit} className="mt-6 grid items-end gap-4 text-sm text-gray-300 sm:grid-cols-[1fr_1.5fr_1fr_auto]">
        <label className="grid gap-2">
          <span>Market</span>
          <select name="symbol" className={FIELD}>
            {SYMBOLS.map((symbol) => (
              <option key={symbol}>{symbol}</option>
            ))}
          </select>
        </label>
        <label className="grid gap-2">
          <span>When</span>
          <select value={kind} onChange={(event) => setKind(event.target.value as AlertKind)} className={FIELD}>
            {Object.entries(ALERT_KINDS).map(([id, label]) => (
              <option key={id} value={id}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label className="grid gap-2">
          <span>{isProfit ? 'Percent after your fees' : 'Price in USDT'}</span>
          <input
            name="threshold"
            type="number"
            step="any"
            min={isProfit ? -100 : 0}
            max={isProfit ? 100 : 1e9}
            required
            className={`${FIELD} font-mono`}
          />
        </label>
        <button
          type="submit"
          disabled={create.isPending}
          className="rounded-md bg-amber-400 px-5 py-3 font-semibold text-black hover:bg-amber-300 disabled:opacity-60"
        >
          Add alert
        </button>
      </form>
      {problem && <p role="alert" className="mt-4 text-sm text-rose-400">{problem.message}</p>}

      {alerts && (
        <div className="mt-8 grid gap-10 md:grid-cols-2">
          <AlertList
            title="Waiting"
            emptyText="No alerts are waiting."
            alerts={alerts.filter((alert) => !alert.triggered_at)}
            onRemove={remove.mutate}
          />
          <AlertList
            title="History"
            emptyText="Triggered alerts appear here."
            alerts={alerts.filter((alert) => alert.triggered_at)}
            onRemove={remove.mutate}
          />
        </div>
      )}
    </section>
  );
}
