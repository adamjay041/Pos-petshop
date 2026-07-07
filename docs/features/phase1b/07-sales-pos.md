# Module: Sales / POS Transactions (M2)

> **Phase:** 1B — Core Transaction  
> **Priority:** #7 (depends on: Auth, Inventory, Customer, Loyalty, Promo)  
> **Go Package:** `internal/sale`  
> **Nuxt Pages:** `/kasir`, `/sales`, `/sales/[id]`  
> **Terhubung dengan:** Semua modul Phase 1A + 1B, Retur (F9)

---

## Tujuan / Kegunaan

Fitur utama POS — proses penjualan di kasir:
1. Kasir interface: search produk → add to cart → checkout
2. Integrasi customer + loyalty (earn/redeem)
3. Integrasi promo (auto-apply)
4. Multi payment method (cash, QRIS, transfer, card)
5. Receipt / struk (print-ready)
6. Sales history + void
7. Auto-generate sale number (INV-YYYYMMDD-NNN)

---

## Koneksi ke Modul Lain

| Modul | Hubungan | Cara Terhubung |
|-------|----------|----------------|
| Auth (M1) | cashier_id dari JWT | `ctx.Value(domain.UserIDKey)` |
| Inventory (M3) | Search produk, decrement stock | `productRepo.FindByID`, `productRepo.DecrementStock` |
| Customer (M4) | Optional customer selection | `sale.customer_id` (nullable) |
| Loyalty (M7) | Earn + redeem poin | `loyaltyUsecase.EarnPoints`, `RedeemPoints` |
| Promo (F10) | Auto-apply diskon | `promoUsecase.CalculateApplicable` |
| Retur (F9) | Retur merujuk ke sale | `returns.sale_id → sales.id` |
| Analytics (M8) | Revenue, top products | Query dari sales + sale_items |
| Membership (F12) | Membership dijual sebagai item | sale_items bisa berisi membership |

---

## Database Schema

### Table: `sales`

```sql
CREATE TABLE sales (
  id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id               UUID NOT NULL REFERENCES tenants(id),
  sale_number             VARCHAR(50) NOT NULL,     -- INV-YYYYMMDD-NNN
  customer_id             UUID REFERENCES customers(id), -- NULL = walk-in
  cashier_id              UUID NOT NULL REFERENCES users(id),
  subtotal                BIGINT NOT NULL,            -- sum of item subtotals (before discount)
  discount                BIGINT NOT NULL DEFAULT 0,  -- total discount (manual + promo + loyalty)
  total                   BIGINT NOT NULL,            -- subtotal - discount
  payment_method          VARCHAR(50) NOT NULL,       -- 'cash' | 'qris' | 'transfer' | 'card'
  payment_amount          BIGINT NOT NULL,            -- amount paid
  change_amount           BIGINT NOT NULL DEFAULT 0,  -- kembalian (cash only)
  loyalty_points_earned   INTEGER NOT NULL DEFAULT 0,
  loyalty_points_redeemed INTEGER NOT NULL DEFAULT 0,
  loyalty_discount        BIGINT NOT NULL DEFAULT 0,  -- rupiah value dari points redeemed
  promo_discount          BIGINT NOT NULL DEFAULT 0,  -- total diskon dari promo
  status                  VARCHAR(50) NOT NULL DEFAULT 'completed',
                          -- 'completed' | 'voided'
  voided_at               TIMESTAMPTZ NULL,
  voided_by               UUID REFERENCES users(id),
  void_reason             TEXT,
  notes                   TEXT,
  created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, sale_number)
);

CREATE INDEX idx_sales_tenant ON sales(tenant_id);
CREATE INDEX idx_sales_created ON sales(tenant_id, created_at DESC);
CREATE INDEX idx_sales_customer ON sales(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_sales_number ON sales(tenant_id, sale_number);
```

### Table: `sale_items`

```sql
CREATE TABLE sale_items (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  sale_id         UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  product_id      UUID REFERENCES products(id),       -- NULL jika produk dihapus / membership item
  name_snapshot   VARCHAR(255) NOT NULL,               -- nama produk saat sale
  sku_snapshot    VARCHAR(100),                        -- SKU saat sale
  unit_price      BIGINT NOT NULL,                     -- SNAPSHOT harga saat sale
  quantity        INTEGER NOT NULL,
  discount        BIGINT NOT NULL DEFAULT 0,           -- diskon manual per item
  promo_discount  BIGINT NOT NULL DEFAULT 0,           -- diskon dari promo
  subtotal        BIGINT NOT NULL,                     -- (unit_price * quantity) - discount - promo_discount
  is_membership   BOOLEAN NOT NULL DEFAULT false,      -- true jika item ini adalah membership
  membership_type_id UUID REFERENCES membership_types(id), -- jika is_membership = true
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sale_items_sale ON sale_items(sale_id);
CREATE INDEX idx_sale_items_product ON sale_items(product_id) WHERE product_id IS NOT NULL;
```

---

## API Endpoints

```
GET    /api/v1/sales                    # list + filter (cashier/owner)
POST   /api/v1/sales                    # create sale (cashier/owner)
GET    /api/v1/sales/:id                # detail
POST   /api/v1/sales/:id/void           # void sale (owner only)
```

---

## Detail API Request/Response

### POST /api/v1/sales

**Request:**
```json
{
  "customer_id": "uuid-or-null",
  "items": [
    {
      "product_id": "uuid",
      "quantity": 2,
      "discount": 0
    },
    {
      "product_id": "uuid",
      "quantity": 1,
      "discount": 5000
    }
  ],
  "applied_promos": [
    {
      "promo_id": "uuid",
      "discount_amount": 7000
    }
  ],
  "payment_method": "cash",
  "payment_amount": 300000,
  "loyalty_points_redeemed": 500,
  "notes": ""
}
```

**Backend Logic (SEMUA dalam 1 DB transaction):**

```
1. VALIDATE:
   - Semua product_id exist dan is_active
   - payment_method valid enum
   - Jika cash: payment_amount >= total
   - Jika loyalty_points_redeemed > 0: customer_id required, balance enough

2. GENERATE sale_number:
   - Query: SELECT COUNT(*) FROM sales WHERE tenant_id = $1 AND DATE(created_at) = CURRENT_DATE
   - Format: INV-20260608-001 (increment per hari)

3. CALCULATE PRICES:
   For each item:
     a. Lock product: SELECT price, stock FROM products WHERE id = $1 FOR UPDATE
     b. item.unit_price = product.price (SNAPSHOT)
     c. item.name_snapshot = product.name
     d. item.subtotal = (unit_price * quantity) - discount - promo_discount
   
   subtotal = SUM(item.unit_price * item.quantity)
   promo_discount = SUM dari applied_promos
   loyalty_discount = loyalty_points_redeemed * redeem_rate
   total_discount = SUM(item.discount) + promo_discount + loyalty_discount
   total = subtotal - total_discount
   change_amount = payment_amount - total (jika cash, else 0)

4. INSERT sale record

5. INSERT sale_items (each item)

6. INSERT sale_promos (audit trail per promo)

7. UPDATE STOCK per item:
   - products.stock -= item.quantity
   - INSERT stock_movements (type: 'sale', quantity: -item.quantity)

8. LOYALTY (jika customer_id not null):
   a. Redeem: loyaltyUsecase.RedeemPoints(customer_id, points, sale_id)
   b. Earn: loyaltyUsecase.EarnPoints(customer_id, total, sale_id)
      (earn dihitung dari total SETELAH diskon)

9. MEMBERSHIP (jika ada item membership):
   - Insert customer_memberships record
   - (Detail di F12-membership.md)

10. COMMIT transaction
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "sale_number": "INV-20260608-001",
    "customer": { "id": "uuid", "name": "Budi Santoso" },
    "cashier": { "id": "uuid", "name": "Kasir Siti" },
    "items": [
      {
        "name_snapshot": "Royal Canin 1kg",
        "unit_price": 125000,
        "quantity": 2,
        "discount": 0,
        "promo_discount": 0,
        "subtotal": 250000
      }
    ],
    "applied_promos": [
      { "name": "Diskon 20% Shampoo", "discount_amount": 7000 }
    ],
    "subtotal": 285000,
    "discount": 24000,
    "total": 261000,
    "payment_method": "cash",
    "payment_amount": 300000,
    "change_amount": 39000,
    "loyalty_points_earned": 261,
    "loyalty_points_redeemed": 500,
    "loyalty_discount": 500,
    "created_at": "2026-06-08T14:30:00+07:00"
  }
}
```

### POST /api/v1/sales/:id/void (Owner Only)

**Request:**
```json
{
  "reason": "Customer komplain, salah input item"
}
```

**Backend Logic (1 transaction):**
```
1. Find sale → must be status 'completed'
2. Update sale:
   - status = 'voided'
   - voided_at = NOW()
   - voided_by = ctx.user_id
   - void_reason = reason

3. REVERT STOCK per item:
   - products.stock += item.quantity
   - INSERT stock_movements (type: 'return', quantity: +item.quantity)

4. REVERT LOYALTY:
   - Jika ada loyalty earned → deduct
   - Jika ada loyalty redeemed → refund back

5. MEMBERSHIP:
   - Jika sale berisi membership → cancel membership
   - customer_memberships.status = 'cancelled'
```

### GET /api/v1/sales

**Query Params:**
```
?from=2026-06-01&to=2026-06-08    # date range
&customer_id=uuid                   # filter by customer
&status=completed                   # completed | voided
&page=1&per_page=20
&sort=created_at&order=desc
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "sale_number": "INV-20260608-003",
      "customer_name": "Budi Santoso",
      "cashier_name": "Kasir Siti",
      "total": 261000,
      "payment_method": "cash",
      "status": "completed",
      "items_count": 3,
      "created_at": "2026-06-08T14:30:00+07:00"
    }
  ],
  "meta": { "total": 150, "page": 1, "per_page": 20 }
}
```

---

## Go File Structure

```
backend/internal/sale/
├── domain.go          # Entity: Sale, SaleItem, SalePromo, CreateSaleCommand
├── repository.go      # Interface: SaleRepository, SaleItemRepository
├── usecase.go         # SaleUsecase: Create, Void, List, GetByID
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

### domain.go

```go
package sale

type Sale struct {
    ID                    uuid.UUID
    TenantID              uuid.UUID
    SaleNumber            string
    CustomerID            *uuid.UUID
    CashierID             uuid.UUID
    Subtotal              int64
    Discount              int64
    Total                 int64
    PaymentMethod         string
    PaymentAmount         int64
    ChangeAmount          int64
    LoyaltyPointsEarned   int
    LoyaltyPointsRedeemed int
    LoyaltyDiscount       int64
    PromoDiscount         int64
    Status                string
    VoidedAt              *time.Time
    VoidedBy              *uuid.UUID
    VoidReason            *string
    Notes                 *string
    Items                 []SaleItem
    Promos                []SalePromo
    CreatedAt             time.Time
}

type CreateSaleCommand struct {
    CustomerID            *uuid.UUID
    Items                 []CreateSaleItemCommand
    AppliedPromos         []AppliedPromo
    PaymentMethod         string
    PaymentAmount         int64
    LoyaltyPointsRedeemed int
    Notes                 *string
}

type CreateSaleItemCommand struct {
    ProductID        uuid.UUID
    Quantity         int
    Discount         int64  // manual discount per item
    IsMembership     bool
    MembershipTypeID *uuid.UUID
}
```

---

## Frontend (Nuxt 3)

### Stores

**`stores/sale.ts`**

```ts
export const useSaleStore = defineStore('sale', () => {
  // === CART STATE ===
  const cartItems = ref<CartItem[]>([])
  const selectedCustomer = ref<Customer | null>(null)
  const loyaltyPointsToRedeem = ref(0)
  const appliedPromos = ref<AppliedPromo[]>([])
  const paymentMethod = ref<'cash' | 'qris' | 'transfer' | 'card'>('cash')
  const paymentAmount = ref(0)
  const notes = ref('')

  // === COMPUTED ===
  const subtotal = computed(() =>
    cartItems.value.reduce((sum, item) => sum + item.unitPrice * item.quantity, 0)
  )
  const manualDiscount = computed(() =>
    cartItems.value.reduce((sum, item) => sum + item.discount, 0)
  )
  const promoDiscount = computed(() =>
    appliedPromos.value.reduce((sum, p) => sum + p.discountAmount, 0)
  )
  const loyaltyDiscount = computed(() =>
    loyaltyPointsToRedeem.value * loyaltyRedeemRate.value
  )
  const totalDiscount = computed(() =>
    manualDiscount.value + promoDiscount.value + loyaltyDiscount.value
  )
  const total = computed(() => subtotal.value - totalDiscount.value)
  const changeAmount = computed(() =>
    paymentMethod.value === 'cash' ? Math.max(0, paymentAmount.value - total.value) : 0
  )
  const canCheckout = computed(() =>
    cartItems.value.length > 0 && paymentAmount.value >= total.value
  )

  // === ACTIONS ===
  function addToCart(product: Product) { ... }
  function removeFromCart(index: number) { ... }
  function updateQuantity(index: number, qty: number) { ... }
  function updateDiscount(index: number, discount: number) { ... }
  function selectCustomer(customer: Customer | null) { ... }
  function clearCart() { ... }

  async function recalculatePromos() {
    // Call GET /promos/applicable with current cart
    // Update appliedPromos
  }

  async function checkout() {
    const { data } = await useApi('/sales', {
      method: 'POST',
      body: { ... }  // build from cart state
    })
    clearCart()
    return data.value
  }

  return { cartItems, selectedCustomer, subtotal, total, ... }
})
```

---

## UI Design

### POS / Kasir Page (`/kasir`)

```
┌────────────────────────────────────────────────────────────────────────┐
│ Sidebar │ Kasir - POS                                                  │
│         │                                                              │
│         │ ┌─── Product Search ──────────────┐ ┌─── Cart ────────────┐ │
│         │ │ [🔍 Cari produk/SKU...        ] │ │ Customer:            │ │
│         │ │                                  │ │ [🔍 Budi Santoso ×] │ │
│         │ │ ┌──────────────────────────────┐ │ │ 🏆 1.250 poin       │ │
│         │ │ │ Kategori: [Semua ▼]          │ │ │                      │ │
│         │ │ │                              │ │ │ ┌──────────────────┐ │ │
│         │ │ │ ┌────────────┐ ┌──────────┐ │ │ │ │ Royal Canin ×2   │ │ │
│         │ │ │ │ Royal Canin│ │ Whiskas  │ │ │ │ │ Rp 250.000       │ │ │
│         │ │ │ │ Rp 125.000 │ │ Rp 28.000│ │ │ │ ├──────────────────┤ │ │
│         │ │ │ │ Stok: 15   │ │ Stok: ⚠2 │ │ │ │ │ Shampoo ×1       │ │ │
│         │ │ │ └────────────┘ └──────────┘ │ │ │ │ Rp 35.000        │ │ │
│         │ │ │ ┌────────────┐ ┌──────────┐ │ │ │ │ 🏷️ -Rp 7.000     │ │ │
│         │ │ │ │ Kalung M   │ │ Shampoo  │ │ │ │ └──────────────────┘ │ │
│         │ │ │ │ Rp 45.000  │ │ Rp 35.000│ │ │ │                      │ │
│         │ │ │ └────────────┘ └──────────┘ │ │ │ Subtotal: Rp 285.000│ │
│         │ │ └──────────────────────────────┘ │ │ Promo:    -Rp 7.000 │ │
│         │ └──────────────────────────────────┘ │ Loyalty:  -Rp 500   │ │
│         │                                      │ ─────────────────── │ │
│         │                                      │ TOTAL: Rp 277.500   │ │
│         │                                      │                      │ │
│         │                                      │ Bayar:               │ │
│         │                                      │ [Cash▼] [300.000  ] │ │
│         │                                      │ Kembali: Rp 22.500  │ │
│         │                                      │                      │ │
│         │                                      │ [      BAYAR ✓     ]│ │
│         │                                      └──────────────────────┘ │
└────────────────────────────────────────────────────────────────────────┘
```

### Receipt (Modal setelah checkout)

```
┌─────────────────────────────┐
│     🐾 PETSHOT SOREANG      │
│    Jl. Raya Soreang No. 1   │
│       Tel: 022-1234567       │
│                              │
│ INV-20260608-001             │
│ 8 Jun 2026 14:30             │
│ Kasir: Siti                  │
│ Customer: Budi Santoso       │
│──────────────────────────────│
│ Royal Canin 1kg    2 @125.000│
│                    Rp 250.000│
│ Shampoo Anti Kutu  1 @ 35.000│
│                     Rp 35.000│
│  Promo 20%          -Rp 7.000│
│──────────────────────────────│
│ Subtotal           Rp 285.000│
│ Diskon promo        -Rp 7.000│
│ Diskon loyalty        -Rp 500│
│──────────────────────────────│
│ TOTAL              Rp 277.500│
│ Bayar (Cash)       Rp 300.000│
│ Kembali             Rp 22.500│
│──────────────────────────────│
│ Poin earned: +277             │
│ Poin redeemed: -500           │
│ Saldo poin: 1.027             │
│                              │
│    Terima kasih! 🐾          │
│──────────────────────────────│
└─────────────────────────────┘
[Print]  [Selesai]
```

### Sales History (`/sales`)

```
┌───────────────────────────────────────────────────────────────────┐
│ Sidebar │ Riwayat Penjualan                                       │
│         │                                                         │
│         │ [📅 01/06 - 08/06] [Status: Semua ▼] [🔍 No. Invoice] │
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ Invoice       │ Customer   │ Total     │ Status│ ⚡ ││
│         │ ├──────────────────────────────────────────────────────┤│
│         │ │ INV-0608-003  │ Budi S.    │ Rp 277.5K │ ✅    │ [→]││
│         │ │ INV-0608-002  │ Walk-in    │ Rp 45.0K  │ ✅    │ [→]││
│         │ │ INV-0608-001  │ Siti R.    │ Rp 128.0K │ ❌void│ [→]││
│         │ └──────────────────────────────────────────────────────┘│
└───────────────────────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Sale number format:** `INV-YYYYMMDD-NNN` — NNN reset per hari, auto-increment.
2. **Price snapshot:** `sale_items.unit_price` = harga saat sale. JANGAN JOIN ke products untuk harga completed sale.
3. **Walk-in:** customer_id = null. Tidak ada loyalty earn/redeem.
4. **Stock warning:** Jika stok < quantity, tampil warning di kasir tapi TIDAK block sale (bisa oversell, karena stok belum tentu akurat real-time).
5. **Cash kembalian:** `change_amount = payment_amount - total`. Untuk non-cash, change_amount = 0.
6. **Void = soft status change.** Sale record tetap ada, status = 'voided'. Stock reverted.
7. **Loyalty earn dihitung dari total** (setelah diskon), bukan subtotal.
8. **Promo ditentukan frontend** (melalui /promos/applicable), dikirim ke backend sebagai applied_promos. Backend validate ulang.
9. **Cart 100% frontend state** — tidak persist ke DB sampai checkout.

---

## Error Codes

| Code | HTTP | Kapan |
|------|------|-------|
| PRODUCT_NOT_FOUND | 404 | Product di cart tidak ditemukan |
| INSUFFICIENT_PAYMENT | 400 | payment_amount < total |
| INVALID_PAYMENT_METHOD | 400 | Method bukan enum valid |
| SALE_ALREADY_VOIDED | 400 | Sale sudah di-void |
| SALE_NOT_FOUND | 404 | Sale tidak ditemukan |
| INSUFFICIENT_LOYALTY | 400 | Loyalty points to redeem > balance |
| PROMO_NOT_VALID | 400 | Applied promo sudah expired / tidak qualify |

---

## Testing Checklist

- [ ] Create sale tanpa customer (walk-in) → success, no loyalty
- [ ] Create sale dengan customer → loyalty earned
- [ ] Create sale + redeem loyalty → balance berkurang, diskon applied
- [ ] Create sale + promo → promo discount applied, audit trail created
- [ ] Sale number auto-increment per hari
- [ ] Cash payment: kembalian dihitung benar
- [ ] QRIS/transfer payment: change_amount = 0
- [ ] Payment < total → error
- [ ] Void sale → stock reverted
- [ ] Void sale → loyalty reversed
- [ ] Void sale yang sudah void → error
- [ ] Stock movement tercatat untuk setiap item
- [ ] Price snapshot di sale_items benar
- [ ] Sales list filter by date range → correct
- [ ] Sales list filter by customer → correct
- [ ] Receipt data lengkap dan benar
