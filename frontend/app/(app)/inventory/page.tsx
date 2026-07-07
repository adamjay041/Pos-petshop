'use client';

import { useCallback, useEffect, useState } from 'react';
import Modal from '@/components/Modal';
import MoneyInput from '@/components/MoneyInput';
import { api } from '@/lib/api';
import { formatDateTime, formatRupiah } from '@/lib/format';
import type { Product, StockMovement } from '@/lib/types';

const EMPTY = { name: '', sku: '', category: '', price: '', cost_price: '', stock: '', min_stock: '', unit: 'pcs' };

const MOVEMENT_LABEL: Record<string, string> = {
  purchase: '📥 Pembelian',
  sale: '📤 Penjualan',
  adjustment: '🔧 Penyesuaian',
  damaged: '💔 Rusak',
  return: '↩️ Retur',
};

export default function InventoryPage() {
  const [items, setItems] = useState<Product[]>([]);
  const [movements, setMovements] = useState<StockMovement[]>([]);
  const [search, setSearch] = useState('');
  const [tab, setTab] = useState<'products' | 'movements'>('products');

  const [prodModal, setProdModal] = useState(false);
  const [editing, setEditing] = useState<Product | null>(null);
  const [form, setForm] = useState(EMPTY);

  const [stockModal, setStockModal] = useState(false);
  const [stockProduct, setStockProduct] = useState<Product | null>(null);
  const [stockForm, setStockForm] = useState({ direction: 'in', type: 'purchase', quantity: '', notes: '' });
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    const [p, m] = await Promise.all([
      api<Product[]>('/products', { params: { search, per_page: 100 } }),
      api<StockMovement[]>('/stock-movements', { params: { per_page: 50 } }),
    ]);
    setItems(p.data ?? []);
    setMovements(m.data ?? []);
  }, [search]);

  useEffect(() => {
    load();
  }, [load]);

  function openCreate() {
    setEditing(null);
    setForm(EMPTY);
    setError('');
    setProdModal(true);
  }

  function openEdit(p: Product) {
    setEditing(p);
    setForm({
      name: p.name, sku: p.sku, category: p.category,
      price: String(p.price), cost_price: String(p.cost_price),
      stock: String(p.stock), min_stock: String(p.min_stock), unit: p.unit,
    });
    setError('');
    setProdModal(true);
  }

  async function saveProduct(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    const body = {
      name: form.name, sku: form.sku, category: form.category,
      price: parseInt(form.price || '0', 10),
      cost_price: parseInt(form.cost_price || '0', 10),
      stock: parseInt(form.stock || '0', 10),
      min_stock: parseInt(form.min_stock || '0', 10),
      unit: form.unit,
    };
    try {
      if (editing) {
        await api(`/products/${editing.id}`, { method: 'PUT', body });
      } else {
        await api('/products', { method: 'POST', body });
      }
      setProdModal(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  function openStock(p: Product, direction: 'in' | 'out') {
    setStockProduct(p);
    setStockForm({ direction, type: direction === 'in' ? 'purchase' : 'sale', quantity: '', notes: '' });
    setError('');
    setStockModal(true);
  }

  async function saveStock(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    const qty = parseInt(stockForm.quantity || '0', 10);
    if (qty <= 0) {
      setError('Jumlah harus lebih dari 0');
      return;
    }
    try {
      await api(`/products/${stockProduct!.id}/stock`, {
        method: 'POST',
        body: {
          type: stockForm.type,
          quantity: stockForm.direction === 'in' ? qty : -qty,
          notes: stockForm.notes,
        },
      });
      setStockModal(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal mencatat stok');
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Inventory</h1>
        <button className="btn-primary" onClick={openCreate}>+ Produk</button>
      </div>

      <div className="flex gap-2">
        <button className={tab === 'products' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('products')}>Produk</button>
        <button className={tab === 'movements' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('movements')}>Riwayat Stok</button>
      </div>

      {tab === 'products' && (
        <>
          <input className="input max-w-sm" placeholder="🔍 Cari produk / SKU…" value={search} onChange={(e) => setSearch(e.target.value)} />
          <div className="card overflow-x-auto p-0">
            <table className="w-full">
              <thead className="border-b border-gray-200 bg-gray-50">
                <tr>
                  <th className="th">Produk</th>
                  <th className="th">Kategori</th>
                  <th className="th">Harga</th>
                  <th className="th">Stok</th>
                  <th className="th"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {items.map((p) => (
                  <tr key={p.id} className="hover:bg-gray-50">
                    <td className="td">
                      <div className="font-medium">{p.name}</div>
                      <div className="text-xs text-gray-500">{p.sku}</div>
                    </td>
                    <td className="td">{p.category || '—'}</td>
                    <td className="td">{formatRupiah(p.price)}</td>
                    <td className="td">
                      <span className={p.low_stock ? 'font-semibold text-red-600' : ''}>
                        {p.stock} {p.unit}
                      </span>
                      {p.low_stock && <span className="ml-1 text-xs text-red-500">⚠️ menipis</span>}
                    </td>
                    <td className="td text-right">
                      <div className="flex justify-end gap-1.5">
                        <button className="btn-secondary" onClick={() => openStock(p, 'in')}>📥 Masuk</button>
                        <button className="btn-secondary" onClick={() => openStock(p, 'out')}>📤 Keluar</button>
                        <button className="btn-secondary" onClick={() => openEdit(p)}>✏️</button>
                      </div>
                    </td>
                  </tr>
                ))}
                {items.length === 0 && (
                  <tr><td className="td py-8 text-center text-gray-500" colSpan={5}>Belum ada produk.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </>
      )}

      {tab === 'movements' && (
        <div className="card overflow-x-auto p-0">
          <table className="w-full">
            <thead className="border-b border-gray-200 bg-gray-50">
              <tr>
                <th className="th">Waktu</th>
                <th className="th">Produk</th>
                <th className="th">Tipe</th>
                <th className="th">Jumlah</th>
                <th className="th">Oleh</th>
                <th className="th">Catatan</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {movements.map((m) => (
                <tr key={m.id}>
                  <td className="td whitespace-nowrap">{formatDateTime(m.created_at)}</td>
                  <td className="td">{m.product_name}</td>
                  <td className="td">{MOVEMENT_LABEL[m.type] ?? m.type}</td>
                  <td className={`td font-semibold ${m.quantity > 0 ? 'text-green-600' : 'text-red-600'}`}>
                    {m.quantity > 0 ? `+${m.quantity}` : m.quantity}
                  </td>
                  <td className="td">{m.created_by_name}</td>
                  <td className="td text-gray-500">{m.notes || '—'}</td>
                </tr>
              ))}
              {movements.length === 0 && (
                <tr><td className="td py-8 text-center text-gray-500" colSpan={6}>Belum ada pergerakan stok.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* Product modal */}
      <Modal title={editing ? 'Edit Produk' : 'Produk Baru'} open={prodModal} onClose={() => setProdModal(false)} wide>
        <form onSubmit={saveProduct} className="grid grid-cols-2 gap-4">
          <div className="col-span-2">
            <label className="label">Nama *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </div>
          <div>
            <label className="label">SKU</label>
            <input className="input" value={form.sku} onChange={(e) => setForm({ ...form, sku: e.target.value })} />
          </div>
          <div>
            <label className="label">Kategori</label>
            <input className="input" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })} placeholder="makanan-kucing" />
          </div>
          <div>
            <label className="label">Harga jual (Rp) *</label>
            <MoneyInput value={form.price} onChange={(v) => setForm({ ...form, price: v })} required />
          </div>
          <div>
            <label className="label">Harga beli (Rp)</label>
            <MoneyInput value={form.cost_price} onChange={(v) => setForm({ ...form, cost_price: v })} />
          </div>
          {!editing && (
            <div>
              <label className="label">Stok awal</label>
              <input className="input" type="number" min="0" value={form.stock} onChange={(e) => setForm({ ...form, stock: e.target.value })} />
            </div>
          )}
          <div>
            <label className="label">Min. stok (alert)</label>
            <input className="input" type="number" min="0" value={form.min_stock} onChange={(e) => setForm({ ...form, min_stock: e.target.value })} />
          </div>
          <div>
            <label className="label">Satuan</label>
            <input className="input" value={form.unit} onChange={(e) => setForm({ ...form, unit: e.target.value })} />
          </div>
          {error && <p className="col-span-2 text-sm text-red-600">{error}</p>}
          <div className="col-span-2 flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setProdModal(false)}>Batal</button>
            <button className="btn-primary">Simpan</button>
          </div>
        </form>
      </Modal>

      {/* Stock in/out modal */}
      <Modal
        title={`${stockForm.direction === 'in' ? '📥 Stok Masuk' : '📤 Stok Keluar'} — ${stockProduct?.name ?? ''}`}
        open={stockModal}
        onClose={() => setStockModal(false)}
      >
        <form onSubmit={saveStock} className="space-y-4">
          <p className="text-sm text-gray-500">Stok saat ini: <b>{stockProduct?.stock} {stockProduct?.unit}</b></p>
          <div>
            <label className="label">Tipe</label>
            <select className="input" value={stockForm.type} onChange={(e) => setStockForm({ ...stockForm, type: e.target.value })}>
              {stockForm.direction === 'in' ? (
                <>
                  <option value="purchase">Pembelian dari supplier</option>
                  <option value="return">Retur (barang kembali)</option>
                  <option value="adjustment">Penyesuaian / koreksi</option>
                </>
              ) : (
                <>
                  <option value="sale">Penjualan</option>
                  <option value="damaged">Rusak / expired</option>
                  <option value="adjustment">Penyesuaian / koreksi</option>
                </>
              )}
            </select>
          </div>
          <div>
            <label className="label">Jumlah *</label>
            <input className="input" type="number" min="1" value={stockForm.quantity} onChange={(e) => setStockForm({ ...stockForm, quantity: e.target.value })} required />
          </div>
          <div>
            <label className="label">Catatan</label>
            <input className="input" value={stockForm.notes} onChange={(e) => setStockForm({ ...stockForm, notes: e.target.value })} placeholder="No. nota, alasan…" />
          </div>
          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setStockModal(false)}>Batal</button>
            <button className="btn-primary">Catat</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
