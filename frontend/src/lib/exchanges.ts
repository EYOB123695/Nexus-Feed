import { FeedStatus } from '@/types/market';

export const EXCHANGES = [
  { id: 'binance', name: 'Binance', color: 'text-[#F0B90B]' },
  { id: 'coinbase', name: 'Coinbase', color: 'text-[#3B82F6]' },
];

export const STATUS_LABEL: Record<FeedStatus, string> = {
  live: 'Live',
  delayed: 'Delayed',
  offline: 'Offline',
};

export const STATUS_DOT: Record<FeedStatus, string> = {
  live: 'bg-emerald-400',
  delayed: 'bg-amber-400',
  offline: 'bg-rose-500',
};
