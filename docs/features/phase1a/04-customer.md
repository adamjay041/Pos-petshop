# Module: Customer Profiles (M4)

> **Phase:** 1A — Foundation  
> **Priority:** #4 (setelah Inventory, sebelum POS)  
> **Go Package:** `internal/customer`  
> **Nuxt Pages:** `/customers`, `/customers/[id]`  
> **Terhubung dengan:** Sales (M2), Pet (M5), Appointment (M6), Loyalty (M7), Membership (F12), Notification

---

## Tujuan / Kegunaan

Menyimpan data pelanggan tetap petshop:
1. Data kontak (nama, telepon, email, alamat)
2. WhatsApp consent (UU PDP) — wajib sebelum kirim notifikasi
3. Hub untuk: loyalty points, riwayat transaksi, pets, appointments, memberships
4. Digunakan di POS saat kasir pilih customer (untuk loyalty earn/redeem)

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Sales/POS (M2) | sales.customer_id → customer.id (optional, null = walk-in) |
| Pet (M5) | pets.customer_id → customer.id (1 customer : many pets) |
| Appointment (M6) | appointments.customer_id → customer.id |
| Loyalty (M7) | customer.loyalty_points, loyalty_transactions |
| Membership (F12) | customer_memberships.customer_id |
| Notification | Cek customer.notif_consent sebelum kirim WA |
| Retur (F9) | Refund store credit → loyalty points customer |

---

## Database Schema

### Table: `customers`

```sql
CREATE TABLE customers (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  name            VARCHAR(255) NOT NULL,
  phone           VARCHAR(50),
  email           VARCHAR(255),
  address         TEXT,
  notif_consent   BOOLEAN NOT NULL DEFAULT false,  -- UU PDP: consent kirim WA
  loyalty_points  INTEGER NOT NULL DEFAULT 0,
  notes           TEXT,                             -- catatan internal tentang customer
  deleted_at      TIMESTAMPTZ NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_customers_tenant ON customers(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_search ON customers(tenant_id, name, phone) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_phone ON customers(tenant_id, phone) WHERE deleted_at IS NULL AND phone IS NOT NULL;
```

---

## API Endpoints

```
GET    /api/v1/customers                    # list + search
POST   /api/v1/customers                    # create
GET    /api/v1/customers/:id                # detail (termasuk summary)
PUT    /api/v1/customers/:id                # update
DELETE /api/v1/customers/:id                # soft delete
PATCH  /api/v1/customers/:id/consent        # toggle WhatsApp consent
GET    /api/v1/customers/:id/sales          # riwayat transaksi
GET    /api/v1/customers/:id/appointments   # riwayat appointment
GET    /api/v1/customers/:id/loyalty        # loyalty balance + transactions
GET    /api/v1/customers/:id/memberships    # active memberships
```

---

## Detail API Request/Response

### GET /api/v1/customers

**Query Params:**
```
?search=Budi           # search by name OR phone (ILIKE)
&page=1&per_page=20
&sort=name&order=asc
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Budi Santoso",
      "phone": "08123456789",
      "email": "budi@email.com",
      "loyalty_points": 1250,
      "notif_consent": true,
      "total_transactions": 15,
      "total_pets": 2,
      "created_at": "2026-01-15T10:00:00+07:00"
    }
  ],
  "meta": { "total": 85, "page": 1, "per_page": 20 }
}
```

### POST /api/v1/customers

**Request:**
```json
{
  "name": "Budi Santoso",
  "phone": "08123456789",
  "email": "budi@email.com",
  "address": "Jl. Raya Soreang No. 10",
  "notes": "Customer tetap, datang tiap 2 minggu",
  "notif_consent": true
}
```

**Validation:**
- name: required, max 255
- phone: optional, max 50, format Indonesia (08xx / +628xx)
- email: optional, valid email format
- address: optional
- notif_consent: optional, default false

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Budi Santoso",
    "phone": "08123456789",
    "email": "budi@email.com",
    "address": "Jl. Raya Soreang No. 10",
    "loyalty_points": 0,
    "notif_consent": true,
    "notes": "Customer tetap, datang tiap 2 minggu",
    "created_at": "2026-06-08T10:00:00+07:00"
  }
}
```

### GET /api/v1/customers/:id

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Budi Santoso",
    "phone": "08123456789",
    "email": "budi@email.com",
    "address": "Jl. Raya Soreang No. 10",
    "loyalty_points": 1250,
    "notif_consent": true,
    "notes": "Customer tetap, datang tiap 2 minggu",
    "summary": {
      "total_transactions": 15,
      "total_spent": 1875000,
      "last_visit": "2026-06-01T14:30:00+07:00",
      "total_pets": 2,
      "active_memberships": 1
    },
    "created_at": "2026-01-15T10:00:00+07:00"
  }
}
```

### PATCH /api/v1/customers/:id/consent

**Request:**
```json
{
  "notif_consent": true
}
```

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "notif_consent": true
  }
}
```

**Penting:**
- Consent = customer sudah setuju menerima WhatsApp (verbal/tertulis)
- Staff yang toggle ini harus pastikan customer sudah consent
- Jika consent di-revoke (false), semua pending notifications untuk customer ini di-cancel

---

## Go File Structure

```
backend/internal/customer/
├── domain.go          # Entity: Customer
├── repository.go      # Interface: CustomerRepository
├── usecase.go         # CustomerUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

### domain.go

```go
package customer

import (
    "context"
    "time"
    "github.com/google/uuid"
)

type Customer struct {
    ID            uuid.UUID
    TenantID      uuid.UUID
    Name          string
    Phone         *string
    Email         *string
    Address       *string
    NotifConsent  bool
    LoyaltyPoints int
    Notes         *string
    DeletedAt     *time.Time
    CreatedAt     time.Time
    UpdatedAt     time.Time
}

type CustomerSummary struct {
    TotalTransactions int
    TotalSpent        int64
    LastVisit         *time.Time
    TotalPets         int
    ActiveMemberships int
}

type CustomerFilter struct {
    Search  *string
    Page    int
    PerPage int
    SortBy  string
    Order   string
}

type CustomerRepository interface {
    Create(ctx context.Context, customer *Customer) error
    FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Customer, error)
    FindByPhone(ctx context.Context, tenantID uuid.UUID, phone string) (*Customer, error)
    List(ctx context.Context, tenantID uuid.UUID, filter CustomerFilter) ([]Customer, int64, error)
    Update(ctx context.Context, customer *Customer) error
    SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
    UpdateConsent(ctx context.Context, tenantID, id uuid.UUID, consent bool) error
    UpdateLoyaltyPoints(ctx context.Context, tenantID, id uuid.UUID, points int) error
    GetSummary(ctx context.Context, tenantID, id uuid.UUID) (*CustomerSummary, error)
}
```

---

## Frontend (Nuxt 3)

### Pages

| Page | File | Deskripsi |
|------|------|-----------|
| Customer List | `pages/customers/index.vue` | List + search |
| Customer Detail | `pages/customers/[id].vue` | Detail + tabs (info, pets, transaksi, appointment, loyalty) |

### Stores

**`stores/customer.ts`**

```ts
export const useCustomerStore = defineStore('customer', () => {
  const customers = ref<Customer[]>([])
  const currentCustomer = ref<CustomerDetail | null>(null)

  async function fetchCustomers(search?: string) { ... }
  async function fetchCustomer(id: string) { ... }
  async function createCustomer(payload: CreateCustomerPayload) { ... }
  async function updateCustomer(id: string, payload: UpdateCustomerPayload) { ... }
  async function deleteCustomer(id: string) { ... }
  async function toggleConsent(id: string, consent: boolean) { ... }

  // Search untuk POS (quick search — return minimal data)
  async function searchForPOS(query: string): Promise<CustomerMinimal[]> {
    const { data } = await useApi('/customers', { params: { search: query, per_page: 5 } })
    return data.value?.data ?? []
  }

  return { customers, currentCustomer, fetchCustomers, searchForPOS, ... }
})
```

### Components

**`components/CustomerSearchSelect.vue`** — reusable di POS dan Appointment

```
Props:
  - modelValue: string | null (customer_id)
  - placeholder: "Cari customer..."
Emits:
  - update:modelValue
  - select(customer)

UI: Input with dropdown autocomplete
  [🔍 Cari nama/telepon...    ]
  ┌──────────��───────────────────┐
  │ Budi Santoso — 0812345... │ 🏆 1250 pts │
  │ Siti Rahayu — 0856789...  │ 🏆 500 pts  │
  │ [+ Tambah Customer Baru]                  │
  └─────────���────────────────────┘
```

---

## UI Design

### Customer List (`/customers`)

```
┌──────────���───────────────────────────���───────────────────────────┐
│ Sidebar │ Pelanggan                              [+ Pelanggan]   │
│         │                                                         │
│         │ [🔍 Cari nama/telepon...                              ] │
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ Nama            │ Telepon     │ Poin  │ Pet │ ⚡     ││
│         │ ├───���─────────────────────────────────���────────────────┤│
│         │ │ Budi Santoso    │ 08123456789 │ 1.250 │ 2   │ [→]   ││
│         │ │ Siti Rahayu     │ 08567890123 │ 500   │ 1   │ [→]   ││
│         │ │ Andi Pratama    │ 08901234567 │ 0     │ 3   │ [→]   ││
│         │ └────────��───────────────────────────────��─────────────┘│
└────────────────���─────────────────────────────────────────────────┘
```

### Customer Detail (`/customers/[id]`)

```
┌─────────��─────────────────────���──────────────────────────────────┐
│ Sidebar │ ← Pelanggan                                            │
│         │                                                         │
│         │ ┌──────────────────────────────────────┐               │
│         │ │ Budi Santoso                          │               │
│         │ │ 📞 08123456789  ✉️ budi@email.com     │               │
│         │ │ 📍 Jl. Raya Soreang No. 10           │               │
│         │ │                                        │               │
│         │ │ 🏆 Loyalty: 1.250 poin                │               │
│         │ │ 📱 WhatsApp: ✅ Consent  [toggle]     │               │
│         │ │ 🛍️ 15 transaksi (total Rp 1.875.000)  │               │
│         │ │ 🎫 1 membership aktif                  │               │
│         │ │                            [✏️ Edit]   │               │
│         │ └──────────────────────────────────────┘               │
│         │                                                         │
│         │ [Pets] [Transaksi] [Appointment] [Loyalty] [Membership]│
│         │                                                         │
│         │ Tab: Pets                                                │
│         │ ┌──���───────────────────────────────────────────────────┐│
│         │ │ 🐕 Max (Golden Retriever) — 3 thn, 28kg    [→]      ││
│         │ │ 🐈 Mimi (Persia) — 2 thn, 4kg              [→]      ││
│         │ │                                [+ Tambah Pet]         ││
│         │ └──────────────────���───────────────────────────────────┘│
└──────────────────────────────────────��───────────────────────────┘
```

---

## Business Rules

1. **Customer optional di POS** — walk-in customer tidak wajib pilih customer. Tapi tanpa customer, tidak bisa earn/redeem loyalty.
2. **Phone format:** Terima format apapun (08xx, +628xx, 628xx). Standardize di backend ke format `08xx` untuk display dan `628xx` untuk WhatsApp.
3. **Soft delete:** Customer yang di-delete tetap muncul di riwayat transaksi/appointment lama. Tapi tidak muncul di search/list.
4. **UU PDP compliance:** WAJIB cek `notif_consent = true` sebelum kirim WhatsApp. Pelanggaran = denda.
5. **Loyalty points di customer table** adalah denormalized cache. Source of truth = SUM dari loyalty_transactions.

---

## Error Codes

| Code | HTTP | Kapan |
|------|------|-------|
| CUSTOMER_NOT_FOUND | 404 | Customer tidak ditemukan atau sudah di-delete |
| VALIDATION_ERROR | 400 | Input tidak valid |

---

## Testing Checklist

- [ ] Create customer → success
- [ ] Create customer tanpa phone/email → success (semua optional kecuali name)
- [ ] Search by name → found
- [ ] Search by phone → found
- [ ] Update customer → success
- [ ] Soft delete → tidak muncul di list
- [ ] Toggle consent → updated
- [ ] GET customer detail → includes summary (total_transactions, etc.)
- [ ] Customer search di POS → return minimal data + loyalty points
- [ ] Customer dengan notif_consent = false → tidak kirim WA

---

## Seed Data (Development)

```sql
INSERT INTO customers (id, tenant_id, name, phone, email, address, notif_consent, loyalty_points) VALUES
  ('cust-001', 'tenant-1', 'Budi Santoso', '08123456789', 'budi@email.com', 'Jl. Raya Soreang No. 10', true, 1250),
  ('cust-002', 'tenant-1', 'Siti Rahayu', '08567890123', NULL, 'Jl. Kopo No. 5', true, 500),
  ('cust-003', 'tenant-1', 'Andi Pratama', '08901234567', 'andi@gmail.com', NULL, false, 0);
```
