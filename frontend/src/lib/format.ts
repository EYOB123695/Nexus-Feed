export const formatPrice = (value: number | undefined) =>
  value ? value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) : '--';

export const formatPct = (value: number) => `${value >= 0 ? '+' : ''}${value.toFixed(3)}%`;
