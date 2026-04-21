import { useState } from 'react';
import { getTopHolders } from '../api/client';
import type { TopHoldersResponse } from '../types';

interface TopHoldersCardProps {
  chain?: string;
  onNavigate: (address: string) => void;
}

export default function TopHoldersCard({ chain, onNavigate }: TopHoldersCardProps) {
  const [tokenAddress, setTokenAddress] = useState('');
  const [data, setData] = useState<TopHoldersResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSearch = async () => {
    if (!tokenAddress || !/^0x[0-9a-fA-F]{40}$/.test(tokenAddress)) {
      setError('請輸入有效的代幣合約地址');
      return;
    }
    setError('');
    setLoading(true);
    setData(null);
    try {
      const result = await getTopHolders(tokenAddress, chain);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : '查詢失敗');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <h3 className="text-sm font-medium text-gray-300 mb-3">代幣大戶排行</h3>

      <div className="flex gap-2 mb-3">
        <input
          type="text"
          placeholder="輸入代幣合約地址 0x..."
          value={tokenAddress}
          onChange={(e) => setTokenAddress(e.target.value)}
          className="flex-1 px-3 py-1.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white placeholder-gray-500 focus:outline-none focus:border-indigo-500 font-mono"
        />
        <button
          onClick={handleSearch}
          disabled={loading}
          className="px-4 py-1.5 bg-indigo-600 text-white text-sm rounded-lg hover:bg-indigo-500 disabled:opacity-50 transition-colors"
        >
          {loading ? '查詢中...' : '查詢'}
        </button>
      </div>

      {error && <p className="text-red-400 text-xs mb-2">{error}</p>}

      {data && (
        <>
          <div className="flex items-center gap-2 mb-2 text-xs text-gray-400">
            <span className="font-medium text-white">{data.token_name}</span>
            <span>({data.token_symbol})</span>
            <span className="text-gray-600">|</span>
            <span>分析 {data.total_transfers_analyzed} 筆轉帳</span>
          </div>

          {data.holders.length === 0 ? (
            <p className="text-xs text-gray-500 text-center py-4">無持有者資料</p>
          ) : (
            <div className="max-h-64 overflow-y-auto">
              <table className="w-full text-xs">
                <thead>
                  <tr className="text-gray-500 border-b border-gray-800">
                    <th className="text-left py-1.5 w-10">#</th>
                    <th className="text-left py-1.5">地址</th>
                    <th className="text-right py-1.5">持有量</th>
                  </tr>
                </thead>
                <tbody>
                  {data.holders.map((h) => (
                    <tr key={h.address} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                      <td className="py-1.5 text-gray-500">{h.rank}</td>
                      <td className="py-1.5">
                        <button
                          onClick={() => onNavigate(h.address)}
                          className="font-mono text-indigo-400 hover:underline"
                        >
                          {h.address.slice(0, 8)}...{h.address.slice(-6)}
                        </button>
                      </td>
                      <td className="py-1.5 text-right text-gray-300 font-mono">
                        {Number(h.balance) > 1000
                          ? Number(h.balance).toLocaleString(undefined, { maximumFractionDigits: 2 })
                          : h.balance}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          <p className="text-xs text-gray-600 mt-2">* 基於交易紀錄估算，非即時鏈上餘額</p>
        </>
      )}
    </div>
  );
}
