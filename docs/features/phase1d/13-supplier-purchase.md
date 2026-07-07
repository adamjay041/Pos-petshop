# Module: Supplier & Purchase (F15)

> **Phase:** 1D — Post-Transaction & Supply  
> **Priority:** #13 (setelah Inventory selesai)  
> **Go Package:** `internal/purchase`  
> **Nuxt Pages:** `/suppliers`, `/purchases`  
> **Terhubung dengan:** Inventory (M3), Consignment (F14), Analytics (M8)

---

## Tujuan / Kegunaan

Versi simple pencatatan pembelian stok:
1. CRUD supplier (nama, telepon, alamat)
2. Catat pembelian barang (tanggal, supplier, items, qty, harga beli)
3. Auto-update stok saat catat pembelian
4. Track status bayar (paid/unpaid) — untuk tahu utang ke supplier
5. History harga beli per produk

**BUKAN:** PO flow (create → approve → receive → pay). Cukup catat apa yang sudah diterima.

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Inventory (M3) | Purchase → auto increment stock, insert stock_movements |
| Consignment (F14) | Reuse suppliers table |
| Analytics (M8) | Total pengeluaran, profit margin (revenue - cost) |

---

## Database Schema

### Table: `suppliers`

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

CREATE INDEX idx_suppliers_tenant ON suppliers(tenant_id) WHERE is_active = true;
```

### Table: `purchases`

```sql
CREATE TABLE purchases (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  purchase_number   VARCHAR(50) NOT NULL,     -- PUR-YYYYMMDD-NNN
  supplier_id       UUID NOT NULL REFERENCES suppliers(id),
  total             BIGINT NOT NULL,
  payment_status    VARCHAR(50) NOT NULL DEFAULT 'paid',
                    -- 'paid' | 'unpaid'
  paid_at           TIMESTAMPTZ,
  notes             TEXT,
  created_by        UUID NOT NULL REFERENCES users(id),
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, purchase_number)
);

CREATE INDEX idx_purchases_tenant ON purchases(tenant_id, created_at DESC);
CREATE INDEX idx_purchases_supplier ON purchases(supplier_id);
CREATE INDEX idx_purchases_unpaid ON purchases(tenant_id) WHERE payment_status = 'unpaid';
```

### Table: `purchase_items`

```sql
CREATE TABLE purchase_items (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     UUID NOT NULL REFERENCES tenants(id),
  purchase_id   UUID NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
  product_id    UUID NOT NULL REFERENCES products(id),
  quantity      INTEGER NOT NULL,
  cost_price    BIGINT NOT NULL,    -- harga beli per unit saat ini
  subtotal      BIGINT NOT NULL,    -- cost_price * quantity
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_purchase_items_purchase ON purchase_items(purchase_id);
CREATE INDEX idx_purchase_items_product ON purchase_items(product_id);
```

---

## API Endpoints

### Suppliers

```
GET    /api/v1/suppliers                # list
POST   /api/v1/suppliers                # create (owner only)
GET    /api/v1/suppliers/:id            # detail + purchase history
PUT    /api/v1/suppliers/:id            # update (owner only)
DELETE /api/v1/suppliers/:id            # deactivate (owner only)
```

### Purchases

```
GET    /api/v1/purchases                # list + filter
POST   /api/v1/purchases                # create (owner only)
GET    /api/v1/purchases/:id            # detail + items
PATCH  /api/v1/purchases/:id/payment    # mark as paid (owner only)
```

---

## Detail API

### POST /api/v1/purchases (Owner Only)

**Request:**
```json
{
  "supplier_id": "uuid",
  "items": [
    { "product_id": "uuid", "quantity": 20, "cost_price": 95000 },
    { "product_id": "uuid", "quantity": 50, "cost_price": 20000 }
  ],
  "payment_status": "paid",
  "notes": "Restock bulanan Juni"
}
```

**Backend Logic (1 transaction):**
```
1. Validate: supplier exists, all products exist
2. Calculate: total = SUM(cost_price * quantity)
3. Generate purchase_number: PUR-YYYYMMDD-NNN
4. INSERT purchase
5. INSERT purchase_items
6. Per item:
   a. products.stock += quantity
   b. (Optional) products.cost_price = cost_price (update ke harga beli terbaru)
   c. INSERT stock_movements (type: 'purchase', quantity: +N, reference_id: purchase.id)
```

### PATCH /api/v1/purchases/:id/payment (Owner Only)

**Request:**
```json
{
  "payment_status": "paid"
}
```

**Logic:** Update payment_status, set paid_at = NOW()

### GET /api/v1/purchases

**Query Params:**
```
?from=2026-06-01&to=2026-06-30
&supplier_id=uuid
&payment_status=unpaid
&page=1&per_page=20
```

---

## UI Design

### Supplier List (`/suppliers`)

```
┌──────────────────────────────────────────────────────────┐
│ Sidebar │ Supplier                          [+ Supplier] │
│         │                                                 │
│         │ ┌──────────────────────────────────────────────┐│
│         │ │ Nama            │ Telepon     │ Utang │ ⚡   ││
│         │ ├──────────────────────────────────────────────┤│
│         │ │ PT Royal Canin  │ 021-1234567 │ Rp 0  │ [→] ││
│         │ │ Toko Aksesoris  │ 0812345678  │ Rp 2M │ [→] ││
│         │ │ Distributor X   │ 0856789012  │ Rp 0  │ [→] ││
│         │ └──────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────┘
```

### Purchase List (`/purchases`)

```
┌──────────────────────────────────────────────────────────────────┐
│ Sidebar │ Pembelian                              [+ Catat Beli]  │
│         │                                                         │
│         │ [📅 Juni 2026] [Status: Semua ▼] [Supplier: Semua ▼]  │
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ No. Purchase   │ Supplier     │ Total    │ Status    ││
│         │ ├──────────────────────────────────────────────────────┤│
│         │ │ PUR-0608-001   │ PT Royal     │ Rp 1.9M │ ✅ Paid   ││
│         │ │ PUR-0605-002   │ Toko Aks.    │ Rp 500K │ ⚠️ Unpaid ││
│         │ └──────────────────────────────────────────────────────┘│
│         │                                                         │
│         │ Total unpaid: Rp 500.000                                │
└──────────────────────────────────────────────────────────────────┘
```

### Create Purchase Form

```
┌─────────────────────────────────────────────────┐
│ Catat Pembelian                                  │
├─────────────────────────────────────────────────┤
│ Supplier: [v PT Royal Canin    ] [+ Baru]       │
│ Tanggal:  [08/06/2026]                          │
│                                                  │
│ Items:                                           │
│ ┌──────────────────────────────────────────────┐│
│ │ Produk         │ Qty │ Harga Beli │ Subtotal ││
│ ├──────────────────────────────────────────────┤│
│ │ [Royal Canin▼] │ [20]│ [95.000   ]│ 1.900K  ││
│ │ [Whiskas   ▼] │ [50]│ [20.000   ]│ 1.000K  ││
│ │               [+ Tambah Item]                 ││
│ └──────────────────────────────────────────────┘│
│                                                  │
│ Total: Rp 2.900.000                             │
│                                                  │
│ Status bayar:                                    │
│ (●) Sudah bayar                                  │
│ ( ) Belum bayar (utang)                          │
│                                                  │
│ Catatan: [Restock bulanan             ]         │
│                                                  │
│            [Batal]  [Simpan ✓]                  │
└─────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Simple — no PO flow** — Catat apa yang sudah diterima, bukan plan/order.
2. **Stock auto-update** — Saat purchase di-create, stock langsung naik.
3. **Unpaid tracking** — Untuk track utang ke supplier. Mark paid kapan saja.
4. **Cost price optional update** — Bisa update products.cost_price ke latest purchase price (configurable).
5. **Supplier reuse** — Satu supplier bisa punya banyak purchase records.
6. **Owner only** — Hanya owner yang bisa catat pembelian.

---

## Testing Checklist

- [ ] Create supplier → success
- [ ] Create purchase → stock updated per item
- [ ] Stock movements created (type: 'purchase')
- [ ] Purchase number auto-increment
- [ ] Mark as paid → payment_status + paid_at updated
- [ ] Filter purchases by date/supplier/status
- [ ] Total unpaid calculation correct
- [ ] Supplier detail shows purchase history
