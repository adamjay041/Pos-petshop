'use client';

import { useEffect, useState } from 'react';
import { api } from '@/lib/api';
import type { GroomingRewardConfig } from '@/lib/types';

export default function SettingsPage() {
  const [enabled, setEnabled] = useState(true);
  const [threshold, setThreshold] = useState('10');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    api<GroomingRewardConfig>('/settings/grooming-reward').then((res) => {
      setEnabled(res.data.enabled);
      setThreshold(String(res.data.threshold));
    });
  }, []);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setMessage('');
    setError('');
    try {
      await api('/settings/grooming-reward', {
        method: 'PUT',
        body: { enabled, threshold: parseInt(threshold, 10) },
      });
      setMessage('Tersimpan ✓');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Pengaturan</h1>

      <form onSubmit={save} className="card max-w-lg space-y-4">
        <div>
          <h2 className="font-semibold">🎁 Promo Grooming Gratis (Punch Card)</h2>
          <p className="text-sm text-gray-500">
            Customer yang menyelesaikan N kali grooming berbayar berhak 1x grooming gratis. Jumlah N bisa diatur di sini.
          </p>
        </div>
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
          Aktifkan promo grooming gratis
        </label>
        <div>
          <label className="label">Gratis 1x setelah berapa kali grooming?</label>
          <div className="flex items-center gap-2">
            <input
              className="input max-w-[120px]"
              type="number"
              min="1"
              max="100"
              value={threshold}
              onChange={(e) => setThreshold(e.target.value)}
              disabled={!enabled}
              required
            />
            <span className="text-sm text-gray-600">x grooming → 1 gratis</span>
          </div>
        </div>
        {message && <p className="text-sm text-brand-600">{message}</p>}
        {error && <p className="text-sm text-red-600">{error}</p>}
        <button className="btn-primary">Simpan</button>
      </form>
    </div>
  );
}
