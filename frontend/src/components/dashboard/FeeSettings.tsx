'use client';

import { EXCHANGES } from '@/lib/exchanges';
import { FeesBps } from '@/lib/preferences';

interface FeeSettingsProps {
  feesBps: FeesBps;
  isSaved: boolean;
  onSave: (feesBps: FeesBps) => void;
}

export default function FeeSettings({ feesBps, isSaved, onSave }: FeeSettingsProps) {
  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    // The form shows percent, and 1% is 100 basis points.
    const bps = (exchange: string) => Math.round(Number(form.get(exchange)) * 10000) / 100;
    onSave({ binance: bps('binance'), coinbase: bps('coinbase') });
  };

  return (
    <section>
      <h2 className="font-display text-2xl font-semibold text-white">Your fees</h2>
      <p className="mt-2 text-sm text-gray-400">
        The taker fee each exchange charges you. Every profit shown to you uses these.
      </p>
      <form onSubmit={handleSubmit} className="mt-6 space-y-4">
        {EXCHANGES.map(({ id, name }) => (
          <label key={id} className="flex items-center justify-between gap-4 text-sm text-gray-300">
            {name}
            <span className="relative">
              <input
                name={id}
                type="number"
                inputMode="decimal"
                min={0}
                max={10}
                step={0.001}
                required
                defaultValue={feesBps[id as keyof FeesBps] / 100}
                className="w-32 rounded-md border border-gray-700 bg-[#0B0E14] py-2.5 pl-3 pr-8 text-right font-mono text-base text-white outline-none focus-visible:border-amber-400"
              />
              <span className="absolute right-3 top-3 text-gray-400">%</span>
            </span>
          </label>
        ))}
        <div className="flex items-center justify-end gap-4">
          <span role="status" className="text-sm text-gray-400">
            {isSaved && 'Saved'}
          </span>
          <button
            type="submit"
            className="rounded-md bg-amber-400 px-5 py-2.5 text-sm font-semibold text-black hover:bg-amber-300"
          >
            Save fees
          </button>
        </div>
      </form>
    </section>
  );
}
