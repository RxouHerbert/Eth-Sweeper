import { useState, useEffect } from 'react';
import { getInfluencers } from '../api/client';
import type { Influencer } from '../types';

interface InfluencerPanelProps {
  selectedChain: string;
  onScan: (address: string) => void;
}

export default function InfluencerPanel({ selectedChain, onScan }: InfluencerPanelProps) {
  const [influencers, setInfluencers] = useState<Influencer[]>([]);

  useEffect(() => {
    getInfluencers()
      .then((resp) => setInfluencers(resp.influencers))
      .catch(() => {});
  }, []);

  if (influencers.length === 0) return null;

  return (
    <div className="bg-gray-900 rounded-xl p-4 border border-gray-800">
      <h3 className="text-sm font-medium text-gray-300 mb-3">影響力人物</h3>
      <div className="flex gap-3 overflow-x-auto pb-2 scrollbar-hide">
        {influencers.map((inf) => {
          const wallet = inf.wallets.find((w) => w.chain === selectedChain) || inf.wallets[0];
          const hasWallet = inf.wallets.length > 0;

          return (
            <div
              key={inf.name}
              className="flex-shrink-0 w-36 bg-gray-800 rounded-lg p-3 border border-gray-700 flex flex-col gap-2"
            >
              <div className="flex items-center justify-between">
                <div className="w-8 h-8 rounded-full bg-indigo-900/50 flex items-center justify-center text-indigo-400 text-sm font-bold">
                  {inf.name[0]}
                </div>
                <a
                  href={inf.x_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-gray-500 hover:text-white text-xs"
                  title="View on X"
                >
                  𝕏
                </a>
              </div>
              <div>
                <p className="text-xs font-medium text-white truncate">{inf.name}</p>
                <p className="text-xs text-gray-500 truncate">{inf.description}</p>
              </div>
              {hasWallet ? (
                <button
                  onClick={() => onScan(wallet.address)}
                  className="mt-auto px-2 py-1 bg-indigo-600/20 text-indigo-400 text-xs rounded hover:bg-indigo-600/30 transition-colors"
                >
                  掃描錢包
                </button>
              ) : (
                <span className="mt-auto px-2 py-1 text-gray-600 text-xs text-center">無已知錢包</span>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
