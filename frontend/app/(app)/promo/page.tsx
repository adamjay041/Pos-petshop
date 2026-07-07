'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import MoneyInput from '@/components/MoneyInput';
import { api, useIsOwner } from '@/lib/api';
import { formatDate, formatRupiah } from '@/lib/format';
import type { Promo } from '@/lib/types';

const EMPTY = {
  name: '', description: '', type: 'percentage', value: '', applies_to: 'all',
  category_filter: '', min_purchase_amount: '', max_discount: '',
  start_date: '', end_date: '', is_stackable: false,
};

const TYPE_LABEL: Record<string, string> = {
  percentage: 'Diskon %',
  nominal: 'Potongan Rp',
  min_purchase: 'Min. Belanja',
};

export default function PromoPage() {
  const [items, setItems] = useState<Promo[]>([]);
  const [status, setStatus] = useState('active');
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Promo | null>(null);
  const [form, setForm] = useState(EMPTY);
  const [error, setError] = useState('');
  const owner = useIsOwner();

  const load = useCallback(async () => {
    const res = await api<Promo[]>('/promos', { params: { status, per_page: 100 } });
    setItems(res.data ?? []);
  }, [status]);

  useEffect(() => {
    load();
  }, [load]);

  function openCreate() {
    const today = new Date().toISOString().slice(0, 10);
    setEditing(null);
    setForm({ ...EMPTY, start_date: today, end_date: today });
    setError('');
    setOpen(true);
  }

  function openEdit(p: Promo) {
    setEditing(p);
    setForm({
      name: p.name, description: p.description, type: p.type, value: String(p.value),
      applies_to: p.applies_to, category_filter: p.category_filter,
      min_purchase_amount: p.min_purchase_amount ? String(p.min_purchase_amount) : '',
      max_discount: p.max_discount != null ? String(p.max_discount) : '',
      start_date: p.start_date.slice(0, 10), end_date: p.end_date.slice(0, 10),
      is_stackable: p.is_stackable,
    });
    setError('');
    setOpen(true);
  }

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    const body = {
      name: form.name,
      description: form.description,
      type: form.type,
      value: parseInt(form.value || '0', 10),
      applies_to: form.type === 'min_purchase' ? 'all' : form.applies_to,
      category_filter: form.applies_to === 'category' ? form.category_filter : '',
      min_purchase_amount: form.type === 'min_purchase' ? parseInt(form.min_purchase_amount || '0', 10) : 0,
      max_discount: form.max_discount ? parseInt(form.max_discount, 10) : null,
      start_date: new Date(`${form.start_date}T00:00:00`).toISOString(),
      end_date: new Date(`${form.end_date}T23:59:59`).toISOString(),
      is_stackable: form.is_stackable,
    };
    try {
      if (editing) {
        await api(`/promos/${editing.id}`, { method: 'PUT', body });
      } else {
        await api('/promos', { method: 'POST', body });
      }
      setOpen(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  async function deactivate(id: string) {
    if (!confirm('Nonaktifkan promo ini?')) return;
    await api(`/promos/${id}`, { method: 'DELETE' });
    load();
  }

  function valueLabel(p: Promo) {
    if (p.type === 'percentage') return `${p.value}%`;
    if (p.type === 'nominal') return formatRupiah(p.value);
    return `${p.value}% (min ${formatRupiah(p.min_purchase_amount)})`;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Promo & Diskon</h1>
        {owner && <button className="btn-primary" onClick={openCreate}>+ Promo</button>}
      </div>

      <div className="flex gap-2">
        {[
          ['active', 'Aktif'],
          ['upcoming', 'Akan Datang'],
          ['ended', 'Selesai'],
          ['', 'Semua'],
        ].map(([val, label]) => (
          <button key={val} className={status === val ? 'btn-primary' : 'btn-secondary'} onClick={() => setStatus(val)}>
            {label}
          </button>
        ))}
      </div>

      <div className="card overflow-x-auto p-0">
        <table className="w-full">
          <thead className="border-b border-gray-200 bg-gray-50">
            <tr>
              <th className="th">Nama</th>
              <th className="th">Tipe</th>
              <th className="th">Nilai</th>
              <th className="th">Periode</th>
              <th className="th">Status</th>
              <th className="th"></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {items.map((p) => (
              <tr key={p.id} className="hover:bg-gray-50">
                <td className="td">
                  <div className="font-medium">{p.name}</div>
                  {p.description && <div className="text-xs text-gray-500">{p.description}</div>}
                </td>
                <td className="td">{TYPE_LABEL[p.type]}</td>
                <td className="td">
                  {valueLabel(p)}
                  {p.max_discount != null && <div className="text-xs text-gray-500">max {formatRupiah(p.max_discount)}</div>}
                </td>
                <td className="td whitespace-nowrap">{formatDate(p.start_date)} – {formatDate(p.end_date)}</td>
                <td className="td">
                  <span className={`badge ${p.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'}`}>
                    {p.is_active ? 'aktif' : 'nonaktif'}
                  </span>
                </td>
                <td className="td text-right">
                  {owner && (
                    <div className="flex justify-end gap-1.5">
                      <button className="btn-secondary" onClick={() => openEdit(p)}>✏️</button>
                      {p.is_active && <button className="btn-secondary" onClick={() => deactivate(p.id)}>🚫</button>}
                    </div>
                  )}
                </td>
              </tr>
            ))}
            {items.length === 0 && (
              <tr><td className="td py-8 text-center text-gray-500" colSpan={6}>Tidak ada promo.</td></tr>
            )}
          </tbody>
        </table>
      </div>

      <Modal title={editing ? 'Edit Promo' : 'Promo Baru'} open={open} onClose={() => setOpen(false)} wide>
        <form onSubmit={save} className="space-y-4">
          <div>
            <label className="label">Nama promo *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required placeholder="Diskon 20% Shampoo" />
          </div>
          <div>
            <label className="label">Deskripsi</label>
            <input className="input" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="label">Tipe *</label>
              <select className="input" value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}>
                <option value="percentage">Diskon persentase (%)</option>
                <option value="nominal">Potongan nominal (Rp)</option>
                <option value="min_purchase">Diskon % dengan min. belanja</option>
              </select>
            </div>
            <div>
              <label className="label">{form.type === 'nominal' ? 'Potongan (Rp) *' : 'Diskon (%) *'}</label>
              {form.type === 'nominal' ? (
                <MoneyInput value={form.value} onChange={(v) => setForm({ ...form, value: v })} required />
              ) : (
                <input className="input" type="number" min="1" max="100" value={form.value} onChange={(e) => setForm({ ...form, value: e.target.value })} required />
              )}
            </div>
            {form.type === 'min_purchase' && (
              <div>
                <label className="label">Min. belanja (Rp) *</label>
                <MoneyInput value={form.min_purchase_amount} onChange={(v) => setForm({ ...form, min_purchase_amount: v })} required />
              </div>
            )}
            <div>
              <label className="label">Max diskon (Rp, opsional)</label>
              <MoneyInput value={form.max_discount} onChange={(v) => setForm({ ...form, max_discount: v })} placeholder="" />
            </div>
            {form.type !== 'min_purchase' && (
              <div>
                <label className="label">Berlaku untuk</label>
                <select className="input" value={form.applies_to} onChange={(e) => setForm({ ...form, applies_to: e.target.value })}>
                  <option value="all">Semua produk</option>
                  <option value="category">Kategori tertentu</option>
                </select>
              </div>
            )}
            {form.applies_to === 'category' && form.type !== 'min_purchase' && (
              <div>
                <label className="label">Kategori</label>
                <input className="input" value={form.category_filter} onChange={(e) => setForm({ ...form, category_filter: e.target.value })} placeholder="perawatan" />
              </div>
            )}
            <div>
              <label className="label">Mulai *</label>
              <input className="input" type="date" value={form.start_date} onChange={(e) => setForm({ ...form, start_date: e.target.value })} required />
            </div>
            <div>
              <label className="label">Selesai *</label>
              <input className="input" type="date" value={form.end_date} onChange={(e) => setForm({ ...form, end_date: e.target.value })} required />
            </div>
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={form.is_stackable} onChange={(e) => setForm({ ...form, is_stackable: e.target.checked })} />
            Bisa digabung dengan promo lain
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
