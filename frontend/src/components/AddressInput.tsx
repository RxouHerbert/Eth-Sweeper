import { useState, useMemo } from 'react';
import { resolveENS } from '../api/client';

interface AddressInputProps {
  onScan: (address: string) => void;
  loading: boolean;
  initialAddress?: string;
}

export default function AddressInput({ onScan, loading, initialAddress }: AddressInputProps) {
  const [localInput, setLocalInput] = useState('');
  const [resolving, setResolving] = useState(false);
  const [ensError, setEnsError] = useState('');
  const address = useMemo(() => localInput || initialAddress || '', [localInput, initialAddress]);

  const isValidAddress = /^0x[0-9a-fA-F]{40}$/.test(address);
  const isENSName = /^[a-zA-Z0-9-]+\.eth$/.test(address);
  const canSubmit = isValidAddress || isENSName;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setEnsError('');

    if (isValidAddress) {
      onScan(address);
      return;
    }

    if (isENSName) {
      setResolving(true);
      try {
        const resp = await resolveENS(address);
        onScan(resp.address);
      } catch (err) {
        setEnsError(err instanceof Error ? err.message : 'ENS 解析失敗');
      } finally {
        setResolving(false);
      }
    }
  };

  const isProcessing = loading || resolving;

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div className="flex gap-3">
        <input
          type="text"
          value={address}
          onChange={(e) => {
            setLocalInput(e.target.value.trim());
            setEnsError('');
          }}
          placeholder="輸入 ETH 地址 (0x...) 或 ENS 名稱 (vitalik.eth)"
          className="flex-1 px-4 py-3 bg-gray-800 border border-gray-700 rounded-lg text-white font-mono text-sm placeholder-gray-500 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 transition-colors"
        />
        <button
          type="submit"
          disabled={!canSubmit || isProcessing}
          className="px-6 py-3 bg-indigo-600 text-white rounded-lg font-medium text-sm hover:bg-indigo-500 disabled:opacity-40 disabled:cursor-not-allowed transition-colors cursor-pointer"
        >
          {resolving ? '解析 ENS...' : loading ? '掃描中...' : '掃描'}
        </button>
      </div>

      {address && !canSubmit && (
        <p className="text-red-400 text-sm">請輸入有效的 ETH 地址（0x 開頭，42 字元）或 ENS 名稱（如 vitalik.eth）</p>
      )}
      {ensError && (
        <p className="text-red-400 text-sm">{ensError}</p>
      )}
    </form>
  );
}
