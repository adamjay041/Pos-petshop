# Module: Consignment / Produk Titipan (F14)

> **Phase:** 1D — Post-Transaction & Supply  
> **Priority:** #14 (setelah Supplier, karena reuse suppliers table)  
> **Go Package:** `internal/consignment`  
> **Nuxt Pages:** `/inventory/consignment`  
> **Terhubung dengan:** Inventory (M3), Supplier (F15), Sales (M2)

---

## Tujuan / Kegunaan

Supplier titip barang di toko — toko tidak bayar dulu:
1. Register barang titipan (supplier, produk, qty, harga konsinyasi)
2. Auto-add ke stock saat terima
3. Track berapa yang terjual (dari sale_items)
4. Settlement: bayar ke supplier untuk yang terjual
5. Return barang yang tidak laku ke supplier

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Inventory (M3) | Consignment items = produk biasa + flag is_consignment |
| Supplier (F15) | consignments.supplier_id → suppliers.id |
| Sales (M2) | Track sold quantity dari sale_items WHERE product is consignment |

---

## Database Schema

```sql
CREATE TABLE consignments (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  supplier_id       UUID NOT NULL REFERENCES suppliers(id),
  consignment_number VARCHAR(50) NOT NULL,    -- CON-YYYYMMDD-NNN
  received_date     DATE NOT NULL,
  settlement_date   DATE,                     -- kapan dibayar ke supplier
  status            VARCHAR(50) NOT NULL DEFAULT 'active',
                    -- 'active' | 'settled' | 'returned'
  total_cost        BIGINT NOT NULL DEFAULT 0, -- total harga konsinyasi semua item
  settled_amount    BIGINT NOT NULL DEFAULT 0, -- jumlah yang dibayar ke supplier (based on sold)
  notes             TEXT,
  created_by        UUID NOT NULL REFERENCES users(id),
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, consignment_number)
);

CREATE TABLE consignment_items (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  consignment_id    UUID NOT NULL REFERENCES consignments(id) ON DELETE CASCADE,
  product_id        UUID NOT NULL REFERENCES products(id),
  quantity          INTEGER NOT NULL,          -- qty diterima
  sold_quantity     INTEGER NOT NULL DEFAULT 0, -- qty terjual (updated saat settlement)
  returned_quantity INTEGER NOT NULL DEFAULT 0, -- qty dikembalikan ke supplier
  cost_price        BIGINT NOT NULL,           -- harga per unit yang dibayar ke supplier
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_consignments_tenant ON consignments(tenant_id, status);
CREATE INDEX idx_consignment_items_product ON consignment_items(product_id);
```

---

## API Endpoints

```
GET    /api/v1/consignments                  # list
POST   /api/v1/consignments                  # create (owner only)
GET    /api/v1/consignments/:id              # detail + items + sold info
POST   /api/v1/consignments/:id/settle       # settlement (owner only)
POST   /api/v1/consignments/:id/return       # return unsold to supplier (owner only)
```

---

## Detail API

### POST /api/v1/consignments (Owner Only)

**Request:**
```json
{
  "supplier_id": "uuid",
  "received_date": "2026-06-08",
  "items": [
    { "product_id": "uuid", "quantity": 20, "cost_price": 15000 },
    { "product_id": "uuid", "quantity": 10, "cost_price": 25000 }
  ],
  "notes": "Titipan snack lokal batch Juni"
}
```

**Backend Logic (1 transaction):**
```
1. Generate consignment_number: CON-YYYYMMDD-NNN
2. INSERT consignment
3. Per item:
   a. INSERT consignment_items
   b. products.stock += quantity
   c. products.is_consignment = true (flag, bisa true jika ada active consignment)
   d. INSERT stock_movements (type: 'consignment_in', quantity: +N)
4. total_cost = SUM(quantity * cost_price)
```

### GET /api/v1/consignments/:id

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "consignment_number": "CON-20260608-001",
    "supplier": { "id": "uuid", "name": "Supplier Snack Lokal" },
    "received_date": "2026-06-08",
    "status": "active",
    "total_cost": 550000,
    "items": [
      {
        "product": { "id": "uuid", "name": "Snack Anjing Homemade" },
        "quantity": 20,
        "sold_quantity": 8,
        "returned_quantity": 0,
        "remaining": 12,
        "cost_price": 15000,
        "amount_due": 120000
      }
    ],
    "total_sold": 8,
    "total_remaining": 22,
    "amount_due": 195000
  }
}
```

**`sold_quantity` calculation:**
```sql
-- Hitung berapa yang terjual dari sale_items untuk produk ini
-- sejak consignment received_date
SELECT COALESCE(SUM(si.quantity), 0)
FROM sale_items si
JOIN sales s ON si.sale_id = s.id
WHERE si.product_id = $1
  AND s.status = 'completed'
  AND s.created_at >= $2  -- consignment.received_date
  AND s.tenant_id = $3
```

### POST /api/v1/consignments/:id/settle (Owner Only)

**Request:**
```json
{
  "notes": "Settlement Juni, transfer ke supplier"
}
```

**Backend Logic:**
```
1. Calculate sold_quantity per item (query sale_items)
2. Update consignment_items.sold_quantity
3. settled_amount = SUM(sold_quantity * cost_price)
4. Update consignment: status = 'settled', settlement_date = today, settled_amount
5. Remaining items (unsold) bisa di-return atau tetap di toko
```

### POST /api/v1/consignments/:id/return (Owner Only)

**Request:**
```json
{
  "items": [
    { "consignment_item_id": "uuid", "return_quantity": 5 }
  ],
  "notes": "Return barang tidak laku"
}
```

**Backend Logic:**
```
1. Per item:
   a. Validate: return_quantity <= (quantity - sold_quantity - returned_quantity)
   b. products.stock -= return_quantity
   c. INSERT stock_movements (type: 'consignment_out', quantity: -N)
   d. consignment_items.returned_quantity += return_quantity
2. Jika semua items fully settled/returned → status = 'returned'
```

---

## UI Design

### Consignment List (`/inventory/consignment`)

```
┌──────────────────────────────────────────────────────────────────┐
│ Sidebar │ Konsinyasi                          [+ Terima Titipan] │
│         │                                                         │
│         │ [Active] [Settled] [Returned]                           │
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ No.          │ Supplier     │ Terjual │ Due    │ ⚡  ││
│         │ ├──────────────────────────────────────────────────────┤│
│         │ │ CON-0608-001 │ Snack Lokal  │ 8/30   │ Rp 195K│ [→]││
│         │ │ CON-0601-003 │ Aksesori XYZ │ 15/20  │ Rp 375K│ [→]││
│         │ └──────────────────────────────────────────────────────┘│
│         │                                                         │
│         │ Total amount due (active): Rp 570.000                   │
└──────────────────────────────────────────────────────────────────┘
```

### Consignment Detail

```
┌────────────────────────────────────────────────────────────┐
│ CON-20260608-001 — Supplier Snack Lokal                     │
│ Diterima: 8 Jun 2026 │ Status: Active                       │
├────────────────────────────────────────────────────────────┤
│ Items:                                                      │
│ ┌──────────────────────────────────────────────────────────┐│
│ │ Produk              │ Terima │ Terjual │ Sisa │ Due      ││
│ ├──────────────────────────────────────────────────────────┤│
│ │ Snack Anjing        │ 20     │ 8       │ 12   │ Rp 120K ││
│ │ Snack Kucing        │ 10     │ 3       │ 7    │ Rp 75K  ││
│ └──────────────────────────────────────────────────────────┘│
│                                                              │
│ Total due: Rp 195.000                                        │
│                                                              │
│ [Settlement (Bayar)]  [Return Sisa]                         │
└────────────────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Consignment ≠ Purchase** — Purchase: bayar langsung. Consignment: bayar setelah laku.
2. **Produk konsinyasi = produk biasa** di POS. Kasir tidak perlu tahu mana yang konsinyasi.
3. **Sold calculation** — Dari sale_items sejak received_date. Simplified: tidak per-batch track.
4. **Settlement** — Owner hitung manual berapa terjual, bayar ke supplier di luar sistem.
5. **Return** — Barang tidak laku dikembalikan, stock dikurangi.

---

## Testing Checklist

- [ ] Create consignment → stock updated
- [ ] Stock movements created (type: 'consignment_in')
- [ ] Sold calculation from sale_items correct
- [ ] Settlement → status updated, amount calculated
- [ ] Return → stock decremented, movements created
- [ ] Consignment number auto-increment
