# Module: Retur / Refund (F9)

> **Phase:** 1D — Post-Transaction  
> **Priority:** #12 (setelah POS selesai)  
> **Go Package:** `internal/retur`  
> **Nuxt Pages:** `/sales/[id]/retur`, embedded di sale detail  
> **Terhubung dengan:** Sales (M2), Inventory (M3), Loyalty (M7), Customer (M4)

---

## Tujuan / Kegunaan

Proses pengembalian barang oleh customer:
1. Partial return (retur 1 dari 3 item)
2. Refund via cash, transfer, atau store credit (loyalty points)
3. Stock auto-revert
4. Loyalty auto-adjust (deduct earned, refund redeemed)

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Sales (M2) | returns.sale_id → sales.id |
| Inventory (M3) | Restock saat retur, stock_movements type 'return' |
| Loyalty (M7) | Adjust poin (deduct earn, refund redeem) |
| Customer (M4) | Store credit → customer.loyalty_points |

---

## Database Schema

```sql
CREATE TABLE returns (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  sale_id         UUID NOT NULL REFERENCES sales(id),
  return_number   VARCHAR(50) NOT NULL,     -- RTN-YYYYMMDD-NNN
  refund_method   VARCHAR(50) NOT NULL,     -- 'cash' | 'transfer' | 'store_credit'
  total_refund    BIGINT NOT NULL,
  notes           TEXT,
  status          VARCHAR(50) NOT NULL DEFAULT 'completed',
  processed_by    UUID NOT NULL REFERENCES users(id),
  approved_by     UUID REFERENCES users(id),  -- owner approval
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, return_number)
);

CREATE TABLE return_items (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  return_id       UUID NOT NULL REFERENCES returns(id) ON DELETE CASCADE,
  sale_item_id    UUID NOT NULL REFERENCES sale_items(id),
  product_id      UUID REFERENCES products(id),
  quantity        INTEGER NOT NULL,
  reason          TEXT NOT NULL,
  refund_amount   BIGINT NOT NULL,  -- unit_price_snapshot * quantity
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_returns_sale ON returns(sale_id);
CREATE INDEX idx_returns_tenant ON returns(tenant_id, created_at DESC);
```

---

## API Endpoints

```
POST   /api/v1/sales/:sale_id/returns    # create return
GET    /api/v1/sales/:sale_id/returns    # list returns for a sale
GET    /api/v1/returns/:id               # return detail
GET    /api/v1/returns                   # list all returns (owner)
```

---

## Detail API

### POST /api/v1/sales/:sale_id/returns

**Request:**
```json
{
  "refund_method": "cash",
  "items": [
    {
      "sale_item_id": "uuid",
      "quantity": 1,
      "reason": "Produk rusak/basi"
    }
  ],
  "notes": "Customer komplain produk sudah expired"
}
```

**Backend Logic (1 DB transaction):**
```
1. VALIDATE:
   - Sale exists, status = 'completed' (bukan voided)
   - Sale created within return window (default 7 hari, configurable)
   - Each sale_item_id belongs to this sale
   - quantity <= (sale_item.quantity - already_returned_quantity)
   - reason required per item

2. CALCULATE:
   - Per item: refund_amount = sale_item.unit_price * return_quantity
     (pakai harga saat beli, BUKAN harga sekarang)
   - total_refund = SUM(refund_amounts)

3. INSERT returns record
   - return_number: RTN-YYYYMMDD-NNN

4. INSERT return_items

5. RESTOCK per item:
   - products.stock += return_quantity
   - INSERT stock_movements (type: 'return', quantity: +N)

6. REFUND:
   - Jika 'store_credit' dan sale.customer_id != null:
     a. customer.loyalty_points += (total_refund / redeem_rate) → convert to points
     b. INSERT loyalty_transaction (type: 'earn', notes: 'Refund RTN-xxx store credit')
   - Jika 'cash' atau 'transfer': no DB action (refund dilakukan manual)

7. LOYALTY ADJUST (jika sale had customer):
   - Proportional adjust earned points:
     earned_to_deduct = floor(total_refund / earn_rate)
     loyaltyUsecase.ReversePartialEarn(customer_id, earned_to_deduct, return_id)
```

---

## UI Design

### Retur Form (dari Sale Detail)

```
┌────────────────────────────────────────────────────────────┐
│ Retur — INV-20260608-001                                    │
├────────────────────────────────────────────────────────────┤
│ Pilih item yang diretur:                                    │
│                                                             │
│ [✓] Royal Canin 1kg × 2 @ Rp 125.000                      │
│     Retur qty: [1] / 2                                      │
│     Alasan: [Produk basi / expired            ]            │
│     Refund: Rp 125.000                                      │
│                                                             │
│ [ ] Shampoo Anti Kutu × 1 @ Rp 35.000                     │
│                                                             │
├────────────────────────────────────────────────────────────┤
│ Total refund: Rp 125.000                                    │
│                                                             │
│ Metode refund:                                              │
│ (●) Cash                                                    │
│ ( ) Transfer                                                │
│ ( ) Store Credit (jadi loyalty points)                      │
│                                                             │
│ Catatan:                                                    │
│ [Customer komplain expired                                ]│
│                                                             │
│              [Batal]  [Proses Retur ✓]                      │
└────────────────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Return window:** Default 7 hari. Configurable di tenant_settings.
2. **Partial return OK** — Retur 1 dari 3 item boleh.
3. **Multiple returns per sale OK** — Tapi total retur quantity per item ≤ original quantity.
4. **Refund pakai harga beli** — unit_price_snapshot dari sale_items, bukan harga produk saat ini.
5. **Store credit** → convert ke loyalty points (amount / redeem_rate).
6. **Voided sale** → tidak bisa diretur.
7. **Owner approval** (optional) — Bisa diatur: cashier create, owner approve. Untuk pilot: langsung proses.

---

## Testing Checklist

- [ ] Create return → success, stock reverted
- [ ] Return quantity > original → error
- [ ] Return on voided sale → error
- [ ] Return after window expired → error
- [ ] Partial return → correct refund amount
- [ ] Multiple returns on same sale → quantity check correct
- [ ] Store credit refund → loyalty points added
- [ ] Cash refund → no loyalty change (just record)
- [ ] Loyalty proportional adjust → earned points deducted
- [ ] Return number auto-increment

---

## Seed Data

(Created via testing — no static seed needed)
