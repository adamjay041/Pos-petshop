# Module: Membership / Paket Langganan (F12)

> **Phase:** 1C — Services & Scheduling  
> **Priority:** #10 (sebelum Appointment, karena appointment bisa pakai membership)  
> **Go Package:** `internal/membership`  
> **Nuxt Pages:** `/membership`, embedded di POS + Appointment  
> **Terhubung dengan:** Services (F11), Sales (M2), Appointment (M6), Customer (M4)

---

## Tujuan / Kegunaan

Paket langganan grooming:
1. Customer beli paket (misal: 10x grooming, bayar 8x)
2. Dijual di POS sebagai item
3. Digunakan saat buat appointment (kuota berkurang)
4. Expired setelah X hari

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Services (F11) | membership_types.service_id / package_id |
| Sales/POS (M2) | Membership dijual sebagai sale_item |
| Appointment (M6) | appointment.membership_id → pakai kuota |
| Customer (M4) | customer_memberships.customer_id |

---

## Database Schema

### Table: `membership_types`

```sql
CREATE TABLE membership_types (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  name            VARCHAR(255) NOT NULL,
  description     TEXT,
  service_id      UUID REFERENCES services(id),         -- membership untuk service individual
  package_id      UUID REFERENCES service_packages(id), -- ATAU untuk package
  total_sessions  INTEGER NOT NULL,                     -- berapa kali bisa dipakai
  price           BIGINT NOT NULL,                      -- harga membership
  validity_days   INTEGER NOT NULL DEFAULT 180,         -- berlaku X hari dari pembelian
  is_active       BOOLEAN NOT NULL DEFAULT true,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  -- Constraint: harus isi salah satu service_id ATAU package_id
  CONSTRAINT chk_membership_service CHECK (
    (service_id IS NOT NULL AND package_id IS NULL) OR
    (service_id IS NULL AND package_id IS NOT NULL)
  )
);

CREATE INDEX idx_membership_types_tenant ON membership_types(tenant_id) WHERE is_active = true;
```

### Table: `customer_memberships`

```sql
CREATE TABLE customer_memberships (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id           UUID NOT NULL REFERENCES tenants(id),
  customer_id         UUID NOT NULL REFERENCES customers(id),
  membership_type_id  UUID NOT NULL REFERENCES membership_types(id),
  sale_id             UUID REFERENCES sales(id),  -- sale dimana membership dibeli
  total_sessions      INTEGER NOT NULL,
  remaining_sessions  INTEGER NOT NULL,
  purchased_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at          TIMESTAMPTZ NOT NULL,
  status              VARCHAR(50) NOT NULL DEFAULT 'active',
                      -- 'active' | 'completed' | 'expired' | 'cancelled'
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_customer_memberships ON customer_memberships(tenant_id, customer_id) WHERE status = 'active';
```

---

## API Endpoints

### Membership Types (Owner)

```
GET    /api/v1/membership-types              # list types
POST   /api/v1/membership-types              # create (owner only)
GET    /api/v1/membership-types/:id          # detail
PUT    /api/v1/membership-types/:id          # update (owner only)
DELETE /api/v1/membership-types/:id          # deactivate (owner only)
```

### Customer Memberships

```
GET    /api/v1/customers/:id/memberships     # active memberships of customer
GET    /api/v1/memberships/:id               # membership detail + usage history
```

---

## Detail API

### POST /api/v1/membership-types (Owner Only)

**Request:**
```json
{
  "name": "Paket 10x Grooming Lengkap",
  "description": "Hemat 20%! Grooming Lengkap 10 kali, berlaku 6 bulan",
  "package_id": "pkg-001",
  "total_sessions": 10,
  "price": 560000,
  "validity_days": 180
}
```

**Savings calculation:**
- Normal price: 10 × Rp 70.000 = Rp 700.000
- Membership price: Rp 560.000
- Savings: Rp 140.000 (20%)

### GET /api/v1/customers/:id/memberships

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "membership_type": {
        "id": "uuid",
        "name": "Paket 10x Grooming Lengkap",
        "service": null,
        "package": { "id": "uuid", "name": "Grooming Lengkap" }
      },
      "total_sessions": 10,
      "remaining_sessions": 7,
      "used_sessions": 3,
      "purchased_at": "2026-05-01T10:00:00+07:00",
      "expires_at": "2026-10-28T10:00:00+07:00",
      "days_remaining": 142,
      "status": "active"
    }
  ]
}
```

---

## Flow: Beli Membership di POS

```
1. Di kasir, kasir search "membership" atau klik tab "Membership"
2. Tampil list membership types aktif
3. Pilih membership → add to cart sebagai item:
   - name: "Paket 10x Grooming Lengkap"
   - unit_price: 560000
   - quantity: 1
   - is_membership: true
   - membership_type_id: uuid
4. WAJIB pilih customer (membership harus attach ke customer)
5. Checkout seperti biasa
6. Backend saat sale:
   a. Insert sale + sale_items (is_membership = true)
   b. Insert customer_memberships:
      - customer_id dari sale.customer_id
      - membership_type_id dari item
      - total_sessions = membership_type.total_sessions
      - remaining_sessions = total_sessions
      - expires_at = NOW() + validity_days
      - sale_id = sale.id
```

## Flow: Pakai Membership di Appointment

```
1. Saat buat appointment:
   - Pilih customer → fetch active memberships
   - Jika ada membership yang match service/package:
     Tampil: "Pakai membership? Sisa: 7/10 sessions. Expired: 28 Oct 2026"
2. Jika pakai:
   - appointment.membership_id = customer_membership.id
   - appointment.price_snapshot = 0 (gratis, sudah dibayar via membership)
3. Saat appointment status → 'done':
   - customer_memberships.remaining_sessions -= 1
   - Jika remaining_sessions = 0 → status = 'completed'
4. Validasi:
   - remaining_sessions > 0 (masih ada kuota)
   - expires_at > NOW() (belum expired)
   - status = 'active'
```

## Flow: Membership Expired

```
Background check (bisa di cron atau saat query):
  - WHERE expires_at < NOW() AND status = 'active'
  - Update status = 'expired'
  - Sisa kuota hangus (remaining_sessions tidak dikembalikan)
  
Dashboard alert: "2 membership akan expire dalam 7 hari"
```

---

## UI Design

### Membership Types (`/membership`) — Owner

```
┌──────────────────────────────────────────────────────────────────┐
│ Sidebar │ Membership                              [+ Membership] │
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ Paket 10x Grooming Lengkap                           ││
│         │ │ Grooming Lengkap • 10 sessions • 6 bulan             ││
│         │ │ Rp 560.000 (hemat Rp 140.000)                [✏️]   ││
│         │ ├──────────────────────────────────────────────────────┤│
│         │ │ Paket 5x Mandi Basic                                 ││
│         │ │ Mandi Basic • 5 sessions • 3 bulan                   ││
│         │ │ Rp 200.000 (hemat Rp 50.000)                 [✏️]   ││
│         │ └──────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

### Membership di POS (saat add to cart)

```
┌─────────────────────────────────────────┐
│ 🎫 Membership                            │
├─────────────────────────────────────────┤
│ Paket 10x Grooming Lengkap             │
│ Rp 560.000 • 10 sessions • 6 bulan     │
│ Hemat Rp 140.000 (20%)        [+ Cart] │
├─────────────────────────────────────────┤
│ Paket 5x Mandi Basic                   │
│ Rp 200.000 • 5 sessions • 3 bulan      │
│ Hemat Rp 50.000 (20%)         [+ Cart] │
└─────────────────────────────────────────┘
```

### Membership di Appointment Form

```
┌─────────────────────────────────────────────────────┐
│ 🎫 Membership tersedia:                              │
│ ┌─────────────────────────────────────────────────┐ │
│ │ ✓ Pakai membership                              │ │
│ │   "Paket 10x Grooming Lengkap"                  │ │
│ │   Sisa: 7/10 sessions                           │ │
│ │   Expired: 28 Oct 2026 (142 hari lagi)          │ │
│ │   Harga: Rp 0 (sudah termasuk membership)       │ │
│ └─────────────────────────────────────────────────┘ │
│                                                      │
│ ( ) Bayar normal: Rp 70.000                          │
└─────────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Membership = prepaid sessions** — Bayar di muka, pakai satu per kunjungan.
2. **Harus punya customer** — Membership tidak bisa dibeli walk-in.
3. **1 membership per service/package per customer** — Tidak bisa beli 2 paket sama sebelum yang pertama selesai/expired.
4. **Expired = hangus** — Sisa kuota tidak dikembalikan.
5. **Cancel membership** — Hanya jika sale di-void. Tidak bisa cancel parsial.
6. **Appointment cancel ≠ session consumed** — Jika appointment status → cancelled, session TIDAK berkurang.
7. **Session berkurang hanya saat appointment → done.**

---

## Testing Checklist

- [ ] Create membership type → success
- [ ] Buy membership di POS tanpa customer → error
- [ ] Buy membership di POS dengan customer → customer_membership created
- [ ] Pakai membership di appointment → price_snapshot = 0
- [ ] Appointment done → remaining_sessions -1
- [ ] Appointment cancelled → remaining_sessions unchanged
- [ ] Remaining = 0 → status = completed, tidak bisa pakai lagi
- [ ] Expired membership → tidak bisa pakai
- [ ] Void sale yang berisi membership → membership cancelled
- [ ] Dashboard alert: expiring soon

---

## Seed Data

```sql
INSERT INTO membership_types (id, tenant_id, name, package_id, total_sessions, price, validity_days) VALUES
  ('mtype-001', 'tenant-1', 'Paket 10x Grooming Lengkap', 'pkg-001', 10, 560000, 180),
  ('mtype-002', 'tenant-1', 'Paket 5x Mandi Basic', NULL, 5, 200000, 90);
-- mtype-002 needs service_id set to svc-001 (Mandi Basic)
UPDATE membership_types SET service_id = 'svc-001' WHERE id = 'mtype-002';
```
