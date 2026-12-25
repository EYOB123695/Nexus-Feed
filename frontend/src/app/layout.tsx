import type { Metadata } from 'next';
import { Archivo, Inter, JetBrains_Mono } from 'next/font/google';
import AlertNotices from '@/components/alerts/AlertNotices';
import QueryProvider from '@/lib/query-provider';
import './globals.css';

const inter = Inter({
  variable: '--font-inter',
  subsets: ['latin'],
});

const jetbrainsMono = JetBrains_Mono({
  variable: '--font-mono',
  subsets: ['latin'],
});

const archivo = Archivo({
  variable: '--font-archivo',
  subsets: ['latin'],
  axes: ['wdth'],
});

export const metadata: Metadata = {
  title: 'Nexus-Feed | Live cross-exchange market data',
  description: 'One live order book from Binance and Coinbase, with arbitrage measured after currency conversion and fees.',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="dark" suppressHydrationWarning>
      <body
        className={`${inter.variable} ${jetbrainsMono.variable} ${archivo.variable} antialiased bg-[#080B11] text-gray-100 min-h-screen`}
        suppressHydrationWarning
      >
        <QueryProvider>
          {children}
          <AlertNotices />
        </QueryProvider>
      </body>
    </html>
  );
}
