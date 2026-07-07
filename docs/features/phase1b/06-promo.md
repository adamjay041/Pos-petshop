# Module: Promo & Diskon (F10)

> **Phase:** 1B — Core Transaction  
> **Priority:** #6 (sebelum POS, karena promo auto-apply di kasir)  
> **Go Package:** `internal/promo`  
> **Nuxt Pages:** `/promo`, embedded di POS  
> **Terhubung dengan:** Sales (M2), Inventory (M3), Categories (F13)

---

## Tujuan / Kegunaan

Sistem promo fleksibel untuk petshop:
1. Diskon persentase (diskon 20% produk shampoo)
2. Diskon nominal (potongan Rp 5.000)
3. Buy X Get Y (beli 2 gratis 1)
4. Bundle deal (set produk dengan harga spesial)
5. Minimum purchase (belanja min Rp 100K diskon 10%)
6. Auto-apply di kasir berdasarkan isi cart

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Sales/POS (M2) | Promo auto-apply di cart, audit trail di sale_promos |
| Inventory (M3) | Promo target produk tertentu (promo_products) |
| Categories (F13) | Promo bisa target kategori (semua produk dalam kategori) |
| Analytics (M8) | Efektivitas promo (berapa kali dipakai, total diskon) |

---

## Tipe Promo

| Tipe | Key | Contoh | Cara Hitung |
|------|-----|--------|-------------|
| Diskon % | `percentage` | "20% off shampoo" | item.price * (value / 100) |
| Diskon Nominal | `nominal` | "Potongan Rp 5.000" | fixed per qualifying item |
| Buy X Get Y | `buy_x_get_y` | "Beli 2 gratis 1" | item termurah dari X+Y items gratis |
| Bundle | `bundle` | "Shampoo + Parfum = Rp 50K" | set harga spesial untuk combo produk |
| Min Purchase | `min_purchase` | "Belanja ≥ 100K, diskon 10%" | applied ke subtotal |

---

## Database Schema

### Table: `promos`

```sql
CREATE TABLE promos (
  id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id            UUID NOT NULL REFERENCES tenants(id),
  name                 VARCHAR(255) NOT NULL,
  description          TEXT,
  type                 VARCHAR(50) NOT NULL,
                       -- 'percentage' | 'nominal' | 'buy_x_get_y' | 'bundle' | 'min_purchase'
  value                BIGINT NOT NULL,
                       -- percentage: 20 (artinya 20%)
                       -- nominal: 5000 (artinya Rp 5.000)
                       -- buy_x_get_y: 0 (tidak dipakai, pakai min_quantity + free_quantity)
                       -- bundle: 50000 (harga bundle)
                       -- min_purchase: 10 (artinya 10% diskon)
  applies_to           VARCHAR(50) NOT NULL DEFAULT 'all',
                       -- 'all' | 'category' | 'products'
  category_filter      VARCHAR(100),            -- jika applies_to = 'category': category path prefix
  min_quantity         INTEGER NOT NULL DEFAULT 1, -- buy X: qty minimum sebelum promo aktif
  free_quantity        INTEGER NOT NULL DEFAULT 0, -- get Y: qty gratis
  min_purchase_amount  BIGINT NOT NULL DEFAULT 0,  -- minimum subtotal untuk min_purchase type
  max_discount         BIGINT,                     -- optional: cap diskon maksimal
  start_date           TIMESTAMPTZ NOT NULL,
  end_date             TIMESTAMPTZ NOT NULL,
  is_active            BOOLEAN NOT NULL DEFAULT true,
  is_stackable         BOOLEAN NOT NULL DEFAULT false, -- bisa combine dengan promo lain?
  created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_promos_tenant ON promos(tenant_id) WHERE is_active = true;
CREATE INDEX idx_promos_active ON promos(tenant_id, start_date, end_date) WHERE is_active = true;
```

### Table: `promo_products`

```sql
-- Promo yang target produk spesifik
CREATE TABLE promo_products (
  promo_id    UUID NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  product_id  UUID NOT NULL REFERENCES products(id),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  PRIMARY KEY (promo_id, product_id)
);
```

### Table: `promo_bundle_items`

```sql
-- Bundle: produk apa saja yang harus ada
CREATE TABLE promo_bundle_items (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  promo_id    UUID NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  product_id  UUID NOT NULL REFERENCES products(id),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  quantity    INTEGER NOT NULL DEFAULT 1   -- berapa qty produk ini dalam bundle
);
```

### Table: `sale_promos` (audit trail)

```sql
CREATE TABLE sale_promos (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  sale_id         UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  promo_id        UUID NOT NULL REFERENCES promos(id),
  promo_name      VARCHAR(255) NOT NULL,   -- snapshot nama promo saat dipakai
  discount_amount BIGINT NOT NULL,          -- total diskon dari promo ini
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sale_promos_sale ON sale_promos(sale_id);
CREATE INDEX idx_sale_promos_promo ON sale_promos(promo_id);
```

---

## API Endpoints

```
GET    /api/v1/promos                           # list promos (owner)
POST   /api/v1/promos                           # create (owner only)
GET    /api/v1/promos/:id                       # detail
PUT    /api/v1/promos/:id                       # update (owner only)
DELETE /api/v1/promos/:id                       # deactivate (owner only)
GET    /api/v1/promos/applicable                # cek promo aktif untuk cart (internal, used by POS)
```

---

## Detail API Request/Response

### POST /api/v1/promos (Owner Only)

**Request — Diskon Persentase:**
```json
{
  "name": "Diskon 20% Semua Shampoo",
  "description": "Berlaku untuk semua produk kategori Shampoo",
  "type": "percentage",
  "value": 20,
  "applies_to": "category",
  "category_filter": "perawatan/shampoo",
  "max_discount": 10000,
  "start_date": "2026-06-01T00:00:00+07:00",
  "end_date": "2026-06-30T23:59:59+07:00",
  "is_stackable": false
}
```

**Request — Buy 2 Get 1:**
```json
{
  "name": "Beli 2 Gratis 1 Snack Anjing",
  "type": "buy_x_get_y",
  "value": 0,
  "applies_to": "products",
  "product_ids": ["prod-001", "prod-002", "prod-003"],
  "min_quantity": 2,
  "free_quantity": 1,
  "start_date": "2026-06-01T00:00:00+07:00",
  "end_date": "2026-06-30T23:59:59+07:00"
}
```

**Request — Bundle:**
```json
{
  "name": "Paket Mandi: Shampoo + Parfum + Handuk",
  "type": "bundle",
  "value": 50000,
  "applies_to": "products",
  "bundle_items": [
    { "product_id": "prod-shampoo", "quantity": 1 },
    { "product_id": "prod-parfum", "quantity": 1 },
    { "product_id": "prod-handuk", "quantity": 1 }
  ],
  "start_date": "2026-06-01T00:00:00+07:00",
  "end_date": "2026-12-31T23:59:59+07:00"
}
```

**Request — Min Purchase:**
```json
{
  "name": "Belanja Min 100K Diskon 10%",
  "type": "min_purchase",
  "value": 10,
  "min_purchase_amount": 100000,
  "max_discount": 20000,
  "applies_to": "all",
  "start_date": "2026-06-01T00:00:00+07:00",
  "end_date": "2026-06-30T23:59:59+07:00"
}
```

### GET /api/v1/promos/applicable

**Query Params:**
```
?product_ids=uuid1,uuid2,uuid3
&subtotal=150000
&date=2026-06-08T14:00:00+07:00    // optional, default now()
```

**Response (200):**
```json
{
  "data": [
    {
      "promo_id": "uuid",
      "name": "Diskon 20% Semua Shampoo",
      "type": "percentage",
      "applicable_items": [
        {
          "product_id": "prod-shampoo",
          "original_price": 35000,
          "discount": 7000,
          "final_price": 28000
        }
      ],
      "total_discount": 7000
    },
    {
      "promo_id": "uuid",
      "name": "Belanja Min 100K Diskon 10%",
      "type": "min_purchase",
      "applicable_items": [],
      "total_discount": 15000
    }
  ]
}
```

**Backend Logic:**
1. Query all active promos WHERE:
   - `is_active = true`
   - `start_date <= now()`
   - `end_date >= now()`
   - `tenant_id = ctx.tenant_id`
2. For each promo, check if cart qualifies:
   - `percentage/nominal`: any product in cart matches promo target?
   - `buy_x_get_y`: enough quantity of target products?
   - `bundle`: all bundle items present in cart?
   - `min_purchase`: subtotal >= min_purchase_amount?
3. Calculate discount per promo
4. Apply max_discount cap if set
5. Return applicable promos sorted by discount amount

---

## Auto-Apply Logic di POS (Frontend)

```ts
// composables/usePromoCalculator.ts

async function calculatePromos(cartItems: CartItem[]) {
  const productIds = cartItems.map(i => i.productId)
  const subtotal = cartItems.reduce((sum, i) => sum + i.price * i.quantity, 0)

  const { data } = await useApi('/promos/applicable', {
    params: { product_ids: productIds.join(','), subtotal }
  })

  // Apply promos to cart
  // Non-stackable: pick the one with highest total discount
  // Stackable: apply all stackable promos

  return {
    appliedPromos: [...],
    totalDiscount: N,
    cartWithDiscounts: [...]
  }
}
```

**POS Cart tampilan:**
```
┌──────────────────────────────────────────────────┐
│ Cart                                              │
├──────────────────────────────────────────────────┤
│ Shampoo Anti Kutu x1        Rp 35.000            │
│   🏷️ Diskon 20% Shampoo    -Rp 7.000            │
│                                                    │
│ Royal Canin 1kg x2          Rp 250.000           │
│                                                    │
│ Snack Anjing x3             Rp 30.000            │
│   🏷️ Beli 2 Gratis 1       -Rp 10.000           │
├──────────────────────────────────────────────────┤
│ Subtotal                     Rp 315.000           │
│ Promo discount               -Rp 17.000          │
│ TOTAL                        Rp 298.000           │
└──────────────────────────────────────────────────┘
```

---

## Go File Structure

```
backend/internal/promo/
├── domain.go          # Entity: Promo, PromoProduct, BundleItem, SalePromo
├── repository.go      # Interface: PromoRepository
├── usecase.go         # PromoUsecase: CRUD + CalculateApplicable
├── calculator.go      # Promo calculation engine (pure logic, no DB)
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

---

## UI Design

### Promo List (`/promo`) — Owner Only

```
┌──────────────────────────────────────────────────────────────┐
│ Sidebar │ Promo & Diskon                          [+ Promo]  │
│         │                                                     │
│         │ [Aktif] [Akan Datang] [Selesai]  ← tab filter      │
│         │                                                     │
│         │ ┌──────────────────────────────────────────────────┐│
│         │ │ Nama               │ Tipe    │ Periode    │ ⚡   ││
│         │ ├──────────────────────────────────────────────────┤│
│         │ │ 20% Shampoo        │ %       │ 1-30 Jun   │ [✏️] ││
│         │ │ Beli 2 Gratis 1    │ B2G1    │ 1-30 Jun   │ [✏️] ││
│         │ │ Min 100K Diskon 10%│ Min     │ 1-30 Jun   │ [✏️] ││
│         │ └──────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────┘
```

### Create Promo (Modal/Page)

```
┌─────────────────────────────────────┐
│ Buat Promo Baru                      │
├─────────────────────────────────────┤
│ Nama Promo *                         │
│ [Diskon 20% Shampoo                ]│
│                                      │
│ Tipe Promo *                         │
│ (●) Diskon Persentase                │
│ ( ) Diskon Nominal                   │
│ ( ) Beli X Gratis Y                  │
│ ( ) Bundle                           │
│ ( ) Minimum Pembelian                │
│                                      │
│ Nilai: [20] %                        │
│ Max diskon: [10.000] (optional)      │
│                                      │
│ Berlaku untuk:                       │
│ (●) Semua produk                     │
│ ( ) Kategori tertentu: [v Shampoo]   │
│ ( ) Produk tertentu: [+ Pilih]       │
│                                      │
│ Periode:                             │
│ [01/06/2026] s/d [30/06/2026]       │
│                                      │
│ [ ] Bisa digabung dengan promo lain  │
│                                      │
│      [Batal]  [Simpan ✓]            │
└─────────────────────────────────────┘
```

---

## Business Rules

1. **Non-stackable default** — Hanya 1 promo per item kecuali is_stackable = true.
2. **Best discount wins** — Jika multiple promo qualify untuk item yang sama, pilih diskon terbesar.
3. **Date-bound** — Promo hanya aktif dalam start_date–end_date. Di luar itu tidak muncul.
4. **Snapshot** — sale_promos menyimpan promo_name + discount_amount. Jika promo di-edit/hapus, history tetap.
5. **Kasir bisa remove** — Promo auto-apply tapi kasir bisa manually remove dari cart jika perlu.
6. **Max discount cap** — Jika set, diskon dibatasi max_discount. Contoh: 20% off tapi max Rp 10.000.

---

## Error Codes

| Code | HTTP | Kapan |
|------|------|-------|
| PROMO_NOT_FOUND | 404 | Promo tidak ditemukan |
| PROMO_EXPIRED | 400 | Promo sudah berakhir |
| VALIDATION_ERROR | 400 | Input tidak valid |
| PROMO_OVERLAP | 409 | (optional) Promo conflict dengan promo aktif lain untuk target yang sama |

---

## Testing Checklist

- [ ] Create promo percentage → success
- [ ] Create promo nominal → success
- [ ] Create promo buy_x_get_y → success
- [ ] Create promo bundle → success
- [ ] Create promo min_purchase → success
- [ ] GET applicable: percentage promo matches category → correct discount
- [ ] GET applicable: buy 2 get 1 → gratis item termurah
- [ ] GET applicable: bundle complete → bundle price applied
- [ ] GET applicable: subtotal < min_purchase → promo not applicable
- [ ] Non-stackable: only best promo applied per item
- [ ] Expired promo → not returned in applicable
- [ ] Max discount cap → discount capped
- [ ] Sale with promo → sale_promos audit trail created
- [ ] Edit promo → old sale_promos unaffected (snapshot)
