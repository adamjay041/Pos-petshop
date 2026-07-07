'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import MoneyInput from '@/components/MoneyInput';
import { api, useIsOwner } from '@/lib/api';
import { formatRupiah } from '@/lib/format';
import type { Service } from '@/lib/types';

const EMPTY = { name: '', description: '', price: '', duration_minutes: '60' };

export default function ServicesPage() {
  const [items, setItems] = useState<Service[]>([]);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Service | null>(null);
  const [form, setForm] = useState(EMPTY);
  const [error, setError] = useState('');
  const owner = useIsOwner();

  const load = useCallback(async () => {
    const res = await api<Service[]>('/services');
    setItems(res.data ?? []);
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  function openCreate() {
    setEditing(null);
    setForm(EMPTY);
    setError('');
    setOpen(true);
  }

  function openEdit(s: Service) {
    setEditing(s);
    setForm({ name: s.name, description: s.description, price: String(s.price), duration_minutes: String(s.duration_minutes) });
    setError('');
    setOpen(true);
  }

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    const body = {
      name: form.name,
      description: form.description,
      price: parseInt(form.price || '0', 10),
      duration_minutes: parseInt(form.duration_minutes || '0', 10),
    };
    try {
      if (editing) {
        await api(`/services/${editing.id}`, { method: 'PUT', body });
      } else {
        await api('/services', { method: 'POST', body });
      }
      setOpen(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  async function remove(id: string) {
    if (!confirm('Hapus layanan ini?')) return;
    await api(`/services/${id}`, { method: 'DELETE' });
    load();
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Layanan Grooming</h1>
        {owner && <button className="btn-primary" onClick={openCreate}>+ Layanan</button>}
      </div>

      <div className="card overflow-x-auto p-0">
        <table className="w-full">
          <thead className="border-b border-gray-200 bg-gray-50">
            <tr>
              <th className="th">Layanan</th>
              <th className="th">Harga</th>
              <th className="th">Durasi</th>
              <th className="th"></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {items.map((s) => (
              <tr key={s.id} className="hover:bg-gray-50">
                <td className="td">
                  <div className="font-medium">✂️ {s.name}</div>
                  {s.description && <div className="text-xs text-gray-500">{s.description}</div>}
                </td>
                <td className="td">{formatRupiah(s.price)}</td>
                <td className="td">{s.duration_minutes} menit</td>
                <td className="td text-right">
                  {owner && (
                    <div className="flex justify-end gap-1.5">
                      <button className="btn-secondary" onClick={() => openEdit(s)}>✏️</button>
                      <button className="btn-secondary" onClick={() => remove(s.id)}>🗑️</button>
                    </div>
                  )}
                </td>
              </tr>
            ))}
            {items.length === 0 && (
              <tr><td className="td py-8 text-center text-gray-500" colSpan={4}>Belum ada layanan.</td></tr>
            )}
          </tbody>
        </table>
      </div>

      <Modal title={editing ? 'Edit Layanan' : 'Layanan Baru'} open={open} onClose={() => setOpen(false)}>
        <form onSubmit={save} className="space-y-4">
          <div>
            <label className="label">Nama *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required placeholder="Grooming Lengkap" />
          </div>
          <div>
            <label className="label">Deskripsi</label>
            <input className="input" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="Mandi + potong bulu + kuku" />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="label">Harga (Rp) *</label>
              <MoneyInput value={form.price} onChange={(v) => setForm({ ...form, price: v })} required />
            </div>
            <div>
              <label className="label">Durasi (menit) *</label>
              <input className="input" type="number" min="5" value={form.duration_minutes} onChange={(e) => setForm({ ...form, duration_minutes: e.target.value })} required />
            </div>
          </div>
          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setOpen(false)}>Batal</button>
            <button className="btn-primary">Simpan</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
