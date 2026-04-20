import { useState, useEffect } from 'react';
import { getChains } from '../api/client';
import type { ChainInfo } from '../types';

interface ChainSelectorProps {
  selected: string;
  onChange: (chain: string) => void;
}

const CHAIN_ICONS: Record<string, string> = {
  ethereum: '\u039E',
  polygon: '\u2B21',
  arbitrum: '\u25C6',
  optimism: '\u2295',
  base: '\u25C9',
};

export default function ChainSelector({ selected, onChange }: ChainSelectorProps) {
  const [chains, setChains] = useState<ChainInfo[]>([]);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    getChains()
      .then((resp) => setChains(resp.chains))
      .catch(() => {
        setChains([
          { name: 'ethereum', chain_id: '1', display_name: 'Ethereum', native_token: 'ETH', explorer_url: 'https://etherscan.io' },
        ]);
      });
  }, []);

  const selectedChain = chains.find((c) => c.name === selected) || chains[0];

  if (chains.length === 0) return null;

  return (
    <div className="relative">
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-2 px-3 py-1.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-gray-300 hover:bg-gray-700 transition-colors"
      >
        <span className="text-lg">{CHAIN_ICONS[selected] || '\u039E'}</span>
        <span>{selectedChain?.display_name || 'Ethereum'}</span>
        <svg className={`w-4 h-4 transition-transform ${open ? 'rotate-180' : ''}`} fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {open && (
        <div className="absolute top-full mt-1 left-0 bg-gray-800 border border-gray-700 rounded-lg shadow-xl z-50 min-w-48">
          {chains.map((chain) => (
            <button
              key={chain.name}
              onClick={() => {
                onChange(chain.name);
                setOpen(false);
              }}
              className={`w-full flex items-center gap-2 px-3 py-2 text-sm text-left hover:bg-gray-700 first:rounded-t-lg last:rounded-b-lg transition-colors ${
                chain.name === selected ? 'text-indigo-400 bg-gray-700/50' : 'text-gray-300'
              }`}
            >
              <span className="text-lg">{CHAIN_ICONS[chain.name] || '\u25EF'}</span>
              <div>
                <div>{chain.display_name}</div>
                <div className="text-xs text-gray-500">{chain.native_token}</div>
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
