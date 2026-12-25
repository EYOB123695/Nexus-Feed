import type { Metadata } from 'next';
import Terminal from '@/components/terminal/Terminal';
import { SYMBOLS } from '@/types/market';

export const metadata: Metadata = { title: 'Terminal | Nexus-Feed' };

export default async function Page({ searchParams }: PageProps<'/terminal'>) {
  const { symbol } = await searchParams;
  return <Terminal requestedSymbol={SYMBOLS.find((known) => known === symbol)} />;
}
