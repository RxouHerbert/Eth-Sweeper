import { useState, useEffect } from 'react';
import { getTokenApprovals } from '../api/client';
import type { TokenApprovalsResponse } from '../types';

interface TokenApprovalsCardProps {
  address: string;
  chain?: string;
}

function truncateAddress(addr: string): string {
  if (addr.length <= 12) return addr;
  return `${addr.slice(0, 6)}...${addr.slice(-4)}`;
}

function formatTimestamp(ts: string): string {
  try {
    const date = new Date(ts);
    return date.toLocaleDateString('zh-TW', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
    });
  } catch {
    return ts;
  }
}

export default function TokenApprovalsCard({ address, chain }: TokenApprovalsCardProps) {
  const [data, setData] = useState<TokenApprovalsResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!address) return;
    setLoading(true);
    setError(null);
    setData(null);

    getTokenApprovals(address, chain)
      .then((resp) => setData(resp))
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load approvals'))
      .finally(() => setLoading(false));
  }, [address, chain]);

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <div className="flex items-center gap-3 text-gray-400">
          <svg className="animate-spin h-5 w-5" viewBox="0 0 24 24" fill="none">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
          載入代幣授權資料...
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <p className="text-red-400 text-sm">{error}</p>
      </div>
    );
  }

  if (!data) return null;

  if (data.approvals.length === 0) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-lg font-semibold text-white mb-2">代幣授權追蹤</h3>
        <p className="text-gray-500 text-sm">未偵測到任何代幣授權</p>
      </div>
    );
  }

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center gap-3">
          <h3 className="text-lg font-semibold text-white">代幣授權追蹤</h3>
          <span className="text-xs text-gray-400 bg-gray-800 px-2 py-0.5 rounded">
            共 {data.total_count} 筆
          </span>
          {data.unlimited_count > 0 && (
            <span className="text-xs text-red-400 bg-red-950/50 px-2 py-0.5 rounded border border-red-900/50">
              {data.unlimited_count} 筆無限授權
            </span>
          )}
        </div>
      </div>

      <div className="space-y-2 max-h-64 overflow-y-auto">
        {data.approvals.map((approval) => (
          <div
            key={approval.tx_hash}
            className={`p-3 rounded-lg border ${
              approval.is_unlimited
                ? 'bg-red-950/30 border-red-900/50'
                : 'bg-gray-800 border-gray-700'
            }`}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium text-white">
                  {approval.token_symbol || truncateAddress(approval.token)}
                </span>
                {approval.is_unlimited && (
                  <span className="text-xs text-red-400 bg-red-950/50 px-1.5 py-0.5 rounded border border-red-900/50">
                    無限授權
                  </span>
                )}
              </div>
              <a
                href={`https://etherscan.io/tx/${approval.tx_hash}`}
                target="_blank"
                rel="noopener noreferrer"
                className="text-xs text-gray-500 hover:text-indigo-400 transition-colors"
              >
                查看交易 ↗
              </a>
            </div>
            <div className="mt-1 flex items-center gap-4 text-xs text-gray-400">
              <span>
                授權給：{approval.spender_name || truncateAddress(approval.spender)}
              </span>
              <span>
                額度：{approval.is_unlimited ? 'Unlimited' : approval.allowance}
              </span>
              <span>{formatTimestamp(approval.timestamp)}</span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
