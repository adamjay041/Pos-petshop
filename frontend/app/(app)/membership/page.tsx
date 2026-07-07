'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import MoneyInput from '@/components/MoneyInput';
import { api, useIsOwner } from '@/lib/api';
import { formatDate, formatRupiah } from '@/lib/format';
import type { CustomerMembership, MembershipType, Service } from '@/lib/types';

const EMPTY = {
  name: '', description: '', service_id: '', total_sessions: '10', price: '', validity_days: '180',
  discount_percent: '0', free_pickup: false,
};

export default function MembershipPage() {
  const [types, setTypes] = useState<MembershipType[]>([]);
  const [sold, setSold] = useState<CustomerMembership[]>([]);
  const [services, setServices] = useState<Service[]>([]);
  const [tab, setTab] = useState<'types' | 'sold'>('types');
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<MembershipType | null>(null);
  const [form, setForm] = useState(EMPTY);
  const [error, setError] = useState('');
  const owner = useIsOwner();

  const load = useCallback(async () => {
    const [t, s, svc] = await Promise.all([
      api<MembershipType[]>('/membership-types'),
      api<CustomerMembership[]>('/memberships', { params: { per_page: 100 } }),
      api<Service[]>('/services', { params: { active: true } }),
    ]);
    setTypes(t.data ?? []);
    setSold(s.data ?? []);
    setServices(svc.data ?? []);
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  function openCreate() {
    setEditing(null);
    setForm({ ...EMPTY, service_id: services[0]?.id ?? '' });
    setError('');
    setOpen(true);
  }

  function openEdit(t: MembershipType) {
    setEditing(t);
    setForm({
      name: t.name, description: t.description, service_id: t.service_id ?? '',
      total_sessions: String(t.total_sessions || 10), price: String(t.price), validity_days: String(t.validity_days),
      discount_percent: String(t.discount_percent), free_pickup: t.free_pickup,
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
      service_id: form.service_id || null,
      total_sessions: form.service_id ? parseInt(form.total_sessions || '0', 10) : 0,
      price: parseInt(form.price || '0', 10),
      validity_days: parseInt(form.validity_days || '0', 10),
      discount_percent: parseInt(form.discount_percent || '0', 10),
      free_pickup: form.free_pickup,
    };
    try {
      if (editing) {
        await api(`/membership-types/${editing.id}`, { method: 'PUT', body });
      } else {
        await api('/membership-types', { method: 'POST', body });
      }
      setOpen(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  async function deactivate(id: string) {
    if (!confirm('Nonaktifkan paket ini?')) return;
    await api(`/membership-types/${id}`, { method: 'DELETE' });
    load();
  }

  const selectedService = services.find((s) => s.id === form.service_id);
  const normalPrice = selectedService ? selectedService.price * parseInt(form.total_sessions || '0', 10) : 0;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Membership</h1>
        {owner && <button className="btn-primary" onClick={openCreate}>+ Paket Membership</button>}
      </div>

      <div className="flex gap-2">
        <button className={tab === 'types' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('types')}>Paket</button>
        <button className={tab === 'sold' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('sold')}>Member Aktif</button>
      </div>

      {tab === 'types' && (
        <div className="grid gap-4 md:grid-cols-2">
          {types.map((t) => (
            <div key={t.id} className="card">
              <div className="flex items-start justify-between">
                <div>
                  <h3 className="font-semibold">{t.name}</h3>
                  <p className="text-sm text-gray-500">
                    {t.service_id ? `${t.service_name} · ${t.total_sessions} sesi · ` : ''}{t.validity_days} hari
                  </p>
                  <div className="mt-1 flex flex-wrap gap-1">
                    {t.discount_percent > 0 && (
                      <span className="badge bg-green-100 text-green-800">💸 Diskon {t.discount_percent}%</span>
                    )}
                    {t.free_pickup && <span className="badge bg-blue-100 text-blue-800">🚚 Antar jemput</span>}
                  </div>
                </div>
                {owner && (
                  <div className="flex gap-1">
                    <button className="text-gray-500 hover:text-brand-600" onClick={() => openEdit(t)}>✏️</button>
                    {t.is_active && <button className="text-gray-500 hover:text-red-600" onClick={() => deactivate(t.id)}>🚫</button>}
                  </div>
                )}
              </div>
              <div className="mt-3 text-lg font-bold text-brand-700">{formatRupiah(t.price)}</div>
              {t.savings > 0 && (
                <div className="text-sm text-gray-500">
                  <span className="line-through">{formatRupiah(t.normal_price)}</span>{' '}
                  <span className="text-brand-600">hemat {formatRupiah(t.savings)}</span>
                </div>
              )}
              {!t.is_active && <span className="badge mt-2 bg-gray-100 text-gray-600">nonaktif</span>}
            </div>
          ))}
          {types.length === 0 && <p className="card text-sm text-gray-500">Belum ada paket. Contoh: “Paket 10x Grooming, bayar 8x”.</p>}
        </div>
      )}

      {tab === 'sold' && (
        <div className="card overflow-x-auto p-0">
          <table className="w-full">
            <thead className="border-b border-gray-200 bg-gray-50">
              <tr>
                <th className="th">Customer</th>
                <th className="th">Paket</th>
                <th className="th">Sisa Sesi</th>
                <th className="th">Berlaku s/d</th>
                <th className="th">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {sold.map((m) => (
                <tr key={m.id}>
                  <td className="td font-medium">{m.customer_name}</td>
                  <td className="td">
                    {m.type_name}
                    <span className="ml-1 text-xs text-gray-500">
                      {m.discount_percent > 0 && `💸${m.discount_percent}% `}
                      {m.free_pickup && '🚚'}
                    </span>
                  </td>
                  <td className="td">{m.total_sessions > 0 ? `${m.remaining_sessions}/${m.total_sessions}` : '—'}</td>
                  <td className="td">{formatDate(m.expires_at)} ({m.days_remaining} hari)</td>
                  <td className="td">
                    <span className={`badge ${m.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'}`}>{m.status}</span>
                  </td>
                </tr>
              ))}
              {sold.length === 0 && (
                <tr><td className="td py-8 text-center text-gray-500" colSpan={5}>Belum ada membership terjual. Jual dari halaman detail customer.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      )}

      <Modal title={editing ? 'Edit Paket' : 'Paket Membership Baru'} open={open} onClose={() => setOpen(false)}>
        <form onSubmit={save} className="space-y-4">
          <div>
            <label className="label">Nama paket *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required placeholder="Paket 10x Grooming Lengkap" />
          </div>
          <div>
            <label className="label">Paket sesi grooming (opsional)</label>
            <select className="input" value={form.service_id} onChange={(e) => setForm({ ...form, service_id: e.target.value })}>
              <option value="">— tanpa paket sesi grooming —</option>
              {services.map((s) => (
                <option key={s.id} value={s.id}>{s.name} ({formatRupiah(s.price)})</option>
              ))}
            </select>
          </div>
          <div className="grid grid-cols-2 gap-4">
            {form.service_id && (
              <div>
                <label className="label">Jumlah sesi *</label>
                <input className="input" type="number" min="1" value={form.total_sessions} onChange={(e) => setForm({ ...form, total_sessions: e.target.value })} required />
              </div>
            )}
            <div>
              <label className="label">Masa berlaku (hari) *</label>
              <input className="input" type="number" min="1" value={form.validity_days} onChange={(e) => setForm({ ...form, validity_days: e.target.value })} required />
            </div>
          </div>
          <fieldset className="rounded-lg border border-gray-200 p-3">
            <legend className="px-1 text-sm font-medium text-gray-600">Benefit tambahan</legend>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label className="label">💸 Diskon transaksi kasir (%)</label>
                <input
                  className="input" type="number" min="0" max="100"
                  value={form.discount_percent}
                  onChange={(e) => setForm({ ...form, discount_percent: e.target.value })}
                />
                <p className="mt-1 text-xs text-gray-500">Otomatis terpotong di kasir selama membership aktif.</p>
              </div>
              <label className="flex cursor-pointer items-center gap-2 text-sm sm:mt-6">
                <input
                  type="checkbox"
                  checked={form.free_pickup}
                  onChange={(e) => setForm({ ...form, free_pickup: e.target.checked })}
                />
                🚚 Free antar jemput
              </label>
            </div>
          </fieldset>
          <div>
            <label className="label">Harga paket (Rp) *</label>
            <MoneyInput value={form.price} onChange={(v) => setForm({ ...form, price: v })} required />
            {normalPrice > 0 && (
              <p className="mt-1 text-xs text-gray-500">
                Harga normal {form.total_sessions}x: {formatRupiah(normalPrice)}
                {form.price && parseInt(form.price, 10) < normalPrice && (
                  <> → hemat {formatRupiah(normalPrice - parseInt(form.price, 10))}</>
                )}
              </p>
            )}
          </div>
          <div>
            <label className="label">Deskripsi</label>
            <input className="input" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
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
