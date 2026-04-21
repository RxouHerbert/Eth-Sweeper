import { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';

interface AuthModalProps {
  onClose: () => void;
}

export default function AuthModal({ onClose }: AuthModalProps) {
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { connectWallet } = useAuth();

  const handleConnect = async () => {
    setError('');
    setLoading(true);
    try {
      await connectWallet();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to connect wallet');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60" onClick={onClose}>
      <div
        className="bg-gray-900 border border-gray-700 rounded-xl p-6 w-full max-w-sm space-y-4"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold text-white">連接錢包</h2>
          <button onClick={onClose} className="text-gray-500 hover:text-white text-xl">&times;</button>
        </div>

        <p className="text-sm text-gray-400">使用 MetaMask 錢包簽名登入，無需註冊。</p>

        {error && (
          <p className="text-red-400 text-sm">{error}</p>
        )}

        <button
          onClick={handleConnect}
          disabled={loading}
          className="w-full flex items-center justify-center gap-2 py-2.5 bg-indigo-600 text-white rounded-lg hover:bg-indigo-500 disabled:opacity-50 transition-colors"
        >
          {loading ? '簽名中...' : '連接 MetaMask'}
        </button>

        <p className="text-xs text-gray-500 text-center">
          連接後會要求簽名驗證，不會發送任何交易。
        </p>
      </div>
    </div>
  );
}
