# Module Specifications — Petshop POS

8 modul yang disepakati dalam SRS. Scope ini FINAL untuk pilot Petshop.
Jangan tambah fitur di luar yang tertulis di sini tanpa konfirmasi klien.

---

## M1 — Auth & Users

**Role:** `owner`, `cashier`, `groomer`

**Features:**
- Login with email + password → JWT (access 15m, refresh 7d)
- Refresh token via `/api/v1/auth/refresh`
- Logout (invalidate refresh token in DB)
- Owner can manage users (create, deactivate — no hard delete)
- Role-based route guard (Nuxt middleware + Gin middleware)

**Role permissions:**
| Action | owner | cashier | groomer |
|---|---|---|---|
| POS Kasir | ✅ | ✅ | ❌ |
| Inventory CRUD | ✅ | ❌ | ❌ |
| Appointments | ✅ | ✅ | ✅ (own only) |
| Reports | ✅ | ❌ | ❌ |
| User management | ✅ | ❌ | ❌ |

**Out of scope:**
- Social login
- 2FA / OTP
- Password reset via email (pilot: reset manual oleh owner)

---

## M2 — Sales / POS Transactions

**Features:**
- Kasir interface: search product, tambah ke cart, quantity, hapus item
- Walk-in customer (tanpa login customer) atau pilih existing customer
- Discount per item (nominal rupiah)
- Payment method: Cash, QRIS, Transfer, Kartu
- Cash: hitung kembalian otomatis
- Loyalty point: earn dan redeem di transaksi
- Receipt: tampilan di layar + print-ready (browser print dialog)
- Sale number auto-generate: `INV-YYYYMMDD-NNN`
- Void sale (owner only) dengan alasan void
- Sales history list + detail

**Cart behavior (frontend state — Pinia):**
- Cart state tidak persist ke DB sampai "Bayar" di-klik
- Optimistic stock check (warn jika stok < quantity di cart)

**Out of scope:**
- Offline mode / PWA
- Multi-payment dalam satu transaksi
- Retur/refund barang (v2)
- Thermal printer direct integration (pakai browser print)

---

## M3 — Inventory

**Features:**
- Product CRUD (name, SKU, category, price, cost price, stock, min_stock, unit)
- Soft delete (is_active = false / deleted_at)
- Stock movement log otomatis saat transaksi
- Manual stock adjustment (owner only) dengan catatan
- Low-stock alert: tampil di dashboard jika `stock <= min_stock`
- Product search + filter by category
- Category adalah plain string (tidak ada tabel category tersendiri)

**Out of scope:**
- Barcode scanner (pilot: input SKU manual atau search nama)
- Purchase order / supplier management
- Batch / expiry date tracking
- Multi-warehouse / multi-location

---

## M4 — Customer Profiles

**Features:**
- Customer CRUD (name, phone, email, address)
- WhatsApp consent flag (`notif_consent`) — wajib sebelum kirim notif (UU PDP)
- Loyalty point balance display
- Riwayat transaksi customer
- Riwayat appointment customer
- Search by name / phone

**Out of scope:**
- Customer login / self-service portal
- Customer photo / KTP upload
- Import bulk customer dari CSV (v2)

---

## M5 — Pet Profiles

**Features:**
- Pet CRUD (name, species, breed, birth_date, weight_kg, notes)
- Relasi: 1 customer bisa punya banyak pet
- List pet tampil di halaman detail customer
- Pet dipilih saat buat appointment

**Species yang didukung:** dog, cat, rabbit, bird, fish, hamster, reptile, other

**Out of scope:**
- Foto pet
- Riwayat medis / vaksin (v2)
- Multiple owner per pet

---

## M6 — Appointment / Grooming Scheduling

**Features:**
- Buat appointment: pilih customer → pilih pet → pilih service → pilih groomer → pilih tanggal+jam
- Service catalog CRUD (nama, harga, durasi)
- Status flow: `pending → confirmed → in_progress → done | cancelled`
- Calendar view: tampil appointment per hari/minggu
- Groomer hanya bisa lihat appointment miliknya
- Owner bisa lihat semua appointment
- Price snapshot saat booking (bukan live dari tabel services)
- Notifikasi WhatsApp: konfirmasi booking + reminder H-1 (jika consent = true)

**Out of scope:**
- Online booking oleh pelanggan sendiri
- Payment untuk appointment (dibayar terpisah lewat POS kasir)
- Recurring / subscription grooming
- Resource/room management

---

## M7 — Loyalty Points

**Features:**
- Earn: setiap transaksi kasir earn poin (1 poin per Rp 1.000 default, configurable oleh owner)
- Redeem: gunakan poin sebagai diskon (1 poin = Rp 1 default, configurable)
- Loyalty config disimpan di tabel `tenant_settings` (JSON atau key-value)
- Loyalty transaction log (earn/redeem/adjustment)
- Adjustment manual oleh owner (koreksi poin)
- Balance tampil di profil customer dan saat kasir pilih customer

**Out of scope:**
- Loyalty tier / level (gold, silver, platinum) — v2
- Poin expiry
- Transfer poin antar customer

---

## M8 — Analytics / Reporting

**Features:**
- Dashboard owner:
  - Pendapatan hari ini / minggu ini / bulan ini
  - Jumlah transaksi hari ini
  - Produk terlaris (top 5)
  - Appointment hari ini (list)
  - Low-stock alert (produk di bawah min_stock)
- Report penjualan: filter by tanggal range → tabel + total
- Export: print-ready (browser print) — bukan CSV/Excel di pilot
- Semua query difilter by `tenant_id` dan date range

**Out of scope:**
- Laporan laba-rugi / COGS analysis (v2)
- Export Excel / PDF file (v2)
- Prediktif / AI analytics
- Multi-branch comparison

---

## Global Out of Scope (Pilot)

Hal-hal berikut ini TIDAK akan dikerjakan untuk pilot Petshop:
- Offline mode / service worker / PWA
- Multi-cabang / multi-tenant UI (arsitektur siap, tapi UI single-tenant)
- Integrasi akuntansi (jurnal, neraca)
- Mobile native app (iOS/Android)
- Marketplace / e-commerce integration
- Supplier / purchase order management
- Employee payroll / attendance
- Multi-currency
