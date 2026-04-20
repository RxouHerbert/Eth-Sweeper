import { useState, useEffect } from 'react';
import { getRiskScore } from '../api/client';
import type { RiskScoreResponse } from '../types';

interface RiskScoreCardProps {
  address: string;
  chain?: string;
}

function getLevelConfig(level: string): { label: string; color: string; bgColor: string; barColor: string } {
  switch (level) {
    case 'low':
      return { label: '低風險', color: 'text-green-400', bgColor: 'bg-green-900/30 border-green-700', barColor: 'bg-green-500' };
    case 'medium':
      return { label: '中風險', color: 'text-yellow-400', bgColor: 'bg-yellow-900/30 border-yellow-700', barColor: 'bg-yellow-500' };
    case 'high':
      return { label: '高風險', color: 'text-orange-400', bgColor: 'bg-orange-900/30 border-orange-700', barColor: 'bg-orange-500' };
    case 'critical':
      return { label: '極高風險', color: 'text-red-400', bgColor: 'bg-red-900/30 border-red-700', barColor: 'bg-red-500' };
    default:
      return { label: level, color: 'text-gray-400', bgColor: 'bg-gray-800 border-gray-700', barColor: 'bg-gray-500' };
  }
}

export default function RiskScoreCard({ address, chain }: RiskScoreCardProps) {
  const [data, setData] = useState<RiskScoreResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!address) return;
    setLoading(true);
    setError(null);
    setData(null);

    getRiskScore(address, chain)
      .then((resp) => setData(resp))
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load risk score'))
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
          載入風險評分...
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

  const levelConfig = getLevelConfig(data.level);

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
      <div className="flex items-center gap-3 mb-4">
        <h3 className="text-lg font-semibold text-white">風險評分</h3>
        <span className={`text-xs px-2 py-0.5 rounded border ${levelConfig.bgColor} ${levelConfig.color}`}>
          {levelConfig.label}
        </span>
      </div>

      <div className="flex items-end gap-2 mb-3">
        <span className={`text-3xl font-bold ${levelConfig.color}`}>{data.score}</span>
        <span className="text-gray-500 text-sm mb-1">/100</span>
      </div>

      <div className="w-full bg-gray-800 rounded-full h-2 mb-6">
        <div
          className={`h-2 rounded-full transition-all duration-500 ${levelConfig.barColor}`}
          style={{ width: `${Math.min(data.score, 100)}%` }}
        />
      </div>

      {data.factors.length > 0 && (
        <div className="space-y-2">
          <h4 className="text-sm font-medium text-gray-400 mb-2">風險因子</h4>
          {data.factors.map((factor, idx) => (
            <div key={idx} className="bg-gray-800 rounded-lg p-3">
              <div className="flex items-center justify-between">
                <span className="text-sm text-white">{factor.name}</span>
                <span className="text-sm text-red-400 font-mono">+{factor.score}</span>
              </div>
              <p className="text-xs text-gray-400 mt-1">{factor.detail}</p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
