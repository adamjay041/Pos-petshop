'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import { api } from '@/lib/api';
import { formatDateTime, formatRupiah } from '@/lib/format';
import type { ListMeta, Sale } from '@/lib/types';

const PAYMENT_LABEL: Record<string, string> = { cash: 'Tunai', qris: 'QRIS', transfer: 'Transfer' };

export default function SalesPage() {
  const [sales, setSales] = useState<Sale[]>([]);
  const [meta, setMeta] = useState<ListMeta | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [detail, setDetail] = useState<Sale | null>(null);

  const load = useCallback(async () => {
    const res = await api<Sale[]>('/sales', { params: { search, page, per_page: 20 } });
    setSales(res.data ?? []);
    setMeta(res.meta ?? null);
  }, [search, page]);

  useEffect(() => {
    load();
  }, [load]);

  async function openDetail(id: string) {
    const res = await api<Sale>(`/sales/${id}`);
    setDetail(res.data);
  }

  const totalPages = meta ? Math.max(1, Math.ceil(meta.total / meta.per_page)) : 1;

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">🧾 Riwayat Transaksi</h1>
        <input
          className="input w-72"
          placeholder="Cari invoice / nama customer…"
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            setPage(1);
          }}
        />
      </div>

      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left text-gray-500">
              <th className="py-2">Invoice</th>
              <th>Waktu</th>
              <th>Member</th>
              <th>Kasir</th>
              <th>Metode</th>
              <th className="text-right">Total</th>
            </tr>
          </thead>
          <tbody>
            {sales.map((s) => (
              <tr key={s.id} className="cursor-pointer border-b last:border-0 hover:bg-gray-50" onClick={() => openDetail(s.id)}>
                <td className="py-2 font-mono">{s.invoice_no}</td>
                <td>{formatDateTime(s.created_at)}</td>
                <td>{s.customer_name ? `${s.pet_name ? s.pet_name + ' — ' : ''}${s.customer_name}` : '—'}</td>
                <td>{s.cashier_name}</td>
                <td><span className="badge bg-gray-100 text-gray-700">{PAYMENT_LABEL[s.payment_method] ?? s.payment_method}</span></td>
                <td className="text-right font-semibold">{formatRupiah(s.total)}</td>
              </tr>
            ))}
            {sales.length === 0 && (
              <tr><td colSpan={6} className="py-6 text-center text-gray-500">Belum ada transaksi.</td></tr>
            )}
          </tbody>
        </table>
      </div>

      {meta && totalPages > 1 && (
        <div className="flex items-center justify-end gap-2 text-sm">
          <button className="btn-secondary" disabled={page <= 1} onClick={() => setPage(page - 1)}>‹</button>
          <span>Hal {page} / {totalPages}</span>
          <button className="btn-secondary" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>›</button>
        </div>
      )}

      <Modal title={detail?.invoice_no ?? ''} open={!!detail} onClose={() => setDetail(null)}>
        {detail && (
          <div className="space-y-3 text-sm">
            <div className="text-gray-500">
              {formatDateTime(detail.created_at)} · Kasir: {detail.cashier_name}
              {detail.customer_name && <> · Member: {detail.pet_name && `${detail.pet_name} — `}{detail.customer_name}</>}
            </div>
            <ul className="space-y-1">
              {detail.items.map((it) => (
                <li key={it.id} className="flex justify-between">
                  <span>{it.item_type === 'service' && '✂️ '}{it.item_name} · {it.quantity} × {formatRupiah(it.unit_price)}</span>
                  <span>{formatRupiah(it.subtotal)}</span>
                </li>
              ))}
            </ul>
            <div className="space-y-1 border-t pt-2">
              <div className="flex justify-between"><span>Subtotal</span><span>{formatRupiah(detail.subtotal)}</span></div>
              {detail.discount > 0 && (
                <div className="flex justify-between text-red-600"><span>Diskon</span><span>-{formatRupiah(detail.discount)}</span></div>
              )}
              {detail.member_discount > 0 && (
                <div className="flex justify-between text-green-700"><span>Diskon member</span><span>-{formatRupiah(detail.member_discount)}</span></div>
              )}
              <div className="flex justify-between font-bold"><span>Total</span><span>{formatRupiah(detail.total)}</span></div>
              <div className="flex justify-between">
                <span>{PAYMENT_LABEL[detail.payment_method] ?? detail.payment_method}</span>
                <span>{formatRupiah(detail.paid_amount)} (kembali {formatRupiah(detail.change_amount)})</span>
              </div>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
