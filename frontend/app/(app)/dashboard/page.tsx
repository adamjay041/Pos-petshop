'use client';

import { useCallback, useEffect, useState } from 'react';
import { api } from '@/lib/api';
import { formatDateTime, speciesEmoji, STATUS_COLOR, STATUS_LABEL } from '@/lib/format';
import type { Appointment, Product } from '@/lib/types';

export default function DashboardPage() {
  const [reminders, setReminders] = useState<Appointment[]>([]);
  const [todayAppts, setTodayAppts] = useState<Appointment[]>([]);
  const [lowStock, setLowStock] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const today = new Date().toISOString().slice(0, 10);
      const [rem, appts, low] = await Promise.all([
        api<Appointment[]>('/reminders', { params: { hours: 48 } }),
        api<Appointment[]>('/appointments', { params: { date: today } }),
        api<Product[]>('/products', { params: { low_stock: true, per_page: 10 } }),
      ]);
      setReminders(rem.data ?? []);
      setTodayAppts(appts.data ?? []);
      setLowStock(low.data ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function markContacted(id: string) {
    await api(`/appointments/${id}/contacted`, { method: 'PATCH' });
    load();
  }

  if (loading) return <p className="text-gray-500">Memuat…</p>;

  const needContact = reminders.filter((r) => !r.contacted_at);

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Dashboard</h1>

      {/* Pengingat admin: hubungi client */}
      <section className="card border-amber-300 bg-amber-50">
        <h2 className="mb-1 font-semibold text-amber-900">
          📣 Pengingat: hubungi client ({needContact.length})
        </h2>
        <p className="mb-3 text-sm text-amber-800">
          Appointment grooming dalam 48 jam ke depan yang belum dikonfirmasi ke customer.
        </p>
        {needContact.length === 0 ? (
          <p className="text-sm text-amber-700">Semua client sudah dihubungi. 👍</p>
        ) : (
          <ul className="space-y-2">
            {needContact.map((a) => (
              <li key={a.id} className="flex items-center justify-between rounded-lg bg-white p-3 shadow-sm">
                <div className="text-sm">
                  <span className="font-medium">{a.customer_name}</span>
                  {a.customer_phone && <span className="text-gray-500"> · {a.customer_phone}</span>}
                  <div className="text-gray-600">
                    {speciesEmoji(a.pet_species)} {a.pet_name} — {a.service_name} · {formatDateTime(a.scheduled_at)}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {a.customer_phone && (
                    <a
                      className="btn-secondary"
                      target="_blank"
                      rel="noreferrer"
                      href={`https://wa.me/${a.customer_phone.replace(/^0/, '62').replace(/\D/g, '')}?text=${encodeURIComponent(
                        `Halo ${a.customer_name}! Reminder appointment grooming ${a.pet_name} pada ${formatDateTime(a.scheduled_at)} di Petshot 🐾`
                      )}`}
                    >
                      WA
                    </a>
                  )}
                  <button className="btn-primary" onClick={() => markContacted(a.id)}>
                    ✓ Sudah dihubungi
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>

      <div className="grid gap-6 lg:grid-cols-2">
        <section className="card">
          <h2 className="mb-3 font-semibold">📅 Appointment hari ini ({todayAppts.length})</h2>
          {todayAppts.length === 0 ? (
            <p className="text-sm text-gray-500">Tidak ada appointment hari ini.</p>
          ) : (
            <ul className="divide-y divide-gray-100">
              {todayAppts.map((a) => (
                <li key={a.id} className="flex items-center justify-between py-2 text-sm">
                  <span>
                    {formatDateTime(a.scheduled_at)} — {speciesEmoji(a.pet_species)} {a.pet_name} ({a.customer_name})
                  </span>
                  <span className={`badge ${STATUS_COLOR[a.status]}`}>{STATUS_LABEL[a.status]}</span>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="card">
          <h2 className="mb-3 font-semibold">⚠️ Stok menipis ({lowStock.length})</h2>
          {lowStock.length === 0 ? (
            <p className="text-sm text-gray-500">Semua stok aman.</p>
          ) : (
            <ul className="divide-y divide-gray-100">
              {lowStock.map((p) => (
                <li key={p.id} className="flex items-center justify-between py-2 text-sm">
                  <span>{p.name}</span>
                  <span className="font-medium text-red-600">
                    {p.stock} {p.unit} (min {p.min_stock})
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </div>
  );
}
