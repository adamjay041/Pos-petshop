'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import { api } from '@/lib/api';
import { formatRupiah, formatTime, speciesEmoji, STATUS_COLOR, STATUS_LABEL } from '@/lib/format';
import type { Appointment, Customer, CustomerMembership, Pet, RewardStatus, Service, User } from '@/lib/types';

export default function AppointmentsPage() {
  const [date, setDate] = useState(() => new Date().toISOString().slice(0, 10));
  const [items, setItems] = useState<Appointment[]>([]);
  const [open, setOpen] = useState(false);
  const [error, setError] = useState('');

  // Booking form state
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [pets, setPets] = useState<Pet[]>([]);
  const [services, setServices] = useState<Service[]>([]);
  const [groomers, setGroomers] = useState<User[]>([]);
  const [memberships, setMemberships] = useState<CustomerMembership[]>([]);
  const [reward, setReward] = useState<RewardStatus | null>(null);
  const [form, setForm] = useState({
    customer_id: '', pet_id: '', service_id: '', groomer_id: '',
    date: '', time: '10:00', notes: '', payment: 'normal' as 'normal' | 'reward' | 'membership',
    membership_id: '',
  });

  const load = useCallback(async () => {
    const res = await api<Appointment[]>('/appointments', { params: { date, per_page: 100 } });
    setItems(res.data ?? []);
  }, [date]);

  useEffect(() => {
    load();
  }, [load]);

  async function openBooking() {
    setError('');
    const today = new Date().toISOString().slice(0, 10);
    setForm({ customer_id: '', pet_id: '', service_id: '', groomer_id: '', date: today, time: '10:00', notes: '', payment: 'normal', membership_id: '' });
    setPets([]);
    setMemberships([]);
    setReward(null);
    const [c, s, g] = await Promise.all([
      api<Customer[]>('/customers', { params: { per_page: 200 } }),
      api<Service[]>('/services', { params: { active: true } }),
      api<User[]>('/groomers'),
    ]);
    setCustomers(c.data ?? []);
    setServices(s.data ?? []);
    setGroomers(g.data ?? []);
    setOpen(true);
  }

  async function selectCustomer(customerId: string) {
    setForm((f) => ({ ...f, customer_id: customerId, pet_id: '', membership_id: '', payment: 'normal' }));
    if (!customerId) return;
    const [p, m, r] = await Promise.all([
      api<Pet[]>(`/customers/${customerId}/pets`),
      api<CustomerMembership[]>(`/customers/${customerId}/memberships`, { params: { active: true } }),
      api<RewardStatus>(`/customers/${customerId}/grooming-reward`),
    ]);
    setPets(p.data ?? []);
    setMemberships(m.data ?? []);
    setReward(r.data);
  }

  const matchingMemberships = memberships.filter((m) => m.service_id === form.service_id);
  const selectedService = services.find((s) => s.id === form.service_id);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    try {
      await api('/appointments', {
        method: 'POST',
        body: {
          customer_id: form.customer_id,
          pet_id: form.pet_id,
          service_id: form.service_id,
          groomer_id: form.groomer_id || null,
          membership_id: form.payment === 'membership' ? form.membership_id : null,
          use_reward: form.payment === 'reward',
          scheduled_at: new Date(`${form.date}T${form.time}:00`).toISOString(),
          notes: form.notes,
        },
      });
      setOpen(false);
      setDate(form.date);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal membuat appointment');
    }
  }

  async function changeStatus(id: string, status: string) {
    let cancel_reason = '';
    if (status === 'cancelled') {
      cancel_reason = prompt('Alasan cancel?') ?? '';
      if (!cancel_reason) return;
    }
    try {
      await api(`/appointments/${id}/status`, { method: 'PATCH', body: { status, cancel_reason } });
      load();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Gagal mengubah status');
    }
  }

  const NEXT_ACTIONS: Record<string, { status: string; label: string }[]> = {
    pending: [
      { status: 'confirmed', label: '✓ Konfirmasi' },
      { status: 'cancelled', label: '✕ Batal' },
    ],
    confirmed: [
      { status: 'in_progress', label: '▶ Mulai' },
      { status: 'cancelled', label: '✕ Batal' },
    ],
    in_progress: [
      { status: 'done', label: '✅ Selesai' },
      { status: 'cancelled', label: '✕ Batal' },
    ],
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Appointment Grooming</h1>
        <button className="btn-primary" onClick={openBooking}>+ Booking</button>
      </div>

      <input type="date" className="input max-w-xs" value={date} onChange={(e) => setDate(e.target.value)} />

      <div className="space-y-3">
        {items.length === 0 && <p className="card text-sm text-gray-500">Tidak ada appointment di tanggal ini.</p>}
        {items.map((a) => (
          <div key={a.id} className="card flex items-center justify-between">
            <div>
              <div className="flex items-center gap-2">
                <span className="text-lg font-semibold">{formatTime(a.scheduled_at)}</span>
                <span className={`badge ${STATUS_COLOR[a.status]}`}>{STATUS_LABEL[a.status]}</span>
                {a.is_reward && <span className="badge bg-purple-100 text-purple-700">🎁 Reward gratis</span>}
                {a.is_membership && <span className="badge bg-blue-100 text-blue-700">🎫 Membership</span>}
              </div>
              <div className="mt-1 text-sm text-gray-700">
                {speciesEmoji(a.pet_species)} <span className="font-medium">{a.pet_name}</span> ({a.customer_name}) — {a.service_name} · {a.duration_minutes} mnt
                {a.groomer_name && <> · 👨‍🔧 {a.groomer_name}</>}
              </div>
              <div className="text-sm text-gray-500">
                {a.price_snapshot > 0 ? formatRupiah(a.price_snapshot) : 'Gratis'}
                {a.notes && <> · 📝 {a.notes}</>}
              </div>
            </div>
            <div className="flex gap-2">
              {(NEXT_ACTIONS[a.status] ?? []).map((act) => (
                <button
                  key={act.status}
                  className={act.status === 'cancelled' ? 'btn-secondary' : 'btn-primary'}
                  onClick={() => changeStatus(a.id, act.status)}
                >
                  {act.label}
                </button>
              ))}
            </div>
          </div>
        ))}
      </div>

      <Modal title="Booking Grooming" open={open} onClose={() => setOpen(false)} wide>
        <form onSubmit={submit} className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="label">Customer *</label>
              <select className="input" value={form.customer_id} onChange={(e) => selectCustomer(e.target.value)} required>
                <option value="">— pilih —</option>
                {customers.map((c) => (
                  <option key={c.id} value={c.id}>{c.name}{c.phone ? ` (${c.phone})` : ''}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">Pet *</label>
              <select className="input" value={form.pet_id} onChange={(e) => setForm({ ...form, pet_id: e.target.value })} required disabled={!form.customer_id}>
                <option value="">— pilih —</option>
                {pets.map((p) => (
                  <option key={p.id} value={p.id}>{p.name} ({p.species}{p.breed ? ` · ${p.breed}` : ''})</option>
                ))}
              </select>
              {form.customer_id && pets.length === 0 && (
                <p className="mt-1 text-xs text-amber-600">Customer belum punya pet — tambahkan dulu di halaman customer.</p>
              )}
            </div>
            <div>
              <label className="label">Layanan *</label>
              <select className="input" value={form.service_id} onChange={(e) => setForm({ ...form, service_id: e.target.value, payment: 'normal', membership_id: '' })} required>
                <option value="">— pilih —</option>
                {services.map((s) => (
                  <option key={s.id} value={s.id}>{s.name} — {formatRupiah(s.price)} ({s.duration_minutes} mnt)</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">Groomer</label>
              <select className="input" value={form.groomer_id} onChange={(e) => setForm({ ...form, groomer_id: e.target.value })}>
                <option value="">— bebas —</option>
                {groomers.map((g) => (
                  <option key={g.id} value={g.id}>{g.name}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">Tanggal *</label>
              <input type="date" className="input" value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} required />
            </div>
            <div>
              <label className="label">Jam *</label>
              <input type="time" className="input" value={form.time} onChange={(e) => setForm({ ...form, time: e.target.value })} required />
            </div>
          </div>

          {/* Pembayaran: normal / reward / membership */}
          {form.service_id && (
            <div className="rounded-lg border border-gray-200 p-3">
              <div className="label">Pembayaran</div>
              <div className="space-y-2 text-sm">
                <label className="flex items-center gap-2">
                  <input type="radio" checked={form.payment === 'normal'} onChange={() => setForm({ ...form, payment: 'normal', membership_id: '' })} />
                  Bayar normal — {selectedService ? formatRupiah(selectedService.price) : ''}
                </label>
                {reward?.eligible && (
                  <label className="flex items-center gap-2">
                    <input type="radio" checked={form.payment === 'reward'} onChange={() => setForm({ ...form, payment: 'reward', membership_id: '' })} />
                    🎁 Pakai reward {reward.threshold}x grooming — <span className="font-semibold text-brand-700">GRATIS</span>
                  </label>
                )}
                {matchingMemberships.map((m) => (
                  <label key={m.id} className="flex items-center gap-2">
                    <input
                      type="radio"
                      checked={form.payment === 'membership' && form.membership_id === m.id}
                      onChange={() => setForm({ ...form, payment: 'membership', membership_id: m.id })}
                    />
                    🎫 {m.type_name} (sisa {m.remaining_sessions}/{m.total_sessions}) — Rp 0
                  </label>
                ))}
              </div>
              {reward && !reward.eligible && reward.enabled && (
                <p className="mt-2 text-xs text-gray-500">
                  Kartu grooming: {reward.progress}/{reward.threshold} menuju gratis.
                </p>
              )}
            </div>
          )}

          <div>
            <label className="label">Catatan</label>
            <textarea className="input" rows={2} value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} placeholder="Pet takut air, gentle handling…" />
          </div>

          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setOpen(false)}>Batal</button>
            <button className="btn-primary">Buat Appointment ✓</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
