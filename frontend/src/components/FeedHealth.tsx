'use client';

import { ShieldCheck } from 'lucide-react';
import { useTelemetry } from '@/hooks/useTelemetry';
import { EXCHANGES, STATUS_DOT, STATUS_LABEL } from '@/lib/exchanges';
import { FeedHealth as Health } from '@/types/market';

const formatMicros = (value: number) =>
  value >= 1000 ? `${(value / 1000).toFixed(1)} ms` : `${value.toFixed(0)} µs`;

const formatAge = (millis: number) =>
  millis >= 1000 ? `${(millis / 1000).toFixed(1)} s ago` : `${millis} ms ago`;

function FeedCard({ name, color, health }: { name: string; color: string; health?: Health }) {
  const isConnected = !!health && health.status !== 'offline';
  const rows = [
    ['Last message', isConnected ? formatAge(health.last_message_age_millis) : '--'],
    ['Updates', isConnected ? `${health.updates_per_sec.toFixed(0)} /s` : '--'],
    ['Speed p50', isConnected ? formatMicros(health.p50_micros) : '--'],
    ['Speed p99', isConnected ? formatMicros(health.p99_micros) : '--'],
    ['Reconnects', health ? String(health.reconnects) : '--'],
    ['Missed messages', health ? String(health.missed_updates) : '--'],
  ];

  return (
    <div className="bg-gray-900/60 border border-gray-800 rounded-lg p-3">
      <div className="flex items-center justify-between gap-2">
        <span className={`font-bold ${color}`}>{name}</span>
        <span className="flex items-center gap-1.5 text-gray-200">
          <span className={`w-2 h-2 rounded-full ${health ? STATUS_DOT[health.status] : 'bg-gray-600'}`} />
          {health ? STATUS_LABEL[health.status] : 'Unknown'}
        </span>
      </div>
      <dl className="mt-3 space-y-1.5 text-[11px]">
        {rows.map(([label, value]) => (
          <div key={label} className="flex justify-between gap-2">
            <dt className="text-gray-400">{label}</dt>
            <dd className="text-gray-200 tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** Shows whether each exchange's prices can be trusted right now. */
export default function FeedHealth() {
  const { data, isError } = useTelemetry();
  // Old measurements say nothing about now, so drop them when the server stops answering.
  const feeds = isError ? undefined : data?.feeds;

  return (
    <section className="bg-[#0B0E14] border border-gray-800/80 rounded-xl p-4 font-mono shadow-xl text-xs">
      <div className="flex items-center gap-2 mb-3">
        <ShieldCheck className="w-4 h-4 text-emerald-400" />
        <h2 className="font-bold uppercase tracking-wider text-white">Feed Health</h2>
      </div>
      <div className="grid sm:grid-cols-2 gap-3">
        {EXCHANGES.map(({ id, name, color }) => (
          <FeedCard key={id} name={name} color={color} health={feeds?.find((feed) => feed.exchange === id)} />
        ))}
      </div>
      <p className="mt-3 text-[11px] text-gray-400 leading-relaxed">
        Speed is the time from receiving a message to updating the order book. A feed that stays silent
        for 10 seconds is reconnected, and its prices are hidden until it is back.
      </p>
    </section>
  );
}
