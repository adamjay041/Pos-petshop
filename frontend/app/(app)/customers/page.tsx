'use client';

import Link from 'next/link';
import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import { api } from '@/lib/api';
import type { Customer } from '@/lib/types';

const EMPTY = { name: '', phone: '', email: '', address: '', notif_consent: false };

export default function CustomersPage() {
  const [items, setItems] = useState<Customer[]>([]);
  const [search, setSearch] = useState('');
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Customer | null>(null);
  const [form, setForm] = useState(EMPTY);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    const res = await api<Customer[]>('/customers', { params: { search, per_page: 100 } });
    setItems(res.data ?? []);
  }, [search]);

  useEffect(() => {
    load();
  }, [load]);

  function openCreate() {
    setEditing(null);
    setForm(EMPTY);
    setError('');
    setOpen(true);
  }

  function openEdit(c: Customer) {
    setEditing(c);
    setForm({ name: c.name, phone: c.phone, email: c.email, address: c.address, notif_consent: c.notif_consent });
    setError('');
    setOpen(true);
  }

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    try {
      if (editing) {
        await api(`/customers/${editing.id}`, { method: 'PUT', body: form });
      } else {
        await api('/customers', { method: 'POST', body: form });
      }
      setOpen(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Customer & Pet</h1>
        <button className="btn-primary" onClick={openCreate}>+ Customer</button>
      </div>

      <input
        className="input max-w-sm"
        placeholder="🔍 Cari nama / telepon…"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />

      <div className="card overflow-x-auto p-0">
        <table className="w-full">
          <thead className="border-b border-gray-200 bg-gray-50">
            <tr>
              <th className="th">Nama</th>
              <th className="th">Telepon</th>
              <th className="th">Pet</th>
              <th className="th">Consent WA</th>
              <th className="th"></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {items.map((c) => (
              <tr key={c.id} className="hover:bg-gray-50">
                <td className="td font-medium">
                  <Link href={`/customers/${c.id}`} className="text-brand-700 hover:underline">
                    {c.name}
                  </Link>
                </td>
                <td className="td">{c.phone || '—'}</td>
                <td className="td">{c.pet_count} 🐾</td>
                <td className="td">{c.notif_consent ? '✅' : '—'}</td>
                <td className="td text-right">
                  <button className="btn-secondary" onClick={() => openEdit(c)}>✏️ Edit</button>
                </td>
              </tr>
            ))}
            {items.length === 0 && (
              <tr>
                <td className="td py-8 text-center text-gray-500" colSpan={5}>
                  Belum ada customer.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <Modal title={editing ? 'Edit Customer' : 'Customer Baru'} open={open} onClose={() => setOpen(false)}>
        <form onSubmit={save} className="space-y-4">
          <div>
            <label className="label">Nama *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </div>
          <div>
            <label className="label">Telepon (WA)</label>
            <input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} placeholder="08123456789" />
          </div>
          <div>
            <label className="label">Email</label>
            <input className="input" type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          </div>
          <div>
            <label className="label">Alamat</label>
            <textarea className="input" rows={2} value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={form.notif_consent}
              onChange={(e) => setForm({ ...form, notif_consent: e.target.checked })}
            />
            Setuju dihubungi via WhatsApp (UU PDP)
          </label>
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
