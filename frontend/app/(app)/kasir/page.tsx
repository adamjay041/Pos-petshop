'use client';

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import CameraScanner from '@/components/CameraScanner';
import Modal from '@/components/Modal';
import MoneyInput from '@/components/MoneyInput';
import { api, ApiError, currentUser } from '@/lib/api';
import { barcodeSvg } from '@/lib/barcode';
import { formatDateTime, formatRupiah, speciesEmoji } from '@/lib/format';
import {
  listPendingSales,
  newClientRef,
  queueSale,
  removePendingSale,
  syncPendingSales,
  type PendingSale,
} from '@/lib/offline';
import type { Customer, CustomerMembership, MemberScan, Pet, Product, Sale, Service } from '@/lib/types';

// Member bisa dipasang lewat scan kartu (pet pasti ada) atau dipilih manual
// (boleh tanpa pet — transaksi tetap terhubung ke customer).
interface MemberState {
  pet: Pet | null;
  customer: Customer;
  memberships: CustomerMembership[];
}

interface CartItem {
  type: 'product' | 'service';
  id: string;
  name: string;
  price: number;
  maxQty: number | null; // stok untuk produk, null untuk layanan
  quantity: number;
}

const MEMBER_CODE_RE = /^PS[0-9A-Z]{8}$/;

const PAYMENT_LABEL: Record<string, string> = { cash: 'Tunai', qris: 'QRIS', transfer: 'Transfer' };

export default function KasirPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [services, setServices] = useState<Service[]>([]);
  const [tab, setTab] = useState<'produk' | 'layanan'>('produk');
  const [search, setSearch] = useState('');
  const [scanValue, setScanValue] = useState('');
  const [cart, setCart] = useState<CartItem[]>([]);
  const [member, setMember] = useState<MemberState | null>(null);
  const [pickerOpen, setPickerOpen] = useState(false);
  const [custSearch, setCustSearch] = useState('');
  const [custResults, setCustResults] = useState<Customer[]>([]);
  const [pickerCust, setPickerCust] = useState<Customer | null>(null);
  const [pickerPets, setPickerPets] = useState<Pet[]>([]);
  const [pickerMemberships, setPickerMemberships] = useState<CustomerMembership[]>([]);
  const [discount, setDiscount] = useState('');
  const [payment, setPayment] = useState<'cash' | 'qris' | 'transfer'>('cash');
  const [paid, setPaid] = useState('');
  const [message, setMessage] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);
  const [scannerOpen, setScannerOpen] = useState(false);
  const [receipt, setReceipt] = useState<Sale | null>(null);
  const [receiptOffline, setReceiptOffline] = useState(false);
  const [pendingList, setPendingList] = useState<PendingSale[]>([]);
  const [pendingOpen, setPendingOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const scanRef = useRef<HTMLInputElement>(null);

  const load = useCallback(async () => {
    const [p, s] = await Promise.all([
      api<Product[]>('/products', { params: { per_page: 200 } }),
      api<Service[]>('/services'),
    ]);
    setProducts((p.data ?? []).filter((x) => x.is_active));
    setServices((s.data ?? []).filter((x) => x.is_active));
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  // --- Antrian transaksi offline (Fase C) ---

  const refreshPending = useCallback(async () => {
    setPendingList(await listPendingSales().catch(() => []));
  }, []);

  const doSync = useCallback(async () => {
    const r = await syncPendingSales();
    if (r.synced > 0) {
      flash('ok', `✅ ${r.synced} transaksi offline tersinkron`);
      load(); // stok berubah setelah sync
    }
    if (r.failed > 0) {
      flash('err', `⚠️ ${r.failed} transaksi ditolak server — cek daftar offline`);
    }
    refreshPending();
  }, [load, refreshPending]);

  useEffect(() => {
    refreshPending();
    doSync(); // sisa antrian dari sesi sebelumnya
    window.addEventListener('online', doSync);
    return () => window.removeEventListener('online', doSync);
  }, [doSync, refreshPending]);

  function flash(type: 'ok' | 'err', text: string) {
    setMessage({ type, text });
    setTimeout(() => setMessage(null), 3000);
  }

  function addToCart(item: Omit<CartItem, 'quantity'>) {
    setCart((prev) => {
      const found = prev.find((it) => it.type === item.type && it.id === item.id);
      if (found) {
        const next = found.quantity + 1;
        if (item.maxQty != null && next > item.maxQty) return prev;
        return prev.map((it) => (it.type === item.type && it.id === item.id ? { ...it, quantity: next } : it));
      }
      return [...prev, { ...item, quantity: 1 }];
    });
  }

  function setQty(item: CartItem, qty: number) {
    setCart((prev) =>
      qty <= 0
        ? prev.filter((it) => !(it.type === item.type && it.id === item.id))
        : prev.map((it) => (it.type === item.type && it.id === item.id ? { ...it, quantity: qty } : it))
    );
  }

  // Satu pintu untuk semua hasil scan: barcode reader fisik (input + Enter)
  // maupun kamera. Kode member (PSXXXXXXXX) → pasang member; selain itu → cari produk by SKU.
  const handleCode = useCallback(
    async (raw: string) => {
      const code = raw.trim().toUpperCase();
      if (!code) return;
      if (MEMBER_CODE_RE.test(code)) {
        try {
          const res = await api<MemberScan>(`/members/${code}`);
          setMember(res.data);
          flash('ok', `Member: ${res.data.pet.name} (${res.data.customer.name})`);
          return;
        } catch (err) {
          if (!(err instanceof ApiError && err.status === 404)) {
            flash('err', err instanceof Error ? err.message : 'Gagal scan member');
            return;
          }
          // 404 → mungkin bukan kartu member, lanjut coba sebagai SKU produk
        }
      }
      const bySku = products.find((p) => p.sku.toUpperCase() === code);
      if (bySku) {
        addToCart({ type: 'product', id: bySku.id, name: bySku.name, price: bySku.price, maxQty: bySku.stock });
        flash('ok', `+ ${bySku.name}`);
        return;
      }
      flash('err', `Kode "${code}" tidak dikenali (bukan kartu member / SKU produk)`);
    },
    [products]
  );

  function onScanSubmit(e: React.FormEvent) {
    e.preventDefault();
    handleCode(scanValue);
    setScanValue('');
  }

  // --- Pilih member manual (tanpa scan) ---

  useEffect(() => {
    if (!pickerOpen) return;
    const t = setTimeout(async () => {
      const res = await api<Customer[]>('/customers', { params: { search: custSearch, per_page: 20 } });
      setCustResults(res.data ?? []);
    }, 250);
    return () => clearTimeout(t);
  }, [pickerOpen, custSearch]);

  function openPicker() {
    setCustSearch('');
    setPickerCust(null);
    setPickerPets([]);
    setPickerOpen(true);
  }

  async function chooseCustomer(c: Customer) {
    const [petsRes, memRes] = await Promise.all([
      api<Pet[]>(`/customers/${c.id}/pets`),
      api<CustomerMembership[]>(`/customers/${c.id}/memberships`, { params: { active: true } }),
    ]);
    const pets = petsRes.data ?? [];
    const memberships = memRes.data ?? [];
    if (pets.length <= 1) {
      setMember({ pet: pets[0] ?? null, customer: c, memberships });
      setPickerOpen(false);
      flash('ok', `Member: ${pets[0] ? pets[0].name + ' — ' : ''}${c.name}`);
      return;
    }
    // lebih dari 1 pet — biarkan kasir memilih
    setPickerCust(c);
    setPickerPets(pets);
    setPickerMemberships(memberships);
  }

  function choosePet(p: Pet | null) {
    if (!pickerCust) return;
    setMember({ pet: p, customer: pickerCust, memberships: pickerMemberships });
    setPickerOpen(false);
    flash('ok', `Member: ${p ? p.name + ' — ' : ''}${pickerCust.name}`);
  }

  // Benefit membership aktif (dari hasil scan)
  const memberBenefit = useMemo(() => {
    if (!member) return { discountPercent: 0, freePickup: false };
    let discountPercent = 0;
    let freePickup = false;
    for (const m of member.memberships ?? []) {
      if (m.discount_percent > discountPercent) discountPercent = m.discount_percent;
      if (m.free_pickup) freePickup = true;
    }
    return { discountPercent, freePickup };
  }, [member]);

  const subtotal = cart.reduce((a, it) => a + it.price * it.quantity, 0);
  const discountNum = Math.min(Math.max(parseInt(discount || '0', 10) || 0, 0), subtotal);
  // Sama dengan rumus backend: floor(subtotal × % / 100), dibatasi sisa setelah diskon manual
  const memberDiscount = Math.min(
    Math.floor((subtotal * memberBenefit.discountPercent) / 100),
    subtotal - discountNum
  );
  const total = subtotal - discountNum - memberDiscount;
  const paidNum = parseInt(paid || '0', 10) || 0;
  const change = paidNum - total;

  function resetAfterCheckout() {
    setCart([]);
    setMember(null);
    setDiscount('');
    setPaid('');
  }

  async function checkout() {
    if (cart.length === 0 || busy) return;
    setBusy(true);
    // client_ref = idempotency key: kalau request putus di tengah jalan lalu
    // di-retry dari antrian offline, server tidak akan mencatat dobel.
    const clientRef = newClientRef();
    const body = {
      customer_id: member?.customer.id ?? null,
      pet_id: member?.pet?.id ?? null,
      items: cart.map((it) => ({
        type: it.type,
        product_id: it.type === 'product' ? it.id : undefined,
        service_id: it.type === 'service' ? it.id : undefined,
        quantity: it.quantity,
      })),
      discount: discountNum,
      payment_method: payment,
      paid_amount: paidNum,
      notes: '',
      client_ref: clientRef,
    };

    // Simpan ke antrian offline; struk memakai perkiraan client-side
    // (invoice & diskon member final ditentukan server saat sinkron).
    const queueOffline = async () => {
      const pseudo: Sale = {
        id: clientRef,
        invoice_no: clientRef,
        customer_id: member?.customer.id ?? null,
        customer_name: member?.customer.name ?? '',
        pet_id: member?.pet?.id ?? null,
        pet_name: member?.pet?.name ?? '',
        subtotal,
        discount: discountNum,
        member_discount: memberDiscount,
        total,
        paid_amount: paidNum,
        change_amount: change,
        payment_method: payment,
        notes: '',
        cashier_name: (currentUser() as { name?: string } | null)?.name ?? '',
        created_at: new Date().toISOString(),
        items: cart.map((it, i) => ({
          id: `${clientRef}-${i}`,
          item_type: it.type,
          product_id: it.type === 'product' ? it.id : null,
          service_id: it.type === 'service' ? it.id : null,
          item_name: it.name,
          unit_price: it.price,
          quantity: it.quantity,
          subtotal: it.price * it.quantity,
        })),
      };
      await queueSale({
        client_ref: clientRef,
        body,
        display: pseudo,
        created_at: new Date().toISOString(),
        status: 'pending',
      });
      setReceipt(pseudo);
      setReceiptOffline(true);
      resetAfterCheckout();
      refreshPending();
    };

    try {
      if (!navigator.onLine) {
        await queueOffline();
        return;
      }
      try {
        const res = await api<Sale>('/sales', { method: 'POST', body });
        setReceipt(res.data);
        setReceiptOffline(false);
        resetAfterCheckout();
        load(); // refresh stok
      } catch (err) {
        if (err instanceof ApiError) {
          // Server terjangkau tapi menolak (stok habis dll) — bukan kasus offline
          flash('err', err.message);
        } else {
          // Gagal jaringan di tengah jalan → antre; client_ref menjamin tidak dobel
          await queueOffline();
        }
      }
    } finally {
      setBusy(false);
    }
  }

  function printReceipt(sale: Sale) {
    const win = window.open('', '_blank', 'width=420,height=600');
    if (!win) return;
    const rows = sale.items
      .map(
        (it) =>
          `<tr><td>${it.item_type === 'service' ? '✂️ ' : ''}${it.item_name}<br><small>${it.quantity} × ${formatRupiah(it.unit_price)}</small></td>
           <td class="r">${formatRupiah(it.subtotal)}</td></tr>`
      )
      .join('');
    win.document.write(`<!doctype html><html><head><title>${sale.invoice_no}</title><style>
      body { font-family: monospace; font-size: 12px; width: 280px; margin: 8px auto; }
      h3, .c { text-align: center; margin: 4px 0; }
      table { width: 100%; border-collapse: collapse; }
      td { padding: 2px 0; vertical-align: top; } .r { text-align: right; }
      .line { border-top: 1px dashed #000; margin: 6px 0; }
      .bc { text-align: center; margin-top: 8px; }
    </style></head><body>
      <h3>🐾 Petshop</h3>
      <div class="c">Soreang, Bandung</div>
      <div class="line"></div>
      <div>${sale.invoice_no}</div>
      <div>${formatDateTime(sale.created_at)} · Kasir: ${sale.cashier_name}</div>
      ${sale.customer_name ? `<div>Member: ${sale.pet_name ? sale.pet_name + ' — ' : ''}${sale.customer_name}</div>` : ''}
      <div class="line"></div>
      <table>${rows}</table>
      <div class="line"></div>
      <table>
        <tr><td>Subtotal</td><td class="r">${formatRupiah(sale.subtotal)}</td></tr>
        ${sale.discount > 0 ? `<tr><td>Diskon</td><td class="r">-${formatRupiah(sale.discount)}</td></tr>` : ''}
        ${sale.member_discount > 0 ? `<tr><td>Diskon member</td><td class="r">-${formatRupiah(sale.member_discount)}</td></tr>` : ''}
        <tr><td><strong>TOTAL</strong></td><td class="r"><strong>${formatRupiah(sale.total)}</strong></td></tr>
        <tr><td>${PAYMENT_LABEL[sale.payment_method] ?? sale.payment_method}</td><td class="r">${formatRupiah(sale.paid_amount)}</td></tr>
        <tr><td>Kembali</td><td class="r">${formatRupiah(sale.change_amount)}</td></tr>
      </table>
      <div class="bc">${barcodeSvg(sale.invoice_no, { height: 32, moduleWidth: 1, showText: false })}</div>
      <div class="c">Terima kasih! 🐈</div>
    </body></html>`);
    win.document.close();
    win.focus();
    win.print();
  }

  const q = search.toLowerCase();
  const filteredProducts = products.filter(
    (p) => !q || p.name.toLowerCase().includes(q) || p.sku.toLowerCase().includes(q)
  );
  const filteredServices = services.filter((s) => !q || s.name.toLowerCase().includes(q));

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-bold">🛒 Kasir</h1>
          {pendingList.length > 0 && (
            <button
              className={`badge ${pendingList.some((p) => p.status === 'failed') ? 'bg-red-100 text-red-700' : 'bg-amber-100 text-amber-800'}`}
              onClick={() => setPendingOpen(true)}
            >
              🕗 {pendingList.length} transaksi offline
            </button>
          )}
        </div>
        {message && (
          <span className={`badge ${message.type === 'ok' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-700'}`}>
            {message.text}
          </span>
        )}
      </div>

      {/* Scan bar — barcode reader fisik mengetik ke sini + Enter otomatis */}
      <form onSubmit={onScanSubmit} className="flex gap-2">
        <input
          ref={scanRef}
          className="input min-w-0 flex-1"
          placeholder="🔍 Scan kartu member / SKU produk…"
          value={scanValue}
          onChange={(e) => setScanValue(e.target.value)}
          autoFocus
        />
        <button type="button" className="btn-secondary shrink-0" onClick={() => setScannerOpen(true)}>
          📷 Kamera
        </button>
        <button type="button" className="btn-secondary shrink-0" onClick={openPicker}>
          👤 Member
        </button>
      </form>

      <div className="grid gap-4 lg:grid-cols-5">
        {/* Katalog: produk & layanan (menu terpisah) */}
        <section className="card lg:col-span-3">
          <div className="mb-3 flex flex-col gap-2 sm:flex-row">
            <div className="flex gap-1">
              <button className={tab === 'produk' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('produk')}>
                📦 Produk
              </button>
              <button className={tab === 'layanan' ? 'btn-primary' : 'btn-secondary'} onClick={() => setTab('layanan')}>
                ✂️ Layanan
              </button>
            </div>
            <input
              className="input min-w-0 flex-1"
              placeholder={tab === 'produk' ? 'Cari produk (nama / SKU)…' : 'Cari layanan…'}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          {tab === 'produk' ? (
            <div className="grid max-h-[55vh] grid-cols-2 gap-2 overflow-y-auto md:grid-cols-3">
              {filteredProducts.map((p) => (
                <button
                  key={p.id}
                  onClick={() => addToCart({ type: 'product', id: p.id, name: p.name, price: p.price, maxQty: p.stock })}
                  disabled={p.stock <= 0}
                  className="rounded-lg border border-gray-200 p-3 text-left text-sm hover:border-brand-600 hover:bg-brand-50 disabled:opacity-40"
                >
                  <div className="font-medium">{p.name}</div>
                  <div className="text-xs text-gray-500">{p.sku}</div>
                  <div className="mt-1 flex items-center justify-between">
                    <span className="font-semibold text-brand-700">{formatRupiah(p.price)}</span>
                    <span className={`text-xs ${p.low_stock ? 'text-red-600' : 'text-gray-400'}`}>stok {p.stock}</span>
                  </div>
                </button>
              ))}
              {filteredProducts.length === 0 && <p className="col-span-full text-sm text-gray-500">Tidak ada produk.</p>}
            </div>
          ) : (
            <div className="grid max-h-[55vh] grid-cols-1 gap-2 overflow-y-auto sm:grid-cols-2">
              {filteredServices.map((s) => (
                <button
                  key={s.id}
                  onClick={() => addToCart({ type: 'service', id: s.id, name: s.name, price: s.price, maxQty: null })}
                  className="rounded-lg border border-gray-200 p-3 text-left text-sm hover:border-brand-600 hover:bg-brand-50"
                >
                  <div className="font-medium">✂️ {s.name}</div>
                  {s.description && <div className="text-xs text-gray-500">{s.description}</div>}
                  <div className="mt-1 flex items-center justify-between">
                    <span className="font-semibold text-brand-700">{formatRupiah(s.price)}</span>
                    <span className="text-xs text-gray-400">{s.duration_minutes} menit</span>
                  </div>
                </button>
              ))}
              {filteredServices.length === 0 && <p className="col-span-full text-sm text-gray-500">Tidak ada layanan.</p>}
            </div>
          )}
        </section>

        {/* Keranjang & pembayaran */}
        <section className="card lg:col-span-2">
          {/* Member */}
          {member ? (
            <div className="mb-3 rounded-lg bg-brand-50 p-3 text-sm">
              <div className="flex items-center justify-between">
                <div className="font-semibold">
                  {member.pet ? (
                    <>
                      {speciesEmoji(member.pet.species)} {member.pet.name}
                      <span className="ml-2 font-mono text-xs text-gray-500">{member.pet.member_code}</span>
                    </>
                  ) : (
                    <>👤 {member.customer.name}</>
                  )}
                </div>
                <button className="text-gray-400 hover:text-red-600" onClick={() => setMember(null)} aria-label="Lepas member">✕</button>
              </div>
              <div className="text-gray-600">
                Pemilik: {member.customer.name} {member.customer.phone && `· ${member.customer.phone}`}
              </div>
              {/* Benefit membership aktif */}
              <div className="mt-2 flex flex-wrap gap-1.5">
                {memberBenefit.discountPercent > 0 && (
                  <span className="badge bg-green-100 text-green-800">💸 Diskon member {memberBenefit.discountPercent}%</span>
                )}
                {memberBenefit.freePickup && (
                  <span className="badge bg-blue-100 text-blue-800">🚚 Free antar jemput</span>
                )}
                {(member.memberships ?? [])
                  .filter((m) => m.service_id && m.total_sessions > 0)
                  .map((m) => (
                    <span key={m.id} className="badge bg-amber-100 text-amber-800">
                      ✂️ {m.service_name}: sisa {m.remaining_sessions} sesi
                    </span>
                  ))}
                {(member.memberships ?? []).length === 0 && (
                  <span className="badge bg-gray-100 text-gray-500">Tanpa membership aktif</span>
                )}
              </div>
            </div>
          ) : (
            <p className="mb-3 rounded-lg border border-dashed border-gray-300 p-3 text-center text-xs text-gray-400">
              Scan kartu member kucing untuk diskon & benefit 🐈
            </p>
          )}

          {/* Cart */}
          {cart.length === 0 ? (
            <p className="py-6 text-center text-sm text-gray-500">Keranjang kosong — pilih produk/layanan atau scan barcode.</p>
          ) : (
            <ul className="mb-3 max-h-64 space-y-2 overflow-y-auto">
              {cart.map((it) => (
                <li key={`${it.type}-${it.id}`} className="flex items-center justify-between gap-2 text-sm">
                  <div className="min-w-0 flex-1">
                    <div className="truncate font-medium">{it.type === 'service' && '✂️ '}{it.name}</div>
                    <div className="text-xs text-gray-500">{formatRupiah(it.price)}</div>
                  </div>
                  <div className="flex items-center gap-1">
                    <button className="h-6 w-6 rounded border text-xs" onClick={() => setQty(it, it.quantity - 1)}>−</button>
                    <span className="w-7 text-center">{it.quantity}</span>
                    <button
                      className="h-6 w-6 rounded border text-xs"
                      onClick={() => setQty(it, it.maxQty != null ? Math.min(it.quantity + 1, it.maxQty) : it.quantity + 1)}
                    >
                      +
                    </button>
                  </div>
                  <div className="w-20 text-right font-medium">{formatRupiah(it.price * it.quantity)}</div>
                </li>
              ))}
            </ul>
          )}

          {/* Totals */}
          <div className="space-y-2 border-t border-gray-200 pt-3 text-sm">
            <div className="flex justify-between"><span>Subtotal</span><span>{formatRupiah(subtotal)}</span></div>
            <div className="flex items-center justify-between gap-2">
              <span>Diskon (Rp)</span>
              <MoneyInput className="input w-32 text-right" value={discount} onChange={setDiscount} />
            </div>
            {memberDiscount > 0 && (
              <div className="flex justify-between text-green-700">
                <span>💸 Diskon member ({memberBenefit.discountPercent}%)</span>
                <span>-{formatRupiah(memberDiscount)}</span>
              </div>
            )}
            <div className="flex justify-between text-lg font-bold">
              <span>Total</span><span className="text-brand-700">{formatRupiah(total)}</span>
            </div>
            <div className="flex items-center justify-between gap-2">
              <span>Metode</span>
              <select className="input w-32" value={payment} onChange={(e) => setPayment(e.target.value as typeof payment)}>
                <option value="cash">Tunai</option>
                <option value="qris">QRIS</option>
                <option value="transfer">Transfer</option>
              </select>
            </div>
            <div className="flex items-center justify-between gap-2">
              <span>Bayar (Rp)</span>
              <MoneyInput className="input w-32 text-right" value={paid} onChange={setPaid} />
            </div>
            <div className="flex gap-1">
              {[total, 50000, 100000].map((v, i) => (
                <button key={i} className="btn-secondary flex-1 px-1 text-xs" onClick={() => setPaid(String(Math.max(v, total)))}>
                  {i === 0 ? 'Uang pas' : formatRupiah(v)}
                </button>
              ))}
            </div>
            {paidNum >= total && cart.length > 0 && (
              <div className="flex justify-between text-sm">
                <span>Kembalian</span><span className="font-semibold">{formatRupiah(change)}</span>
              </div>
            )}
            <button
              className="btn-primary w-full justify-center py-3 text-base"
              disabled={cart.length === 0 || paidNum < total || busy}
              onClick={checkout}
            >
              {busy ? 'Memproses…' : `💰 Bayar ${formatRupiah(total)}`}
            </button>
          </div>
        </section>
      </div>

      {/* Pilih member manual */}
      <Modal title="👤 Pilih Member" open={pickerOpen} onClose={() => setPickerOpen(false)}>
        {!pickerCust ? (
          <div className="space-y-3">
            <input
              className="input w-full"
              placeholder="Cari nama / telepon customer…"
              value={custSearch}
              onChange={(e) => setCustSearch(e.target.value)}
              autoFocus
            />
            <ul className="max-h-72 space-y-1 overflow-y-auto">
              {custResults.map((c) => (
                <li key={c.id}>
                  <button
                    className="w-full rounded-lg border border-gray-200 p-3 text-left text-sm hover:border-brand-600 hover:bg-brand-50"
                    onClick={() => chooseCustomer(c)}
                  >
                    <div className="font-medium">{c.name}</div>
                    <div className="text-xs text-gray-500">
                      {c.phone || 'tanpa telepon'} · {c.pet_count} pet
                    </div>
                  </button>
                </li>
              ))}
              {custResults.length === 0 && <li className="py-4 text-center text-sm text-gray-500">Tidak ada customer.</li>}
            </ul>
          </div>
        ) : (
          <div className="space-y-3">
            <p className="text-sm text-gray-600">
              <strong>{pickerCust.name}</strong> punya {pickerPets.length} pet — pilih yang mana:
            </p>
            <div className="grid grid-cols-2 gap-2">
              {pickerPets.map((p) => (
                <button
                  key={p.id}
                  className="rounded-lg border border-gray-200 p-3 text-left text-sm hover:border-brand-600 hover:bg-brand-50"
                  onClick={() => choosePet(p)}
                >
                  <div className="font-medium">{speciesEmoji(p.species)} {p.name}</div>
                  <div className="font-mono text-xs text-gray-500">{p.member_code}</div>
                </button>
              ))}
            </div>
            <button className="btn-secondary w-full justify-center" onClick={() => choosePet(null)}>
              Tanpa pet — hubungkan ke customer saja
            </button>
          </div>
        )}
      </Modal>

      {/* Kamera scanner */}
      {scannerOpen && (
        <CameraScanner
          onScan={(code) => {
            setScannerOpen(false);
            handleCode(code);
          }}
          onClose={() => setScannerOpen(false)}
        />
      )}

      {/* Antrian transaksi offline */}
      <Modal title="🕗 Transaksi Offline" open={pendingOpen} onClose={() => setPendingOpen(false)}>
        <div className="space-y-3 text-sm">
          {pendingList.length === 0 ? (
            <p className="py-4 text-center text-gray-500">Semua transaksi sudah tersinkron ✅</p>
          ) : (
            <ul className="max-h-72 space-y-2 overflow-y-auto">
              {pendingList.map((p) => (
                <li key={p.client_ref} className={`rounded-lg border p-3 ${p.status === 'failed' ? 'border-red-300 bg-red-50' : 'border-gray-200'}`}>
                  <div className="flex items-center justify-between">
                    <span className="font-mono text-xs">{p.client_ref}</span>
                    <span className={`badge ${p.status === 'failed' ? 'bg-red-100 text-red-700' : 'bg-amber-100 text-amber-800'}`}>
                      {p.status === 'failed' ? 'Ditolak' : 'Menunggu'}
                    </span>
                  </div>
                  <div className="mt-1 text-gray-600">
                    {formatDateTime(p.created_at)} · {p.display.items.length} item · <strong>{formatRupiah(p.display.total)}</strong>
                    {p.display.customer_name && <> · {p.display.customer_name}</>}
                  </div>
                  {p.error && <p className="mt-1 text-xs text-red-600">⚠️ {p.error}</p>}
                  {p.status === 'failed' && (
                    <div className="mt-2 flex gap-2">
                      <button
                        className="btn-secondary text-xs"
                        onClick={async () => {
                          // coba ulang: kembalikan ke pending lalu sync
                          await queueSale({ ...p, status: 'pending', error: undefined });
                          doSync();
                        }}
                      >
                        🔄 Coba lagi
                      </button>
                      <button
                        className="btn-secondary text-xs text-red-600"
                        onClick={async () => {
                          if (!confirm('Hapus transaksi ini dari antrian? Transaksi TIDAK akan tercatat.')) return;
                          await removePendingSale(p.client_ref);
                          refreshPending();
                        }}
                      >
                        🗑️ Hapus
                      </button>
                    </div>
                  )}
                </li>
              ))}
            </ul>
          )}
          <div className="flex justify-end gap-2">
            <button className="btn-secondary" onClick={() => setPendingOpen(false)}>Tutup</button>
            <button className="btn-primary" onClick={doSync} disabled={pendingList.length === 0}>
              🔄 Sinkronkan Sekarang
            </button>
          </div>
          <p className="text-xs text-gray-500">
            Transaksi offline dikirim otomatis saat koneksi kembali. Nomor invoice final & diskon member
            ditentukan server saat sinkron. "Ditolak" berarti server menolak (mis. stok sudah habis) —
            putuskan coba lagi atau hapus.
          </p>
        </div>
      </Modal>

      {/* Struk */}
      <Modal
        title={receiptOffline ? '🕗 Tersimpan Offline' : '✅ Transaksi Berhasil'}
        open={!!receipt}
        onClose={() => setReceipt(null)}
      >
        {receipt && (
          <div className="space-y-3 text-sm">
            {receiptOffline && (
              <p className="rounded-lg bg-amber-50 p-2 text-xs text-amber-800">
                📡 Tidak ada koneksi — transaksi masuk antrian dan akan dikirim otomatis saat online.
                Nomor di bawah adalah ref sementara; invoice final dibuat server saat sinkron.
              </p>
            )}
            <div className="rounded-lg bg-gray-50 p-3">
              <div className="font-mono font-semibold">{receipt.invoice_no}</div>
              <div className="text-gray-500">{formatDateTime(receipt.created_at)} · {receipt.cashier_name}</div>
              {receipt.customer_name && (
                <div className="text-gray-600">Member: {receipt.pet_name && `${receipt.pet_name} — `}{receipt.customer_name}</div>
              )}
            </div>
            <ul className="space-y-1">
              {receipt.items.map((it) => (
                <li key={it.id} className="flex justify-between">
                  <span>{it.item_type === 'service' && '✂️ '}{it.item_name} × {it.quantity}</span>
                  <span>{formatRupiah(it.subtotal)}</span>
                </li>
              ))}
            </ul>
            <div className="space-y-1 border-t pt-2">
              <div className="flex justify-between"><span>Subtotal</span><span>{formatRupiah(receipt.subtotal)}</span></div>
              {receipt.discount > 0 && (
                <div className="flex justify-between text-red-600"><span>Diskon</span><span>-{formatRupiah(receipt.discount)}</span></div>
              )}
              {receipt.member_discount > 0 && (
                <div className="flex justify-between text-green-700"><span>Diskon member</span><span>-{formatRupiah(receipt.member_discount)}</span></div>
              )}
              <div className="flex justify-between font-bold"><span>Total</span><span>{formatRupiah(receipt.total)}</span></div>
              <div className="flex justify-between"><span>{PAYMENT_LABEL[receipt.payment_method]}</span><span>{formatRupiah(receipt.paid_amount)}</span></div>
              <div className="flex justify-between"><span>Kembalian</span><span>{formatRupiah(receipt.change_amount)}</span></div>
            </div>
            <div className="flex justify-end gap-2">
              <button className="btn-secondary" onClick={() => setReceipt(null)}>Tutup</button>
              <button className="btn-primary" onClick={() => printReceipt(receipt)}>🖨️ Cetak Struk</button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
