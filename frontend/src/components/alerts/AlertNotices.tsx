'use client';

import { useState } from 'react';
import { Bell, X } from 'lucide-react';
import { useAlerts } from '@/hooks/useAlerts';
import { Alert, ALERT_KINDS, formatAlertValue } from '@/lib/alerts';

const STORAGE_KEY = 'alerts-seen-until';
const VISIBLE_NOTICES = 3;

function Notices({ alerts }: { alerts: Alert[] }) {
  // Remembered on this device, so alerts that triggered while the user was away still show once.
  const [seenUntil, setSeenUntil] = useState(() => Number(localStorage.getItem(STORAGE_KEY)));

  // The server lists the latest triggered alerts first.
  const unseen = alerts.filter((alert) => alert.triggered_at && Date.parse(alert.triggered_at) > seenUntil);
  if (unseen.length === 0) return null;

  const dismiss = () => {
    const latest = Date.parse(unseen[0].triggered_at!);
    localStorage.setItem(STORAGE_KEY, String(latest));
    setSeenUntil(latest);
  };

  return (
    <div className="flex items-start gap-3 rounded-lg border border-amber-400/60 bg-[#11151D] p-4 shadow-2xl">
      <Bell className="mt-0.5 h-5 w-5 shrink-0 text-amber-400" />
      <ul className="min-w-0 flex-1 space-y-3 text-sm">
        {unseen.slice(0, VISIBLE_NOTICES).map((alert) => (
          <li key={alert.id}>
            <p className="font-semibold text-white">
              {alert.symbol} at {formatAlertValue(alert.kind, alert.triggered_value!)}
            </p>
            <p className="text-gray-400">
              {ALERT_KINDS[alert.kind]} {formatAlertValue(alert.kind, alert.threshold)}
            </p>
          </li>
        ))}
        {unseen.length > VISIBLE_NOTICES && (
          <li className="text-gray-400">And {unseen.length - VISIBLE_NOTICES} more on your dashboard.</li>
        )}
      </ul>
      <button type="button" onClick={dismiss} aria-label="Dismiss" className="p-1 text-gray-400 hover:text-white">
        <X className="h-4 w-4" />
      </button>
    </div>
  );
}

/** Shows triggered alerts on every page until the user dismisses them. */
export default function AlertNotices() {
  const { alerts } = useAlerts();
  return (
    <div role="status" className="fixed bottom-4 right-4 z-50 w-80 max-w-[calc(100vw-2rem)]">
      {alerts && <Notices alerts={alerts} />}
    </div>
  );
}
