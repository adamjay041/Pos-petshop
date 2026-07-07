# Phase 1 — Detailed Feature Flows

Dokumen ini berisi flow detail setiap fitur Phase 1.
Digunakan sebagai referensi saat development dan debugging.

---

## F1 — Auth & Users (M1)

### Flow: Login

```
User buka /login
  → Input email + password
  → POST /api/v1/auth/login
  → Backend: validate credentials → generate JWT (access 15m + refresh 7d)
  → Response: { access_token, refresh_token, user: { id, name, email, role } }
  → Frontend: simpan access_token di cookie (httpOnly), refresh_token di cookie
  → Redirect ke /dashboard (owner) atau /kasir (cashier)
```

### Flow: Token Refresh

```
Frontend detect 401 response
  → Interceptor: POST /api/v1/auth/refresh { refresh_token }
  → Backend: validate refresh token di DB → generate new access_token
  → Retry original request dengan token baru
  → Jika refresh token juga expired/invalid → redirect ke /login
```

### Flow: User Management (Owner Only)

```
Owner buka /settings/users
  → GET /api/v1/users → list users
  → Klik "Tambah User"
  → Form: name, email, password, role (dropdown: cashier/groomer)
  → POST /api/v1/users → create user
  → Owner bisa deactivate user (PATCH /api/v1/users/:id/status { is_active: false })
  → Deactivated user tidak bisa login
  → TIDAK ada hard delete user
```

### Role Permissions

| Action | owner | cashier | groomer |
|---|---|---|---|
| POS Kasir | ✅ | ✅ | ❌ |
| Inventory CRUD | ✅ | ❌ | ❌ |
| Appointments (all) | ✅ | ✅ | ❌ |
| Appointments (own) | ✅ | ✅ | ✅ |
| Reports / Analytics | ✅ | ❌ | ❌ |
| User management | ✅ | ❌ | ❌ |
| Promo management | ✅ | ❌ | ❌ |
| Retur approval | ✅ | ❌ | ❌ |
| Membership management | ✅ | ❌ | ❌ |

---

## F2 — Sales / POS Transactions (M2)

### Flow: Normal Sale (Kasir)

```
Kasir buka /kasir
  → Search produk (by name / SKU)
  → Klik produk → masuk ke cart (quantity default 1)
  → Bisa: ubah quantity, tambah diskon per item, hapus item
  → (Optional) Pilih customer dari database → tampil loyalty points
  → (Optional) Customer redeem loyalty points → jadi diskon
  → Pilih payment method: Cash / QRIS / Transfer / Card
  → Jika Cash: input nominal bayar → hitung kembalian otomatis
  → Klik "Bayar"
  → POST /api/v1/sales
  → Backend (dalam 1 DB transaction):
      1. Generate sale_number: INV-YYYYMMDD-NNN
      2. Insert sales record
      3. Insert sale_items (snapshot unit_price + name_snapshot)
      4. Decrement product stock
      5. Insert stock_movements (type: 'sale')
      6. Jika ada customer: earn loyalty points
      7. Jika ada redeem: deduct loyalty points
      8. Insert loyalty_transactions
  → Response: sale data + receipt info
  → Frontend: tampilkan receipt → tombol Print (browser print dialog)
  → Cart di-clear
```

### Flow: Void Sale (Owner Only)

```
Owner buka /sales → list transaksi
  → Klik transaksi → detail
  → Klik "Void" → modal: input alasan void
  → POST /api/v1/sales/:id/void { reason }
  → Backend (dalam 1 DB transaction):
      1. Update sale status → 'voided', voided_at, voided_by, void_reason
      2. Revert stock (increment back)
      3. Insert stock_movements (type: 'return')
      4. Jika ada loyalty earned → deduct points
      5. Jika ada loyalty redeemed → refund points back
      6. Insert loyalty_transactions (type: 'adjustment')
  → Sale tidak di-delete, hanya marked voided
```

### Cart Behavior (Frontend — Pinia)

```
- Cart state 100% di frontend (Pinia store), TIDAK persist ke DB
- Optimistic stock check: warn jika stok < quantity di cart (tapi tidak block)
- Cart survives page navigation (Pinia state), clear setelah checkout atau manual clear
- Diskon per item: nominal rupiah (bukan %)
  → Promo module menambah diskon otomatis (lihat F10)
```

---

## F3 — Inventory / Products (M3)

### Flow: Product CRUD (Owner)

```
Owner buka /inventory
  → GET /api/v1/products?search=&category=&low_stock=
  → List produk dengan stok, harga, kategori
  → Filter by: kategori (dropdown hierarchical), low stock alert
  → Klik "Tambah Produk"
  → Form: name, SKU (optional), category (hierarchical picker), price, cost_price,
          stock, min_stock, unit (pcs/kg/liter/pack/box)
  → POST /api/v1/products
  → Edit: PUT /api/v1/products/:id
  → Delete: soft delete (DELETE → set deleted_at)
```

### Flow: Manual Stock Adjustment (Owner)

```
Owner klik produk → detail → tab "Stok"
  → Lihat: stock movements history
  → Klik "Adjustment"
  → Form: quantity (+/-), notes (alasan)
  → PATCH /api/v1/products/:id/stock { quantity: 10, type: 'adjustment', notes: '...' }
  → Backend:
      1. Update products.stock += quantity
      2. Insert stock_movements (type: 'adjustment', created_by: owner)
```

### Low-Stock Alert

```
Dashboard (/dashboard):
  → Query: SELECT * FROM products WHERE stock <= min_stock AND deleted_at IS NULL
  → Tampilkan sebagai card alert berwarna merah/orange
  → Klik → navigate ke produk detail
```

---

## F4 — Customer Profiles (M4)

### Flow: Customer CRUD

```
User buka /customers
  → GET /api/v1/customers?search= (search by name/phone)
  → List: name, phone, loyalty points
  → Klik "Tambah Customer"
  → Form: name, phone, email (optional), address (optional)
  → POST /api/v1/customers
  → Detail page (/customers/:id):
      - Info customer
      - Loyalty balance + transaction history
      - Riwayat transaksi (GET /api/v1/customers/:id/sales)
      - Riwayat appointment (GET /api/v1/customers/:id/appointments)
      - List pets (GET /api/v1/customers/:customer_id/pets)
      - WhatsApp consent toggle
```

### WhatsApp Consent (UU PDP)

```
- Default: notif_consent = false
- Owner/cashier bisa toggle ON (setelah customer setuju verbal/tertulis)
- PATCH /api/v1/customers/:id/consent { notif_consent: true }
- Jika consent = false: TIDAK boleh kirim WA apapun ke customer ini
- Cek consent di NotificationSender sebelum kirim
```

---

## F5 — Pet Profiles (M5)

### Flow: Pet CRUD

```
Di halaman customer detail (/customers/:id)
  → Section "Hewan Peliharaan"
  → GET /api/v1/customers/:customer_id/pets
  → Klik "Tambah Pet"
  → Form: name, species (dropdown: dog/cat/rabbit/bird/fish/hamster/reptile/other),
          breed, birth_date, weight_kg, notes
  → POST /api/v1/customers/:customer_id/pets
  → Edit: PUT /api/v1/pets/:id
  → Delete: soft delete
```

### Pet Grooming Notes (NEW — Phase 1)

```
Setelah grooming selesai (appointment status → done):
  → Groomer bisa tambah grooming note
  → POST /api/v1/pets/:id/grooming-notes
  → Form: { appointment_id, condition (skin/coat/ears/nails/teeth/overall),
            severity (normal/perlu_perhatian/masalah), notes, recommendations }
  → Contoh: "Kulit kering di area punggung, recommend shampoo medicated"
  → Grooming notes history tampil di:
      - Pet detail page (tab "Riwayat Grooming")
      - Appointment detail (section "Catatan Groomer")
  → Benefit: groomer selanjutnya bisa lihat history kondisi pet

DB Table: pet_grooming_notes
  - id, tenant_id, pet_id, appointment_id, 
  - condition (enum), severity (enum), notes (text), recommendations (text)
  - created_by (groomer user_id), created_at
```

---

## F6 — Appointment / Grooming Scheduling (M6)

### Flow: Create Appointment

```
User buka /appointments → calendar view (hari/minggu)
  → Klik "Buat Appointment" atau klik slot waktu di calendar
  → Step 1: Pilih customer (search) → auto-load list pets
  → Step 2: Pilih pet
  → Step 3: Pilih service ATAU grooming package (lihat F11)
  → Step 4: Pilih groomer (optional, bisa "Siapa saja")
  → Step 5: Pilih tanggal + jam
  → POST /api/v1/appointments
  → Backend:
      1. Insert appointment (price_snapshot dari service/package saat ini)
      2. Jika customer.notif_consent = true:
         Insert notification_outbox (template: 'appointment_confirmation')
  → Status: pending
```

### Flow: Status Transitions

```
pending → confirmed    (owner/cashier konfirmasi)
confirmed → in_progress (groomer mulai kerjakan)
in_progress → done     (groomer selesai → prompt isi grooming notes)
ANY → cancelled        (cancel dengan alasan)

PATCH /api/v1/appointments/:id/status { status, cancel_reason? }
```

### Flow: WhatsApp Reminders

```
Background worker (setiap 30 menit):
  → Query: appointments WHERE scheduled_at BETWEEN NOW() + 23h AND NOW() + 25h
           AND status IN ('pending', 'confirmed')
           AND customer.notif_consent = true
           AND belum ada reminder di outbox untuk appointment ini
  → Insert notification_outbox (template: 'appointment_reminder')
  → Worker outbox kirim WA
```

### Groomer View

```
Groomer login → /appointments (filtered by groomer_id = self)
  → Hanya lihat appointment miliknya
  → Bisa update status: in_progress → done
  → Bisa isi grooming notes setelah done
```

---

## F7 — Loyalty Points (M7)

### Flow: Earn Points

```
Saat sale di-create (automatic):
  → Jika sale ada customer_id:
      earn_points = floor(sale.total / earn_rate)
      Default earn_rate: 1000 (1 poin per Rp 1.000)
  → Insert loyalty_transaction (type: 'earn')
  → Update customer.loyalty_points += earn_points
  → Tampil di receipt: "Poin earned: +12"
```

### Flow: Redeem Points

```
Di POS saat checkout:
  → Kasir pilih customer → tampil loyalty balance
  → Input jumlah poin yang mau di-redeem
  → Validasi: poin <= customer.loyalty_points
  → redeem_value = points * redeem_rate (default: 1, artinya 1 poin = Rp 1)
  → Diskon dari loyalty ditambahkan ke sale.discount
  → Saat sale di-create:
      - Insert loyalty_transaction (type: 'redeem', points: -N)
      - Update customer.loyalty_points -= N
```

### Flow: Config (Owner)

```
Owner buka /settings/loyalty
  → GET /api/v1/loyalty/config
  → Form: earn_rate (Rp per poin), redeem_rate (Rp per poin)
  → PUT /api/v1/loyalty/config
  → Disimpan di tenant_settings table (key-value per tenant)

DB Table: tenant_settings
  - id, tenant_id, key (varchar), value (jsonb), updated_at
  - Keys: 'loyalty_earn_rate', 'loyalty_redeem_rate'
```

### Flow: Manual Adjustment (Owner)

```
Owner buka customer detail → loyalty section
  → Klik "Adjustment"
  → Form: points (+/-), notes
  → POST /api/v1/customers/:id/loyalty/adjust
  → Insert loyalty_transaction (type: 'adjustment')
  → Update customer.loyalty_points
```

---

## F8 — Analytics / Reporting (M8)

### Dashboard (/dashboard — Owner Only)

```
GET /api/v1/analytics/dashboard
Response:
{
  revenue_today: int64,
  revenue_this_week: int64,
  revenue_this_month: int64,
  transactions_today: int,
  top_products: [{ product_id, name, qty_sold, revenue }],  // top 5
  appointments_today: [{ id, customer_name, pet_name, service, time, status }],
  low_stock_alerts: [{ product_id, name, stock, min_stock }],
  membership_expiring_soon: [{ customer_name, membership_name, expires_at }]  // NEW
}
```

### Sales Report

```
Owner buka /reports/sales
  → Filter: date range (from, to)
  → GET /api/v1/analytics/sales-report?from=&to=
  → Tabel: tanggal | jumlah transaksi | total revenue | payment method breakdown
  → Summary row: grand total
  → Print button (browser print dialog, styled print CSS)
```

---

## F9 — Retur / Refund (NEW)

### Flow: Create Return

```
Kasir/Owner buka /sales/:id (detail transaksi)
  → Klik "Retur"
  → Pilih item mana yang diretur (checklist dari sale_items)
  → Per item: quantity retur (max = quantity beli), reason
  → Refund method: Cash / Transfer / Store Credit (jadi loyalty points)
  → POST /api/v1/sales/:id/returns
  → Backend (1 DB transaction):
      1. Insert returns record (sale_id, refund_method, total_refund, processed_by)
      2. Insert return_items (sale_item_id, quantity, reason, refund_amount)
      3. Restock: update products.stock += retur quantity
      4. Insert stock_movements (type: 'return')
      5. Jika refund via store credit:
         - Insert loyalty_transaction (type: 'earn', notes: 'refund store credit')
         - Update customer.loyalty_points
  → Status sale TIDAK berubah (tetap 'completed')
  → Return punya status sendiri: 'completed'
```

### Business Rules

```
- Retur hanya bisa dilakukan oleh Owner (approval) atau Cashier (create, owner approve)
- Batas waktu retur: configurable (default 7 hari dari tanggal beli)
- Quantity retur tidak boleh > quantity beli minus sudah diretur sebelumnya
- Partial return diperbolehkan (retur 1 dari 3 item)
- Refund amount = unit_price_snapshot * quantity (pakai harga saat beli, bukan harga sekarang)
```

### DB Tables

```sql
CREATE TABLE returns (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  sale_id         UUID NOT NULL REFERENCES sales(id),
  return_number   VARCHAR(50) NOT NULL,  -- RTN-YYYYMMDD-NNN
  refund_method   VARCHAR(50) NOT NULL,  -- 'cash' | 'transfer' | 'store_credit'
  total_refund    BIGINT NOT NULL,
  notes           TEXT,
  status          VARCHAR(50) NOT NULL DEFAULT 'completed',
  processed_by    UUID NOT NULL REFERENCES users(id),
  approved_by     UUID REFERENCES users(id),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, return_number)
);

CREATE TABLE return_items (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  return_id       UUID NOT NULL REFERENCES returns(id) ON DELETE CASCADE,
  sale_item_id    UUID NOT NULL REFERENCES sale_items(id),
  quantity        INTEGER NOT NULL,
  reason          TEXT NOT NULL,
  refund_amount   BIGINT NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## F10 — Promo & Diskon (NEW)

### Tipe Promo

| Tipe | Contoh | Logic |
|------|--------|-------|
| **Diskon %** | "Diskon 20% semua shampoo" | item.price * (discount_pct / 100) |
| **Diskon nominal** | "Potongan Rp 5.000 per item" | fixed amount per item |
| **Buy X Get Y** | "Beli 2 gratis 1 (produk sama)" | item ke-3 gratis |
| **Bundle** | "Makanan + Snack = Rp 50.000" | harga spesial untuk set produk tertentu |
| **Min purchase** | "Belanja min Rp 100K, diskon 10%" | applied ke subtotal |

### Flow: Create Promo (Owner)

```
Owner buka /promo
  → GET /api/v1/promos → list active/scheduled promos
  → Klik "Buat Promo"
  → Form:
      - name: "Promo Weekend Shampoo"
      - type: (dropdown) percentage / nominal / buy_x_get_y / bundle / min_purchase
      - value: (tergantung type) 20 (%) / 5000 (Rp) / etc
      - applies_to: all_products / specific_category / specific_products
      - product_ids / category (jika specific)
      - min_quantity (untuk buy X get Y)
      - min_purchase_amount (untuk min purchase)
      - start_date, end_date
      - is_active: true
  → POST /api/v1/promos
```

### Flow: Auto-Apply di POS

```
Saat kasir tambah item ke cart:
  → Frontend check active promos:
      GET /api/v1/promos/applicable?product_ids=[...]&subtotal=N
  → Backend return matching promos
  → Frontend auto-calculate diskon per item
  → Tampil di cart: "Promo: Diskon 20% Shampoo (-Rp 3.000)"
  → Kasir bisa manually remove promo dari item jika perlu
  → Saat checkout: promo_id disertakan di sale data untuk audit trail
```

### DB Tables

```sql
CREATE TABLE promos (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id           UUID NOT NULL REFERENCES tenants(id),
  name                VARCHAR(255) NOT NULL,
  type                VARCHAR(50) NOT NULL,
                      -- 'percentage' | 'nominal' | 'buy_x_get_y' | 'bundle' | 'min_purchase'
  value               BIGINT NOT NULL,       -- 20 (utk %), 5000 (utk nominal), dsb
  applies_to          VARCHAR(50) NOT NULL DEFAULT 'all',
                      -- 'all' | 'category' | 'products'
  category_filter     VARCHAR(100),           -- jika applies_to = 'category'
  min_quantity        INTEGER DEFAULT 1,      -- untuk buy X get Y: X
  free_quantity       INTEGER DEFAULT 0,      -- untuk buy X get Y: Y (gratis)
  min_purchase_amount BIGINT DEFAULT 0,       -- untuk min_purchase
  start_date          TIMESTAMPTZ NOT NULL,
  end_date            TIMESTAMPTZ NOT NULL,
  is_active           BOOLEAN NOT NULL DEFAULT true,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE promo_products (
  promo_id    UUID NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  product_id  UUID NOT NULL REFERENCES products(id),
  PRIMARY KEY (promo_id, product_id)
);

-- Audit trail: promo mana yang dipakai di sale
CREATE TABLE sale_promos (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  sale_id     UUID NOT NULL REFERENCES sales(id),
  promo_id    UUID NOT NULL REFERENCES promos(id),
  discount_amount BIGINT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## F11 — Grooming Packages (NEW)

### Konsep

```
Service individual: Mandi Basic (Rp 50.000), Potong Kuku (Rp 15.000), Ear Cleaning (Rp 20.000)
Package: "Grooming Lengkap" = Mandi + Potong Kuku + Ear Cleaning = Rp 70.000 (hemat Rp 15.000)

Package = kumpulan services dengan harga spesial.
```

### Flow: Package CRUD (Owner)

```
Owner buka /services → tab "Packages"
  → Klik "Buat Package"
  → Form:
      - name: "Grooming Lengkap"
      - description
      - services: (multi-select) pilih services yang termasuk
      - price: Rp 70.000 (harga package, bukan sum individual)
      - duration_minutes: (auto-calculate dari sum services, bisa di-override)
      - is_active
  → POST /api/v1/service-packages
```

### Flow: Book Package di Appointment

```
Saat buat appointment (step 3):
  → Toggle: "Service" atau "Package"
  → Jika Package: pilih package → auto-fill services, price_snapshot = package price
  → Appointment menyimpan: package_id (nullable) + service_ids
```

### DB Tables

```sql
CREATE TABLE service_packages (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  name              VARCHAR(255) NOT NULL,
  description       TEXT,
  price             BIGINT NOT NULL,
  duration_minutes  INTEGER NOT NULL,
  is_active         BOOLEAN NOT NULL DEFAULT true,
  deleted_at        TIMESTAMPTZ NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE service_package_items (
  package_id  UUID NOT NULL REFERENCES service_packages(id) ON DELETE CASCADE,
  service_id  UUID NOT NULL REFERENCES services(id),
  PRIMARY KEY (package_id, service_id)
);

-- Update appointments table: add package_id column
ALTER TABLE appointments ADD COLUMN package_id UUID REFERENCES service_packages(id);
-- appointment bisa punya service_id (individual) ATAU package_id (package), salah satu
```

---

## F12 — Membership / Paket Langganan Grooming (NEW)

### Konsep

```
Customer beli membership: "Paket 10x Grooming Basic" = bayar Rp 400.000 (normal Rp 500.000)
Setiap datang grooming, sisa kuota berkurang 1.
Expired setelah X bulan.
```

### Flow: Membership Type CRUD (Owner)

```
Owner buka /membership
  → List membership types
  → Klik "Buat Membership"
  → Form:
      - name: "Paket 10x Grooming Basic"
      - service_id atau package_id: (apa yang termasuk)
      - total_sessions: 10
      - price: Rp 400.000
      - validity_days: 180 (6 bulan)
      - is_active
  → POST /api/v1/membership-types
```

### Flow: Beli Membership (di POS)

```
Di kasir, selain produk fisik, bisa juga "jual" membership:
  → Kasir search "membership" atau tab "Membership"
  → Pilih membership type → add to cart
  → Pilih customer (WAJIB untuk membership)
  → Checkout seperti biasa
  → Backend saat sale:
      1. Insert sale + sale_items (membership sebagai item)
      2. Insert customer_memberships record
         { customer_id, membership_type_id, total_sessions, remaining_sessions,
           purchased_at, expires_at, sale_id }
```

### Flow: Pakai Membership di Appointment

```
Saat buat appointment:
  → Pilih customer → check aktif memberships
  → Jika ada membership yang match service/package:
      Tampil: "Pakai membership? Sisa: 7/10 sessions"
  → Jika pakai membership:
      - appointment.membership_id = customer_membership.id
      - price_snapshot = 0 (sudah dibayar via membership)
      - Saat appointment status → done:
        customer_memberships.remaining_sessions -= 1
  → Jika remaining_sessions = 0: membership completed
  → Jika expires_at < now(): membership expired (tidak bisa pakai)
```

### DB Tables

```sql
CREATE TABLE membership_types (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  name              VARCHAR(255) NOT NULL,
  description       TEXT,
  service_id        UUID REFERENCES services(id),
  package_id        UUID REFERENCES service_packages(id),
  total_sessions    INTEGER NOT NULL,
  price             BIGINT NOT NULL,
  validity_days     INTEGER NOT NULL DEFAULT 180,
  is_active         BOOLEAN NOT NULL DEFAULT true,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE customer_memberships (
  id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id             UUID NOT NULL REFERENCES tenants(id),
  customer_id           UUID NOT NULL REFERENCES customers(id),
  membership_type_id    UUID NOT NULL REFERENCES membership_types(id),
  sale_id               UUID REFERENCES sales(id),
  total_sessions        INTEGER NOT NULL,
  remaining_sessions    INTEGER NOT NULL,
  purchased_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at            TIMESTAMPTZ NOT NULL,
  status                VARCHAR(50) NOT NULL DEFAULT 'active',
                        -- 'active' | 'completed' | 'expired' | 'cancelled'
  created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Update appointments table
ALTER TABLE appointments ADD COLUMN membership_id UUID REFERENCES customer_memberships(id);
```

---

## F13 — Kategori Produk Bertingkat (NEW)

### Konsep

```
Flat string → hierarchical categories
Level 1: Makanan, Aksesoris, Obat & Vitamin, Perawatan
Level 2: Makanan > Anjing, Makanan > Kucing, Aksesoris > Kalung
Level 3 (optional): Makanan > Anjing > Dry Food, Makanan > Anjing > Wet Food
```

### Flow

```
Owner buka /settings/categories (atau embedded di Inventory page sebagai sidebar)
  → Tree view: expandable categories
  → CRUD: tambah/edit/delete category
  → Saat tambah produk: category picker (dropdown hierarchical)
  → Saat filter di inventory/POS: bisa filter by parent (tampil semua child)
```

### Implementation Approach: Materialized Path

```sql
CREATE TABLE categories (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  parent_id   UUID REFERENCES categories(id),
  path        VARCHAR(500) NOT NULL,  -- materialized path: '/makanan/anjing/dry-food'
  level       INTEGER NOT NULL DEFAULT 0,
  sort_order  INTEGER NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, path)
);

-- Query all children of "Makanan":
-- WHERE path LIKE '/makanan/%' AND tenant_id = $1

-- Update products table: category VARCHAR → category_id UUID
ALTER TABLE products ADD COLUMN category_id UUID REFERENCES categories(id);
-- Keep category VARCHAR for migration period, eventually drop
```

---

## F14 — Consignment / Produk Titipan (NEW)

### Konsep

```
Supplier titip barang di toko. Toko tidak bayar dulu.
Setelah barang terjual, toko bayar ke supplier (biasanya bulanan).
Perlu tracking: barang siapa, berapa terjual, berapa yang harus dibayar.
```

### Flow: Register Consignment

```
Owner buka /inventory → tab "Consignment"
  → Klik "Terima Barang Titipan"
  → Form:
      - supplier_name, supplier_phone
      - products: list { product_id (atau buat baru), quantity, cost_price_consign }
      - received_date
      - settlement_period: bulanan / per 2 minggu
  → POST /api/v1/consignments
  → Backend:
      1. Insert consignment record
      2. Insert consignment_items
      3. Update product stock += quantity
      4. Insert stock_movements (type: 'consignment_in')
      5. Mark product: is_consignment = true, consignment_id = X
```

### Flow: Settlement (Bayar ke Supplier)

```
Owner buka /inventory/consignment → list consignments
  → Klik consignment → detail: berapa sold, berapa unsold, amount due
  → Sold items: sum dari sale_items WHERE product.consignment_id = X
  → Amount due: sold_quantity * cost_price_consign
  → Klik "Settlement" → mark as settled
  → Unsold items: bisa return ke supplier (stock decrement)
```

### DB Tables

```sql
CREATE TABLE consignments (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  supplier_name     VARCHAR(255) NOT NULL,
  supplier_phone    VARCHAR(50),
  received_date     DATE NOT NULL,
  settlement_date   DATE,
  status            VARCHAR(50) NOT NULL DEFAULT 'active',
                    -- 'active' | 'settled' | 'returned'
  notes             TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE consignment_items (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  consignment_id    UUID NOT NULL REFERENCES consignments(id),
  product_id        UUID NOT NULL REFERENCES products(id),
  quantity          INTEGER NOT NULL,
  sold_quantity     INTEGER NOT NULL DEFAULT 0,
  cost_price        BIGINT NOT NULL,  -- harga beli per unit (bayar ke supplier per sold item)
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add to products table
ALTER TABLE products ADD COLUMN is_consignment BOOLEAN NOT NULL DEFAULT false;
```

---

## F15 — Supplier & Purchase (NEW — Simple)

### Konsep

```
Versi simple: catat barang masuk dari supplier + harga beli.
TIDAK ada PO flow (create PO → approve → receive → pay).
Cukup: "Hari ini terima barang X dari supplier Y, harga beli Z, qty N"
```

### Flow: Catat Pembelian Barang (Owner)

```
Owner buka /inventory → tab "Pembelian" (atau /purchases)
  → Klik "Catat Pembelian"
  → Form:
      - supplier: (pilih dari list / buat baru inline)
      - tanggal: (default hari ini)
      - items:
          - product_id (pilih dari existing products)
          - quantity
          - cost_price (harga beli per unit — bisa beda dari cost_price default produk)
      - total: auto-calculate
      - notes: (optional)
      - payment_status: 'paid' | 'unpaid' (utang ke supplier)
  → POST /api/v1/purchases
  → Backend (1 DB transaction):
      1. Insert purchase record
      2. Insert purchase_items
      3. Update products.stock += quantity per item
      4. Update products.cost_price = latest cost_price (optional, configurable)
      5. Insert stock_movements (type: 'purchase', reference_id: purchase.id)
```

### Flow: List Pembelian

```
Owner buka /purchases
  → Filter: date range, supplier, payment status
  → List: tanggal | supplier | total | status (paid/unpaid)
  → Klik detail → lihat items
  → Bisa mark as paid: PATCH /api/v1/purchases/:id/payment { status: 'paid' }
```

### Flow: Supplier CRUD

```
Owner buka /suppliers (atau embedded di purchase form)
  → CRUD: name, phone, address, notes
  → List supplier + total pembelian
  → Simple — tidak ada rating, terms, atau contract
```

### DB Tables

```sql
CREATE TABLE suppliers (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  phone       VARCHAR(50),
  address     TEXT,
  notes       TEXT,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE purchases (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  purchase_number VARCHAR(50) NOT NULL,  -- PUR-YYYYMMDD-NNN
  supplier_id     UUID NOT NULL REFERENCES suppliers(id),
  total           BIGINT NOT NULL,
  payment_status  VARCHAR(50) NOT NULL DEFAULT 'paid',
                  -- 'paid' | 'unpaid'
  paid_at         TIMESTAMPTZ,
  notes           TEXT,
  created_by      UUID NOT NULL REFERENCES users(id),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, purchase_number)
);

CREATE TABLE purchase_items (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  purchase_id     UUID NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
  product_id      UUID NOT NULL REFERENCES products(id),
  quantity        INTEGER NOT NULL,
  cost_price      BIGINT NOT NULL,  -- harga beli per unit saat ini
  subtotal        BIGINT NOT NULL,  -- cost_price * quantity
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Benefit

- Owner tahu total pengeluaran beli stok (untuk hitung profit kasar)
- Track utang ke supplier (unpaid purchases)
- History harga beli per produk (dari purchase_items)
- Stock auto-update saat catat pembelian

---

## Dependencies / Build Order (Recommended)

```
Phase 1A — Foundation (harus pertama)
  1. Auth (M1) — semua modul butuh ini
  2. Kategori Produk (F13) — sebelum inventory
  3. Inventory (M3) — sebelum POS
  4. Customer (M4) — sebelum POS, Pet, Appointment

Phase 1B — Core Transaction
  5. Loyalty (M7) — sebelum POS (earn/redeem logic)
  6. Promo & Diskon (F10) — sebelum POS (auto-apply)
  7. Sales / POS (M2) — main feature, depends on inventory + customer + loyalty + promo

Phase 1C — Services & Scheduling
  8. Pet (M5) + Grooming Notes — sebelum appointment
  9. Services + Grooming Packages (F11) — sebelum appointment
  10. Membership (F12) — sebelum appointment (pakai di booking)
  11. Appointment (M6) — depends on pet, service, membership

Phase 1D — Post-Transaction & Supply
  12. Retur / Refund (F9) — setelah POS selesai
  13. Supplier & Purchase (F15) — setelah inventory selesai
  14. Consignment (F14) — setelah supplier selesai (reuse suppliers table)
  15. Analytics (M8) — terakhir, query dari semua data
```
