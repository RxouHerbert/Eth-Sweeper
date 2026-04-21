import { useState, useCallback } from 'react';
import { useWebSocket } from '../hooks/useWebSocket';
import type { Transaction, WSTxUpdate } from '../types';

interface LiveTransactionsProps {
  address: string;
  chain: string;
}

export default function LiveTransactions({ address, chain }: LiveTransactionsProps) {
  const [liveTxs, setLiveTxs] = useState<Transaction[]>([]);
  const [enabled, setEnabled] = useState(false);

  const handleNewTransactions = useCallback((update: WSTxUpdate) => {
    setLiveTxs((prev) => [...update.transactions, ...prev].slice(0, 20));
  }, []);

  const { connected } = useWebSocket({
    address,
    chain,
    enabled,
    onNewTransactions: handleNewTransactions,
  });

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center gap-2">
          <h3 className="text-sm font-medium text-gray-300">即時交易監控</h3>
          {enabled && (
            <span className={`inline-flex items-center gap-1 text-xs ${connected ? 'text-green-400' : 'text-yellow-400'}`}>
              <span className={`w-1.5 h-1.5 rounded-full ${connected ? 'bg-green-400 animate-pulse' : 'bg-yellow-400'}`} />
              {connected ? '已連線' : '重新連線中...'}
            </span>
          )}
        </div>
        <button
          onClick={() => {
            setEnabled(!enabled);
            if (enabled) setLiveTxs([]);
          }}
          className={`px-3 py-1 text-xs rounded-lg border transition-colors ${
            enabled
              ? 'bg-red-900/30 border-red-700 text-red-400 hover:bg-red-900/50'
              : 'bg-indigo-900/30 border-indigo-700 text-indigo-400 hover:bg-indigo-900/50'
          }`}
        >
          {enabled ? '停止監控' : '開始監控'}
        </button>
      </div>

      {enabled && liveTxs.length === 0 && (
        <p className="text-xs text-gray-500 text-center py-4">等待新交易...</p>
      )}

      {liveTxs.length > 0 && (
        <div className="space-y-1 max-h-48 overflow-y-auto">
          {liveTxs.map((tx, i) => (
            <div key={`${tx.hash}-${i}`} className="flex items-center justify-between text-xs py-1.5 px-2 bg-gray-800/50 rounded">
              <div className="flex items-center gap-2">
                <span className="font-mono text-gray-400">{tx.hash.slice(0, 10)}...</span>
                <span className={tx.from.toLowerCase() === address.toLowerCase() ? 'text-red-400' : 'text-green-400'}>
                  {tx.from.toLowerCase() === address.toLowerCase() ? 'OUT' : 'IN'}
                </span>
              </div>
              <span className="text-gray-300">{tx.value} {tx.asset}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
