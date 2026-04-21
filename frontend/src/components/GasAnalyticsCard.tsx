import { useState, useEffect } from 'react';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';
import { getGasAnalytics } from '../api/client';
import type { GasAnalyticsResponse } from '../types';

interface GasAnalyticsCardProps {
  address: string;
  chain?: string;
}

export default function GasAnalyticsCard({ address, chain }: GasAnalyticsCardProps) {
  const [data, setData] = useState<GasAnalyticsResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!address) return;

    setLoading(true);
    setError(null);
    setData(null);

    getGasAnalytics(address, chain)
      .then(setData)
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, [address, chain]);

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-4">Gas 花費分析</h3>
        <div className="flex items-center justify-center py-8 text-gray-500 text-sm">
          載入中...
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-4">Gas 花費分析</h3>
        <div className="text-red-400 text-sm">{error}</div>
      </div>
    );
  }

  if (!data || data.total_tx_count === 0) {
    return (
      <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
        <h3 className="text-sm font-medium text-gray-400 mb-4">Gas 花費分析</h3>
        <div className="text-gray-500 text-sm">此地址無送出交易紀錄</div>
      </div>
    );
  }

  const chartData = data.monthly.map((m) => ({
    month: m.month,
    gasSpent: parseFloat(m.gas_spent),
    txCount: m.tx_count,
  }));

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
      <h3 className="text-sm font-medium text-gray-400 mb-4">Gas 花費分析</h3>

      {/* Summary stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div className="bg-gray-800/50 rounded-lg p-3">
          <div className="text-xs text-gray-500 mb-1">總交易數</div>
          <div className="text-lg font-semibold text-white">
            {data.total_tx_count.toLocaleString()}
          </div>
        </div>
        <div className="bg-gray-800/50 rounded-lg p-3">
          <div className="text-xs text-gray-500 mb-1">總 Gas 花費 (ETH)</div>
          <div className="text-lg font-semibold text-white">
            {parseFloat(data.total_gas_spent).toFixed(6)}
          </div>
        </div>
        <div className="bg-gray-800/50 rounded-lg p-3">
          <div className="text-xs text-gray-500 mb-1">平均 Gas/筆</div>
          <div className="text-lg font-semibold text-white">
            {parseInt(data.avg_gas_per_tx).toLocaleString()}
          </div>
        </div>
        <div className="bg-gray-800/50 rounded-lg p-3">
          <div className="text-xs text-gray-500 mb-1">最貴交易</div>
          <div className="text-sm font-semibold text-white truncate">
            {data.max_gas_tx ? (
              <a
                href={`https://etherscan.io/tx/${data.max_gas_tx}`}
                target="_blank"
                rel="noopener noreferrer"
                className="text-indigo-400 hover:underline"
              >
                {data.max_gas_tx.slice(0, 10)}...
              </a>
            ) : (
              '-'
            )}
          </div>
          <div className="text-xs text-gray-500 mt-0.5">
            {parseFloat(data.max_gas_spent).toFixed(6)} ETH
          </div>
        </div>
      </div>

      {/* Monthly chart */}
      {chartData.length > 0 && (
        <div className="h-48">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={chartData}>
              <XAxis
                dataKey="month"
                tick={{ fill: '#9ca3af', fontSize: 11 }}
                axisLine={{ stroke: '#374151' }}
                tickLine={{ stroke: '#374151' }}
              />
              <YAxis
                tick={{ fill: '#9ca3af', fontSize: 11 }}
                axisLine={{ stroke: '#374151' }}
                tickLine={{ stroke: '#374151' }}
                width={60}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#1f2937',
                  border: '1px solid #374151',
                  borderRadius: '8px',
                  color: '#f3f4f6',
                }}
                labelStyle={{ color: '#9ca3af' }}
                formatter={(value) => [`${Number(value ?? 0).toFixed(6)} ETH`, 'Gas 花費']}
              />
              <Bar dataKey="gasSpent" fill="#6366f1" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}
    </div>
  );
}
