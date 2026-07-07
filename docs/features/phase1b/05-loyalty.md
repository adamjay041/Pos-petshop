# Module: Loyalty Points (M7)

> **Phase:** 1B — Core Transaction  
> **Priority:** #5 (sebelum POS, karena POS butuh earn/redeem logic)  
> **Go Package:** `internal/loyalty`  
> **Nuxt Pages:** embedded di Customer detail, POS checkout, `/settings/loyalty`  
> **Terhubung dengan:** Sales (M2), Customer (M4), Retur (F9), Membership (F12)

---

## Tujuan / Kegunaan

Sistem poin reward untuk customer tetap:
1. **Earn:** Customer dapat poin setiap belanja (1 poin per Rp 1.000 default)
2. **Redeem:** Gunakan poin sebagai diskon (1 poin = Rp 1 default)
3. **Config:** Owner bisa atur earn_rate dan redeem_rate
4. **Audit trail:** Semua perubahan poin tercatat (earn/redeem/adjustment)

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Sales/POS (M2) | Earn saat checkout, redeem sebagai diskon |
| Customer (M4) | customer.loyalty_points = current balance |
| Retur (F9) | Void/retur → adjust loyalty (deduct earn, refund redeem) |
| Membership (F12) | Beli membership juga earn poin |
| Analytics (M8) | Total points issued/redeemed |

---

## Database Schema

### Table: `loyalty_transactions`

```sql
CREATE TABLE loyalty_transactions (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     UUID NOT NULL REFERENCES tenants(id),
  customer_id   UUID NOT NULL REFERENCES customers(id),
  sale_id       UUID REFERENCES sales(id),       -- null untuk adjustment
  return_id     UUID REFERENCES returns(id),     -- null kecuali dari retur
  type          VARCHAR(50) NOT NULL,            -- 'earn' | 'redeem' | 'adjustment'
  points        INTEGER NOT NULL,                -- positive = earn, negative = redeem/deduct
  balance_after INTEGER NOT NULL,                -- saldo setelah transaksi ini
  notes         TEXT,
  created_by    UUID REFERENCES users(id),       -- null jika otomatis
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_loyalty_tx_customer ON loyalty_transactions(tenant_id, customer_id, created_at DESC);
CREATE INDEX idx_loyalty_tx_sale ON loyalty_transactions(sale_id) WHERE sale_id IS NOT NULL;
```

### Table: `tenant_settings` (shared config table)

```sql
CREATE TABLE tenant_settings (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  key         VARCHAR(100) NOT NULL,
  value       JSONB NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, key)
);

-- Loyalty config entries:
-- key: 'loyalty_earn_rate'    → value: {"amount": 1000}   (1 poin per Rp 1.000)
-- key: 'loyalty_redeem_rate'  → value: {"amount": 1}      (1 poin = Rp 1)
-- key: 'loyalty_enabled'      → value: {"enabled": true}
```

---

## Config Defaults

| Setting | Default | Artinya |
|---------|---------|---------|
| loyalty_earn_rate | 1000 | Setiap Rp 1.000 belanja = 1 poin |
| loyalty_redeem_rate | 1 | 1 poin bisa ditukar Rp 1 diskon |
| loyalty_enabled | true | Loyalty system aktif |

**Contoh:**
- Customer belanja Rp 125.000 → earn 125 poin (125000 / 1000)
- Customer redeem 500 poin → diskon Rp 500 (500 * 1)

---

## API Endpoints

```
GET    /api/v1/loyalty/config                    # get config (owner)
PUT    /api/v1/loyalty/config                    # update config (owner only)
GET    /api/v1/customers/:id/loyalty             # balance + transaction history
POST   /api/v1/customers/:id/loyalty/adjust      # manual adjustment (owner only)
```

---

## Detail API Request/Response

### GET /api/v1/loyalty/config

**Response (200):**
```json
{
  "data": {
    "enabled": true,
    "earn_rate": 1000,
    "redeem_rate": 1
  }
}
```

### PUT /api/v1/loyalty/config (Owner Only)

**Request:**
```json
{
  "enabled": true,
  "earn_rate": 1000,
  "redeem_rate": 1
}
```

**Validation:**
- earn_rate: required, > 0
- redeem_rate: required, > 0
- enabled: required, boolean

### GET /api/v1/customers/:id/loyalty

**Query Params:**
```
?page=1&per_page=20
```

**Response (200):**
```json
{
  "data": {
    "balance": 1250,
    "total_earned": 2000,
    "total_redeemed": 750,
    "transactions": [
      {
        "id": "uuid",
        "type": "earn",
        "points": 125,
        "balance_after": 1250,
        "sale_id": "uuid",
        "notes": null,
        "created_at": "2026-06-08T14:30:00+07:00"
      },
      {
        "id": "uuid",
        "type": "redeem",
        "points": -500,
        "balance_after": 1125,
        "sale_id": "uuid",
        "notes": null,
        "created_at": "2026-06-01T10:00:00+07:00"
      }
    ]
  },
  "meta": { "total": 30, "page": 1, "per_page": 20 }
}
```

### POST /api/v1/customers/:id/loyalty/adjust (Owner Only)

**Request:**
```json
{
  "points": 100,
  "notes": "Koreksi poin hilang karena system error"
}
```

**Validation:**
- points: required, integer (bisa negatif)
- notes: required (wajib ada alasan)
- Hasil balance setelah adjustment tidak boleh < 0

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "type": "adjustment",
    "points": 100,
    "balance_after": 1350,
    "notes": "Koreksi poin hilang karena system error"
  }
}
```

---

## Internal Logic (Called by Other Modules)

### EarnPoints (dipanggil oleh Sale usecase)

```go
// Dipanggil dalam transaksi DB yang sama dengan create sale
func (u *LoyaltyUsecase) EarnPoints(ctx context.Context, customerID uuid.UUID, saleTotal int64, saleID uuid.UUID) (int, error) {
    config := u.getConfig(ctx) // earn_rate dari tenant_settings
    if !config.Enabled {
        return 0, nil
    }

    earnedPoints := int(saleTotal / int64(config.EarnRate)) // floor division
    if earnedPoints <= 0 {
        return 0, nil
    }

    // 1. Get current balance
    customer, _ := u.customerRepo.FindByID(ctx, tenantID, customerID)
    newBalance := customer.LoyaltyPoints + earnedPoints

    // 2. Insert loyalty_transaction
    tx := &LoyaltyTransaction{
        TenantID:     tenantID,
        CustomerID:   customerID,
        SaleID:       &saleID,
        Type:         "earn",
        Points:       earnedPoints,
        BalanceAfter: newBalance,
    }
    u.loyaltyRepo.Create(ctx, tx)

    // 3. Update customer.loyalty_points
    u.customerRepo.UpdateLoyaltyPoints(ctx, tenantID, customerID, newBalance)

    return earnedPoints, nil
}
```

### RedeemPoints (dipanggil oleh Sale usecase)

```go
func (u *LoyaltyUsecase) RedeemPoints(ctx context.Context, customerID uuid.UUID, points int, saleID uuid.UUID) (int64, error) {
    config := u.getConfig(ctx)

    // Validate: enough balance
    customer, _ := u.customerRepo.FindByID(ctx, tenantID, customerID)
    if customer.LoyaltyPoints < points {
        return 0, domain.ErrInvalidInput // "Poin tidak cukup"
    }

    discountValue := int64(points) * int64(config.RedeemRate)
    newBalance := customer.LoyaltyPoints - points

    // 1. Insert loyalty_transaction
    tx := &LoyaltyTransaction{
        TenantID:     tenantID,
        CustomerID:   customerID,
        SaleID:       &saleID,
        Type:         "redeem",
        Points:       -points, // negative
        BalanceAfter: newBalance,
    }
    u.loyaltyRepo.Create(ctx, tx)

    // 2. Update customer.loyalty_points
    u.customerRepo.UpdateLoyaltyPoints(ctx, tenantID, customerID, newBalance)

    return discountValue, nil // return discount amount in rupiah
}
```

### ReverseEarn (dipanggil oleh Void/Retur)

```go
func (u *LoyaltyUsecase) ReverseEarn(ctx context.Context, customerID uuid.UUID, saleID uuid.UUID) error {
    // Find original earn transaction for this sale
    // Deduct those points
    // Insert adjustment transaction with notes: "Void sale INV-xxx"
}
```

---

## Go File Structure

```
backend/internal/loyalty/
├── domain.go          # Entity: LoyaltyTransaction, LoyaltyConfig
├── repository.go      # Interface: LoyaltyRepository, SettingsRepository
├── usecase.go         # LoyaltyUsecase: EarnPoints, RedeemPoints, Adjust, GetConfig
├── handler.go         # Gin handlers (config + manual adjust)
└── repo_impl.go       # pgx implementation
```

---

## Frontend (Nuxt 3)

### Dimana Loyalty Muncul

1. **Customer Detail** → Tab "Loyalty": balance, history
2. **POS Checkout** → Setelah pilih customer: "🏆 1.250 poin" + input redeem
3. **Receipt** → "Poin earned: +125"
4. **Settings** → `/settings/loyalty`: owner configure rates

### UI: Loyalty di POS

```
┌─────────────────────────────────────┐
│ Customer: Budi Santoso              │
│ 🏆 Saldo Poin: 1.250               │
│                                      │
│ Gunakan poin? [  500  ] poin        │
│ = Diskon Rp 500                      │
│ Saldo setelah: 750 poin             │
└─────────────────────────────────────┘
```

### UI: Loyalty Config (`/settings/loyalty`)

```
┌─────────────────────────────────────┐
│ Pengaturan Loyalty                   │
├─────────────────────────────────────┤
│ Status: [✅ Aktif]                   │
│                                      │
│ Earn Rate:                           │
│ Setiap Rp [1.000] belanja = 1 poin  │
│                                      │
│ Redeem Rate:                         │
│ 1 poin = Rp [1] diskon              │
│                                      │
│ [Simpan]                             │
└─────────────────────────────────────┘
```

---

## Business Rules

1. **Earn hanya jika ada customer** — Walk-in tanpa pilih customer tidak earn poin.
2. **Redeem tidak boleh > balance** — Validasi di backend.
3. **Redeem tidak boleh > subtotal** — Diskon dari poin dibatasi max = subtotal transaksi.
4. **Floor division** — Rp 1.500 belanja dengan rate 1000 = 1 poin (bukan 1.5).
5. **Void sale → reverse earn** — Poin yang sudah di-earn dari sale yang di-void harus di-deduct.
6. **Void sale → reverse redeem** — Poin yang di-redeem di sale yang di-void harus dikembalikan.
7. **Points tidak bisa negatif** — customer.loyalty_points >= 0 selalu.

---

## Testing Checklist

- [ ] GET config → return defaults jika belum di-set
- [ ] PUT config → update rates
- [ ] Sale dengan customer → earn poin otomatis
- [ ] Sale tanpa customer → tidak earn
- [ ] Earn calculation correct (floor division)
- [ ] Redeem poin → diskon applied, balance berkurang
- [ ] Redeem > balance → error
- [ ] Manual adjustment + → balance naik
- [ ] Manual adjustment - → balance turun (tapi tidak < 0)
- [ ] Void sale → earn reversed, redeem refunded
- [ ] Loyalty disabled → tidak earn/redeem
- [ ] Transaction history sorted by date desc
