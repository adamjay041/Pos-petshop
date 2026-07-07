# Module: Services + Grooming Packages (F11)

> **Phase:** 1C — Services & Scheduling  
> **Priority:** #9 (sebelum Appointment dan Membership)  
> **Go Package:** `internal/service`  
> **Nuxt Pages:** `/services`, embedded di Appointment form  
> **Terhubung dengan:** Appointment (M6), Membership (F12)

---

## Tujuan / Kegunaan

1. Catalog layanan grooming (mandi, potong kuku, ear cleaning, dll)
2. Grooming packages: bundle beberapa services dengan harga spesial
3. Digunakan saat buat appointment (pilih service atau package)
4. Basis untuk membership (membership merujuk ke service/package tertentu)

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Appointment (M6) | appointment.service_id / package_id |
| Membership (F12) | membership_types.service_id / package_id |
| Analytics (M8) | Revenue per service |

---

## Database Schema

### Table: `services`

```sql
CREATE TABLE services (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  name              VARCHAR(255) NOT NULL,
  description       TEXT,
  price             BIGINT NOT NULL,           -- harga (rupiah)
  duration_minutes  INTEGER NOT NULL DEFAULT 60,
  is_active         BOOLEAN NOT NULL DEFAULT true,
  deleted_at        TIMESTAMPTZ NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_services_tenant ON services(tenant_id) WHERE deleted_at IS NULL AND is_active = true;
```

### Table: `service_packages`

```sql
CREATE TABLE service_packages (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  name              VARCHAR(255) NOT NULL,
  description       TEXT,
  price             BIGINT NOT NULL,           -- harga package (lebih murah dari sum individual)
  duration_minutes  INTEGER NOT NULL,          -- total durasi
  is_active         BOOLEAN NOT NULL DEFAULT true,
  deleted_at        TIMESTAMPTZ NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_service_packages_tenant ON service_packages(tenant_id) WHERE deleted_at IS NULL AND is_active = true;
```

### Table: `service_package_items`

```sql
CREATE TABLE service_package_items (
  package_id  UUID NOT NULL REFERENCES service_packages(id) ON DELETE CASCADE,
  service_id  UUID NOT NULL REFERENCES services(id),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  PRIMARY KEY (package_id, service_id)
);
```

---

## API Endpoints

### Services

```
GET    /api/v1/services                     # list services
POST   /api/v1/services                     # create (owner only)
GET    /api/v1/services/:id                 # detail
PUT    /api/v1/services/:id                 # update (owner only)
DELETE /api/v1/services/:id                 # soft delete (owner only)
```

### Packages

```
GET    /api/v1/service-packages             # list packages (with included services)
POST   /api/v1/service-packages             # create (owner only)
GET    /api/v1/service-packages/:id         # detail
PUT    /api/v1/service-packages/:id         # update (owner only)
DELETE /api/v1/service-packages/:id         # soft delete (owner only)
```

---

## Detail API Request/Response

### POST /api/v1/services (Owner Only)

**Request:**
```json
{
  "name": "Mandi Basic",
  "description": "Mandi dengan shampoo biasa, blow dry",
  "price": 50000,
  "duration_minutes": 45
}
```

### GET /api/v1/services

**Response (200):**
```json
{
  "data": [
    { "id": "uuid", "name": "Mandi Basic", "price": 50000, "duration_minutes": 45 },
    { "id": "uuid", "name": "Potong Kuku", "price": 15000, "duration_minutes": 15 },
    { "id": "uuid", "name": "Ear Cleaning", "price": 20000, "duration_minutes": 15 },
    { "id": "uuid", "name": "Trim Bulu", "price": 75000, "duration_minutes": 60 }
  ]
}
```

### POST /api/v1/service-packages (Owner Only)

**Request:**
```json
{
  "name": "Grooming Lengkap",
  "description": "Mandi + Potong Kuku + Ear Cleaning + Blow Dry + Parfum",
  "price": 70000,
  "duration_minutes": 90,
  "service_ids": ["uuid-mandi", "uuid-kuku", "uuid-ear"]
}
```

**Backend Logic:**
1. Validate all service_ids exist and active
2. Insert service_package
3. Insert service_package_items (link table)
4. Jika duration_minutes tidak diisi: auto-calculate = SUM(services.duration_minutes)

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Grooming Lengkap",
    "description": "Mandi + Potong Kuku + Ear Cleaning + Blow Dry + Parfum",
    "price": 70000,
    "original_price": 85000,
    "savings": 15000,
    "duration_minutes": 90,
    "services": [
      { "id": "uuid", "name": "Mandi Basic", "price": 50000 },
      { "id": "uuid", "name": "Potong Kuku", "price": 15000 },
      { "id": "uuid", "name": "Ear Cleaning", "price": 20000 }
    ]
  }
}
```

### GET /api/v1/service-packages

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Grooming Lengkap",
      "price": 70000,
      "original_price": 85000,
      "savings": 15000,
      "duration_minutes": 90,
      "services": [
        { "id": "uuid", "name": "Mandi Basic" },
        { "id": "uuid", "name": "Potong Kuku" },
        { "id": "uuid", "name": "Ear Cleaning" }
      ]
    },
    {
      "id": "uuid",
      "name": "Mandi Premium",
      "price": 85000,
      "original_price": 95000,
      "savings": 10000,
      "duration_minutes": 60,
      "services": [...]
    }
  ]
}
```

---

## Go File Structure

```
backend/internal/service/
├── domain.go          # Entity: Service, ServicePackage, PackageItem
├── repository.go      # Interface: ServiceRepository, PackageRepository
├── usecase.go         # ServiceUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

---

## Frontend (Nuxt 3)

### UI: Services & Packages Management (`/services`) — Owner

```
┌──────────────────────────────────────────────────────────────┐
│ Sidebar │ Layanan Grooming                                    │
│         │                                                     │
│         │ [Services] [Packages]  ← tabs                       │
│         │                                                     │
│         │ Tab: Services                         [+ Service]   │
│         │ ┌──────────────────────────────────────────────────┐│
│         │ │ Layanan          │ Harga    │ Durasi  │ ⚡       ││
│         │ ├──────────────────────────────────────────────────┤│
│         │ │ Mandi Basic      │ Rp 50K   │ 45 min  │ [✏️]    ││
│         │ │ Potong Kuku      │ Rp 15K   │ 15 min  │ [✏️]    ││
│         │ │ Ear Cleaning     │ Rp 20K   │ 15 min  │ [✏️]    ││
│         │ │ Trim Bulu        │ Rp 75K   │ 60 min  │ [✏️]    ││
│         │ └──────────────────────────────────────────────────┘│
│         │                                                     │
│         │ Tab: Packages                         [+ Package]   │
│         │ ┌──────────────────────────────────────────────────┐│
│         │ │ Grooming Lengkap                                  ││
│         │ │ Mandi + Kuku + Ear • 90 min                       ││
│         │ │ Rp 70.000 (hemat Rp 15.000)              [✏️]    ││
│         │ ├──────────────────────────────────────────────────┤│
│         │ │ Mandi Premium                                     ││
│         │ │ Mandi + Kuku + Parfum + Blow • 60 min             ││
│         │ │ Rp 85.000 (hemat Rp 10.000)              [✏️]    ││
│         │ └──────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────┘
```

### UI: Service/Package Picker (di Appointment Form)

```
┌─────────────────────────────────────────────┐
│ Pilih Layanan:                               │
│                                              │
│ [Services] [Packages]                        │
│                                              │
│ Packages (Recommended):                      │
│ ┌─────────────────────────────────────────┐ │
│ │ ✓ Grooming Lengkap — Rp 70.000         │ │  ← selected
│ │   Mandi + Kuku + Ear (90 min)           │ │
│ │   Hemat Rp 15.000!                      │ │
│ └─────────────────────────────────────────┘ │
│ ┌─────────────────────────────────────────┐ │
│ │   Mandi Premium — Rp 85.000             │ │
│ │   Mandi + Kuku + Parfum + Blow (60 min) │ │
│ └─────────────────────────────────────────┘ │
│                                              │
│ Individual Services:                         │
│ ┌─────────────────────────────────────────┐ │
│ │   Mandi Basic — Rp 50.000 (45 min)     │ │
│ │   Potong Kuku — Rp 15.000 (15 min)     │ │
│ │   Ear Cleaning — Rp 20.000 (15 min)    │ │
│ │   Trim Bulu — Rp 75.000 (60 min)       │ │
│ └─────────────────────────────────────────┘ │
└─────────────────────────────────────────────┘
```

---

## Business Rules

1. **Package harga < sum services** — Package HARUS lebih murah untuk jadi value proposition.
2. **original_price = SUM(services.price)** — Dihitung otomatis untuk display "hemat Rp X".
3. **Service bisa exist tanpa package** — Individual booking tetap bisa.
4. **Delete service yang ada di package** → soft delete, package tetap valid (service lama tetap terlihat di package).
5. **Appointment simpan price_snapshot** — Jika harga service/package berubah, appointment lama tidak terpengaruh.

---

## Testing Checklist

- [ ] Create service → success
- [ ] Update service price → success
- [ ] Delete service → soft delete
- [ ] Create package with services → success, original_price calculated
- [ ] Package price < original_price → validation (must be cheaper)
- [ ] GET packages → includes services list + savings
- [ ] Delete service that's in a package → allowed (soft delete)
- [ ] Package still shows in list after service soft-deleted
- [ ] Service picker in appointment form works
- [ ] Package picker shows savings

---

## Seed Data

```sql
INSERT INTO services (id, tenant_id, name, price, duration_minutes) VALUES
  ('svc-001', 'tenant-1', 'Mandi Basic', 50000, 45),
  ('svc-002', 'tenant-1', 'Potong Kuku', 15000, 15),
  ('svc-003', 'tenant-1', 'Ear Cleaning', 20000, 15),
  ('svc-004', 'tenant-1', 'Trim Bulu', 75000, 60),
  ('svc-005', 'tenant-1', 'Mandi Kutu', 80000, 60);

INSERT INTO service_packages (id, tenant_id, name, price, duration_minutes) VALUES
  ('pkg-001', 'tenant-1', 'Grooming Lengkap', 70000, 90);

INSERT INTO service_package_items (package_id, service_id, tenant_id) VALUES
  ('pkg-001', 'svc-001', 'tenant-1'),
  ('pkg-001', 'svc-002', 'tenant-1'),
  ('pkg-001', 'svc-003', 'tenant-1');
```
