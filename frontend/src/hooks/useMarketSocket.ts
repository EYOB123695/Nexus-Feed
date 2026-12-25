'use client';

import { useEffect, useRef, useState } from 'react';
import { ConnectionStatus, MarketSymbol, WSMessage } from '@/types/market';

const WS_BASE_URL =
  process.env.NEXT_PUBLIC_WS_URL ||
  (typeof window !== 'undefined' && window.location.hostname !== 'localhost'
    ? `ws://${window.location.hostname}:8080/ws`
    : 'ws://localhost:8080/ws');

const RECONNECT_DELAY_MS = 2500;

/** Keeps one WebSocket open, subscribed to the given markets, and reconnects when it drops. */
export function useMarketSocket(symbols: MarketSymbol[], onMessage: (message: WSMessage) => void) {
  const [status, setStatus] = useState<ConnectionStatus>('CONNECTING');
  const socketRef = useRef<WebSocket | null>(null);
  const wantedRef = useRef<MarketSymbol[]>([]);
  const subscribedRef = useRef<MarketSymbol[]>([]);
  const onMessageRef = useRef(onMessage);

  useEffect(() => {
    onMessageRef.current = onMessage;
  });

  const syncRef = useRef(() => {
    const socket = socketRef.current;
    if (socket?.readyState !== WebSocket.OPEN) return;
    const send = (action: string, symbol: MarketSymbol) => socket.send(JSON.stringify({ action, symbol }));
    const wanted = wantedRef.current;
    const subscribed = subscribedRef.current;
    subscribed.filter((symbol) => !wanted.includes(symbol)).forEach((symbol) => send('unsubscribe', symbol));
    wanted.filter((symbol) => !subscribed.includes(symbol)).forEach((symbol) => send('subscribe', symbol));
    subscribedRef.current = wanted;
  });

  const key = symbols.join(',');
  useEffect(() => {
    wantedRef.current = key ? (key.split(',') as MarketSymbol[]) : [];
    syncRef.current();
  }, [key]);

  useEffect(() => {
    let isMounted = true;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      setStatus('CONNECTING');
      const socket = new WebSocket(WS_BASE_URL);
      socketRef.current = socket;

      socket.onopen = () => {
        if (!isMounted) return socket.close();
        subscribedRef.current = [];
        setStatus('CONNECTED');
        syncRef.current();
      };
      socket.onmessage = (event) => {
        if (!isMounted) return;
        for (const line of String(event.data).split('\n')) {
          if (line.trim()) onMessageRef.current(JSON.parse(line));
        }
      };
      socket.onerror = () => {
        if (isMounted) setStatus('ERROR');
      };
      socket.onclose = () => {
        if (!isMounted) return;
        setStatus('DISCONNECTED');
        reconnectTimer = setTimeout(connect, RECONNECT_DELAY_MS);
      };
    }

    connect();
    return () => {
      isMounted = false;
      clearTimeout(reconnectTimer);
      // Closing a socket that is still opening logs an error, so onopen closes that one.
      if (socketRef.current?.readyState === WebSocket.OPEN) socketRef.current.close();
    };
  }, []);

  return status;
}
