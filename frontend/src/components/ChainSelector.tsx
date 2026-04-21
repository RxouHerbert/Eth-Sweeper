import { useState, useEffect } from 'react';
import { getChains } from '../api/client';
import type { ChainInfo } from '../types';

interface ChainSelectorProps {
  selected: string;
  onChange: (chain: string) => void;
}

const CHAIN_ICONS: Record<string, string> = {
  ethereum: 'Ξ',
  polygon: '⬡',
  arbitrum: '◆',
  optimism: '⊕',
  base: '◉',
  bsc: '◈',
  avalanche: '△',
  fantom: '◇',
  cronos: '⬠',
};

export default function ChainSelector({ selected, onChange }: ChainSelectorProps) {
  const [chains, setChains] = useState<ChainInfo[]>([]);

  useEffect(() => {
    getChains()
      .then((resp) => setChains(resp.chains))
      .catch(() => {
        setChains([
          { name: 'ethereum', chain_id: '1', display_name: 'Ethereum', native_token: 'ETH', explorer_url: 'https://etherscan.io' },
        ]);
      });
  }, []);

  if (chains.length === 0) return null;

  return (
    <div className="w-full overflow-x-auto scrollbar-hide">
      <div className="flex items-center gap-1 min-w-max px-1 py-1">
        {chains.map((chain) => (
          <button
            key={chain.name}
            onClick={() => onChange(chain.name)}
            className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm whitespace-nowrap transition-colors ${
              chain.name === selected
                ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/50'
                : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800 border border-transparent'
            }`}
          >
            <span className="text-base">{CHAIN_ICONS[chain.name] || '◯'}</span>
            <span>{chain.display_name}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
