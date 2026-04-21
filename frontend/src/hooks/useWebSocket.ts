import { useEffect, useRef, useCallback, useState } from 'react';
import type { WSTxUpdate } from '../types';

interface UseWebSocketOptions {
  address: string;
  chain: string;
  enabled: boolean;
  onNewTransactions?: (txs: WSTxUpdate) => void;
}

export function useWebSocket({ address, chain, enabled, onNewTransactions }: UseWebSocketOptions) {
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [connected, setConnected] = useState(false);
  const onNewTxRef = useRef(onNewTransactions);
  onNewTxRef.current = onNewTransactions;

  const connect = useCallback(() => {
    if (!enabled || !address) return;

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    const ws = new WebSocket(`${protocol}//${host}/ws`);

    ws.onopen = () => {
      setConnected(true);
      ws.send(JSON.stringify({
        type: 'subscribe',
        payload: JSON.stringify({ address, chain }),
      }));
    };

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === 'tx_update' && onNewTxRef.current) {
          const update: WSTxUpdate = typeof msg.payload === 'string'
            ? JSON.parse(msg.payload)
            : msg.payload;
          onNewTxRef.current(update);
        }
      } catch {
        // ignore parse errors
      }
    };

    ws.onclose = () => {
      setConnected(false);
      reconnectTimeoutRef.current = setTimeout(() => {
        connect();
      }, 3000);
    };

    ws.onerror = () => {
      ws.close();
    };

    wsRef.current = ws;
  }, [address, chain, enabled]);

  useEffect(() => {
    if (enabled && address) {
      connect();
    }
    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
    };
  }, [connect, enabled, address]);

  useEffect(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN && address) {
      wsRef.current.send(JSON.stringify({
        type: 'subscribe',
        payload: JSON.stringify({ address, chain }),
      }));
    }
  }, [address, chain]);

  return { connected };
}
