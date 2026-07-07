# Module: Pet Profiles + Grooming Notes (M5)

> **Phase:** 1C — Services & Scheduling  
> **Priority:** #8 (sebelum Appointment)  
> **Go Package:** `internal/pet`  
> **Nuxt Pages:** embedded di `/customers/[id]`, `/pets/[id]`  
> **Terhubung dengan:** Customer (M4), Appointment (M6), Grooming Notes (baru)

---

## Tujuan / Kegunaan

1. Data hewan peliharaan milik customer
2. Dipilih saat buat appointment grooming
3. Grooming notes: catatan kondisi pet setelah setiap kunjungan grooming
4. History kondisi pet → groomer selanjutnya bisa lihat riwayat

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Customer (M4) | pets.customer_id → customers.id (1:many) |
| Appointment (M6) | appointments.pet_id → pets.id |
| Grooming Notes | pet_grooming_notes.pet_id → pets.id |

---

## Database Schema

### Table: `pets`

```sql
CREATE TABLE pets (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  customer_id UUID NOT NULL REFERENCES customers(id),
  name        VARCHAR(255) NOT NULL,
  species     VARCHAR(100) NOT NULL,  -- 'dog'|'cat'|'rabbit'|'bird'|'fish'|'hamster'|'reptile'|'other'
  breed       VARCHAR(100),
  birth_date  DATE,
  weight_kg   NUMERIC(5,2),
  color       VARCHAR(100),
  gender      VARCHAR(20),            -- 'male'|'female'|'unknown'
  notes       TEXT,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pets_tenant ON pets(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_pets_customer ON pets(customer_id) WHERE deleted_at IS NULL;
```

### Table: `pet_grooming_notes`

```sql
CREATE TABLE pet_grooming_notes (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  pet_id          UUID NOT NULL REFERENCES pets(id),
  appointment_id  UUID REFERENCES appointments(id),  -- nullable (bisa note tanpa appointment)
  condition_area  VARCHAR(50) NOT NULL,
                  -- 'skin'|'coat'|'ears'|'nails'|'teeth'|'eyes'|'weight'|'behavior'|'overall'
  severity        VARCHAR(50) NOT NULL DEFAULT 'normal',
                  -- 'normal'|'perlu_perhatian'|'masalah'
  notes           TEXT NOT NULL,
  recommendations TEXT,
  created_by      UUID NOT NULL REFERENCES users(id),  -- groomer
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_grooming_notes_pet ON pet_grooming_notes(pet_id, created_at DESC);
CREATE INDEX idx_grooming_notes_appointment ON pet_grooming_notes(appointment_id);
```

---

## API Endpoints

### Pets

```
GET    /api/v1/customers/:customer_id/pets    # list pets of customer
POST   /api/v1/customers/:customer_id/pets    # create pet
GET    /api/v1/pets/:id                       # detail pet
PUT    /api/v1/pets/:id                       # update
DELETE /api/v1/pets/:id                       # soft delete
```

### Grooming Notes

```
GET    /api/v1/pets/:id/grooming-notes        # history notes for pet
POST   /api/v1/pets/:id/grooming-notes        # create note (groomer/owner)
GET    /api/v1/appointments/:id/grooming-notes # notes for specific appointment
```

---

## Detail API Request/Response

### POST /api/v1/customers/:customer_id/pets

**Request:**
```json
{
  "name": "Max",
  "species": "dog",
  "breed": "Golden Retriever",
  "birth_date": "2023-03-15",
  "weight_kg": 28.5,
  "color": "Golden",
  "gender": "male",
  "notes": "Takut air, perlu gentle handling"
}
```

**Validation:**
- name: required, max 255
- species: required, enum
- breed: optional, max 100
- birth_date: optional, not in future
- weight_kg: optional, > 0
- gender: optional, enum

### POST /api/v1/pets/:id/grooming-notes

**Request:**
```json
{
  "appointment_id": "uuid-or-null",
  "condition_area": "skin",
  "severity": "perlu_perhatian",
  "notes": "Kulit kering di area punggung, ada kemerahan ringan",
  "recommendations": "Gunakan shampoo medicated, kontrol ulang 2 minggu"
}
```

**Validation:**
- condition_area: required, enum
- severity: required, enum
- notes: required, min 10 chars
- recommendations: optional
- appointment_id: optional (jika dari appointment flow, otomatis diisi)

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "pet_id": "uuid",
    "appointment_id": "uuid",
    "condition_area": "skin",
    "severity": "perlu_perhatian",
    "notes": "Kulit kering di area punggung, ada kemerahan ringan",
    "recommendations": "Gunakan shampoo medicated, kontrol ulang 2 minggu",
    "created_by": { "id": "uuid", "name": "Ahmad Groomer" },
    "created_at": "2026-06-08T15:00:00+07:00"
  }
}
```

### GET /api/v1/pets/:id/grooming-notes

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "condition_area": "skin",
      "severity": "perlu_perhatian",
      "notes": "Kulit kering di area punggung",
      "recommendations": "Shampoo medicated",
      "appointment": { "id": "uuid", "scheduled_at": "2026-06-08T10:00:00+07:00", "service_name": "Grooming Lengkap" },
      "created_by": { "id": "uuid", "name": "Ahmad Groomer" },
      "created_at": "2026-06-08T15:00:00+07:00"
    }
  ],
  "meta": { "total": 12, "page": 1, "per_page": 20 }
}
```

---

## Go File Structure

```
backend/internal/pet/
├── domain.go          # Entity: Pet, GroomingNote
├── repository.go      # Interface: PetRepository, GroomingNoteRepository
├── usecase.go         # PetUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

---

## Frontend (Nuxt 3)

### UI: Pet List (di Customer Detail)

```
┌────────────────────────────────────────────────┐
│ Hewan Peliharaan                [+ Tambah Pet] │
├────────────────────────────────────────────────┤
│ 🐕 Max                                         │
│    Golden Retriever • 3 thn • 28.5 kg • ♂     │
│    ⚠️ Catatan terakhir: "Kulit kering"          │
│                                          [→]   │
├────────────────────────────────────────────────┤
│ 🐈 Mimi                                        │
│    Persia • 2 thn • 4 kg • ♀                   │
│    ✅ Kondisi normal                            │
│                                          [→]   │
└────────────────────────────────────────────────┘
```

### UI: Pet Detail + Grooming Notes

```
┌─────────────────────────────────────────────────────┐
│ ← Budi Santoso                                       │
│                                                       │
│ 🐕 Max — Golden Retriever                            │
│ Lahir: 15 Mar 2023 (3 thn) • 28.5 kg • ♂ Golden    │
│ Catatan: Takut air, perlu gentle handling             │
│                                         [✏️ Edit]    │
│                                                       │
│ [Info] [Riwayat Grooming] [Appointment]               │
│                                                       │
│ Tab: Riwayat Grooming                                 │
│ ┌─────────────────────────────────────────────���─────┐ │
│ │ 8 Jun 2026 — Grooming Lengkap (Ahmad)             │ │
│ │ ┌─────────────────────────────────────────┐       │ │
│ │ │ 🟡 Kulit: Perlu Perhatian               │       │ │
│ │ │ "Kulit kering di area punggung"          │       │ │
│ │ │ 💡 Rekomendasi: Shampoo medicated        │       │ │
│ │ └─────────────────────────────────────────┘       │ │
│ │ ┌─────────────────────────────────────────┐       │ │
│ │ │ 🟢 Kuku: Normal                         │       │ │
│ │ │ "Sudah dipotong, kondisi baik"           │       │ │
│ │ └─────────────────────────────────────────┘       │ │
│ ├───────────────────────────────────────────────────┤ │
│ │ 25 May 2026 — Mandi Basic (Siti)                  │ │
│ │ ┌─────────────────────────────────────────┐       │ │
│ │ │ 🟢 Overall: Normal                      │       │ │
│ │ │ "Kondisi sehat, bulu bersih"             │       │ │
│ │ └─────────────────────────────────────────┘       │ │
│ └───────────────────────────────────────────────────┘ │
└────────────────────────────────────��────────────────┘
```

### UI: Add Grooming Note (setelah appointment selesai)

```
┌──────────────────────────────────────┐
│ Catatan Grooming — Max                │
├──────────────────────────────────────┤
│ Area kondisi: [v Kulit         ]     │
│ Severity:                            │
│  (●) Normal                          │
│  ( ) Perlu Perhatian                 │
│  ( ) Masalah                         │
│                                      │
│ Catatan: *                           │
│ [Kulit kering di area punggung,    ] │
│ [ada kemerahan ringan              ] │
│                                      │
│ Rekomendasi:                         │
│ [Gunakan shampoo medicated,        ] │
│ [kontrol ulang 2 minggu            ] │
│                                      │
│ [+ Tambah area lain]                 │
│                                      │
│        [Batal]  [Simpan ✓]          │
└──────────────────────────────────────┘
```

---

## Business Rules

1. **1 customer : many pets** — Tidak ada limit.
2. **Pet dipilih saat buat appointment** — Wajib.
3. **Grooming notes bisa multiple per visit** — Satu appointment bisa punya notes untuk skin, coat, nails, dll.
4. **Groomer dan owner bisa buat notes** — Cashier tidak.
5. **Notes tidak bisa di-edit/delete** — Append-only untuk integritas history.
6. **Severity color coding:** normal = hijau, perlu_perhatian = kuning, masalah = merah.
7. **Latest grooming note severity** tampil di pet card (quick glance).

---

## Testing Checklist

- [ ] Create pet → success
- [ ] Create pet dengan minimal data (name + species only) → success
- [ ] List pets by customer → correct
- [ ] Update pet → success
- [ ] Delete pet (soft) → tidak muncul di list
- [ ] Create grooming note → success
- [ ] Create grooming note linked to appointment → success
- [ ] List grooming notes by pet → sorted by date desc
- [ ] List grooming notes by appointment → correct
- [ ] Multiple notes per appointment → allowed
- [ ] Groomer can create note → success
- [ ] Cashier cannot create note → 403

---

## Seed Data

```sql
INSERT INTO pets (id, tenant_id, customer_id, name, species, breed, birth_date, weight_kg, gender) VALUES
  ('pet-001', 'tenant-1', 'cust-001', 'Max', 'dog', 'Golden Retriever', '2023-03-15', 28.5, 'male'),
  ('pet-002', 'tenant-1', 'cust-001', 'Mimi', 'cat', 'Persia', '2024-01-10', 4.0, 'female'),
  ('pet-003', 'tenant-1', 'cust-002', 'Buddy', 'dog', 'Pomeranian', '2022-07-20', 3.5, 'male');
```
