# Module: Appointment / Grooming Scheduling (M6)

> **Phase:** 1C — Services & Scheduling  
> **Priority:** #11 (depends on: Pet, Services, Membership)  
> **Go Package:** `internal/appointment`  
> **Nuxt Pages:** `/appointments`, `/appointments/[id]`  
> **Terhubung dengan:** Pet (M5), Services (F11), Membership (F12), Customer (M4), Notification

---

## Tujuan / Kegunaan

Scheduling grooming appointment:
1. Buat appointment: customer → pet → service/package → groomer → waktu
2. Calendar view (harian/mingguan)
3. Status flow: pending → confirmed → in_progress → done / cancelled
4. Groomer melihat hanya appointment miliknya
5. Notifikasi WhatsApp: konfirmasi + reminder H-1
6. Integrasi membership (kuota berkurang saat done)
7. Prompt grooming notes saat selesai

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Customer (M4) | appointments.customer_id |
| Pet (M5) | appointments.pet_id |
| Services (F11) | appointments.service_id / package_id |
| Membership (F12) | appointments.membership_id (optional) |
| Pet Grooming Notes | Notes dibuat setelah appointment done |
| Notification | WA konfirmasi + reminder |
| Analytics (M8) | Appointments today, revenue dari services |

---

## Database Schema

### Table: `appointments`

```sql
CREATE TABLE appointments (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         UUID NOT NULL REFERENCES tenants(id),
  customer_id       UUID NOT NULL REFERENCES customers(id),
  pet_id            UUID NOT NULL REFERENCES pets(id),
  service_id        UUID REFERENCES services(id),             -- individual service
  package_id        UUID REFERENCES service_packages(id),     -- OR package
  membership_id     UUID REFERENCES customer_memberships(id), -- if using membership
  groomer_id        UUID REFERENCES users(id),                -- assigned groomer (nullable = any)
  scheduled_at      TIMESTAMPTZ NOT NULL,
  duration_minutes  INTEGER NOT NULL DEFAULT 60,
  status            VARCHAR(50) NOT NULL DEFAULT 'pending',
                    -- 'pending' | 'confirmed' | 'in_progress' | 'done' | 'cancelled'
  price_snapshot    BIGINT NOT NULL,    -- harga saat booking (0 jika membership)
  notes             TEXT,               -- catatan dari customer/staff saat booking
  cancel_reason     TEXT,               -- alasan cancel (jika cancelled)
  cancelled_by      UUID REFERENCES users(id),
  created_by        UUID NOT NULL REFERENCES users(id),
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  -- Constraint: harus isi service_id ATAU package_id
  CONSTRAINT chk_appointment_service CHECK (
    (service_id IS NOT NULL AND package_id IS NULL) OR
    (service_id IS NULL AND package_id IS NOT NULL)
  )
);

CREATE INDEX idx_appointments_tenant ON appointments(tenant_id, scheduled_at);
CREATE INDEX idx_appointments_groomer ON appointments(groomer_id, scheduled_at) WHERE groomer_id IS NOT NULL;
CREATE INDEX idx_appointments_customer ON appointments(customer_id);
CREATE INDEX idx_appointments_status ON appointments(tenant_id, status, scheduled_at);
```

---

## Status Flow

```
                ┌─── cancelled (dari status manapun)
                │
pending ──→ confirmed ──→ in_progress ──→ done
   │                                        │
   └──── cancelled                          └── prompt grooming notes
                                            └── membership session -1 (jika pakai)
```

| Transition | Siapa yang boleh | Side effects |
|------------|------------------|-------------|
| → pending | cashier, owner | WA konfirmasi (jika consent) |
| → confirmed | cashier, owner | - |
| → in_progress | groomer (own), owner | - |
| → done | groomer (own), owner | Membership session -1, prompt grooming notes |
| → cancelled | cashier, owner, groomer (own) | Membership session NOT consumed |

---

## API Endpoints

```
GET    /api/v1/appointments                     # list + filter
POST   /api/v1/appointments                     # create
GET    /api/v1/appointments/:id                 # detail
PUT    /api/v1/appointments/:id                 # update (reschedule)
PATCH  /api/v1/appointments/:id/status          # change status
DELETE /api/v1/appointments/:id                 # soft cancel
```

---

## Detail API Request/Response

### POST /api/v1/appointments

**Request:**
```json
{
  "customer_id": "uuid",
  "pet_id": "uuid",
  "service_id": null,
  "package_id": "pkg-001",
  "membership_id": "uuid-or-null",
  "groomer_id": "uuid-or-null",
  "scheduled_at": "2026-06-15T10:00:00+07:00",
  "notes": "Pet takut air, perlu gentle handling"
}
```

**Backend Logic:**
```
1. VALIDATE:
   - customer_id exists, active
   - pet_id exists, belongs to customer
   - service_id OR package_id exists, active
   - groomer_id (jika diisi) exists, role = 'groomer', active
   - scheduled_at > NOW() (tidak bisa booking di masa lalu)
   - Jika membership_id:
     a. Membership exists, status = 'active'
     b. Membership.remaining_sessions > 0
     c. Membership.expires_at > NOW()
     d. Membership matches service/package
     
2. CALCULATE:
   - Jika membership_id: price_snapshot = 0
   - Jika service_id: price_snapshot = service.price
   - Jika package_id: price_snapshot = package.price
   - duration_minutes = service.duration_minutes atau package.duration_minutes

3. INSERT appointment

4. NOTIFICATION (jika customer.notif_consent = true):
   - Insert notification_outbox:
     template: 'appointment_confirmation'
     payload: { customer_name, pet_name, service_name, date, time }
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "customer": { "id": "uuid", "name": "Budi Santoso" },
    "pet": { "id": "uuid", "name": "Max", "species": "dog", "breed": "Golden Retriever" },
    "service": null,
    "package": { "id": "uuid", "name": "Grooming Lengkap" },
    "membership": { "id": "uuid", "name": "Paket 10x", "remaining_after": 6 },
    "groomer": { "id": "uuid", "name": "Ahmad Groomer" },
    "scheduled_at": "2026-06-15T10:00:00+07:00",
    "duration_minutes": 90,
    "price_snapshot": 0,
    "status": "pending",
    "notes": "Pet takut air, perlu gentle handling"
  }
}
```

### GET /api/v1/appointments

**Query Params:**
```
?date=2026-06-15           # filter by date
&from=2026-06-01&to=2026-06-30  # atau by range
&status=pending,confirmed   # filter by status (comma separated)
&groomer_id=uuid            # filter by groomer
&page=1&per_page=50
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "customer_name": "Budi Santoso",
      "pet_name": "Max",
      "pet_species": "dog",
      "service_name": "Grooming Lengkap",
      "groomer_name": "Ahmad",
      "scheduled_at": "2026-06-15T10:00:00+07:00",
      "duration_minutes": 90,
      "end_time": "2026-06-15T11:30:00+07:00",
      "price_snapshot": 0,
      "is_membership": true,
      "status": "pending"
    }
  ],
  "meta": { "total": 12, "page": 1, "per_page": 50 }
}
```

### PATCH /api/v1/appointments/:id/status

**Request:**
```json
{
  "status": "done"
}
```

**atau untuk cancel:**
```json
{
  "status": "cancelled",
  "cancel_reason": "Customer tidak bisa datang"
}
```

**Backend Logic (status → done):**
```
1. Validate: current status allows transition to 'done'
2. Update appointment status = 'done'
3. Jika appointment.membership_id IS NOT NULL:
   - customer_memberships.remaining_sessions -= 1
   - Jika remaining_sessions = 0 → status = 'completed'
4. Return appointment + flag: needs_grooming_notes = true
```

---

## WhatsApp Notifications

### Appointment Confirmation (saat create)

```
Template: appointment_confirmation

Halo {customer_name}! 🐾

Appointment grooming untuk {pet_name} sudah terjadwal:
📅 {date}
⏰ {time}
✂️ {service_name}
👨‍🔧 Groomer: {groomer_name}

Terima kasih telah memilih Petshot! 🐕
```

### Appointment Reminder (H-1)

```
Template: appointment_reminder

Halo {customer_name}! 🐾

Reminder: appointment grooming untuk {pet_name} besok:
📅 {date}
⏰ {time}
✂️ {service_name}

Sampai jumpa di Petshot! 🐕
```

### Reminder Worker Logic

```
Background worker (setiap 30 menit):
  Query: SELECT a.* FROM appointments a
    JOIN customers c ON a.customer_id = c.id
    WHERE a.scheduled_at BETWEEN NOW() + INTERVAL '23 hours' AND NOW() + INTERVAL '25 hours'
      AND a.status IN ('pending', 'confirmed')
      AND c.notif_consent = true
      AND NOT EXISTS (
        SELECT 1 FROM notification_outbox n
        WHERE n.tenant_id = a.tenant_id
          AND n.template = 'appointment_reminder'
          AND n.payload->>'appointment_id' = a.id::text
      )
  → Insert notification_outbox per appointment
```

---

## Go File Structure

```
backend/internal/appointment/
├── domain.go          # Entity: Appointment
├── repository.go      # Interface: AppointmentRepository
├── usecase.go         # AppointmentUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

---

## Frontend (Nuxt 3)

### UI: Calendar View (`/appointments`)

```
┌────────────────────────────────────────────────────────────────────┐
│ Sidebar │ Appointment                    [Hari] [Minggu] [+ Buat] │
│         │                                                          │
│         │ ◀ Minggu 8-14 Juni 2026 ▶                                │
│         │                                                          │
│         │ ┌──────┬──────┬──────┬──────┬──────┬──────┬──────┐     │
│         │ │ Sen  │ Sel  │ Rab  │ Kam  │ Jum  │ Sab  │ Ming │     │
│         │ │ 8    │ 9    │ 10   │ 11   │ 12   │ 13   │ 14   │     │
│         │ ├──────┼──────┼──────┼──────┼──────┼──────┼──────┤     │
│         │ │09:00 │      │      │09:00 │      │08:00 │      │     │
│         │ │🐕 Max│      │      │🐈Mimi│      │🐕Buddy│     │     │
│         │ │Groom │      │      │Mandi │      │Groom │      │     │
│         │ │Ahmad │      │      │Siti  │      │Ahmad │      │     │
│         │ │🟡pend│      │      │🟢conf│      │🔵prog│      │     │
│         │ ├──────┤      │      ├──────┤      ├──────┤      │     │
│         │ │10:30 │      │      │      │      │09:30 │      │     │
│         │ │🐈Mimi│      │      │      │      │🐈Luna│      │     │
│         │ │Kuku  │      │      │      │      │Mandi │      │     │
│         │ │Siti  │      │      │      │      │Siti  │      │     │
│         │ │✅done│      │      │      │      │🟡pend│      │     │
│         │ └──────┴──────┴──────┴──────┴──────┴──────┴──────┘     │
└────────────────────────────────────────────────────────────────────┘

Status colors:
🟡 pending = bg-yellow-100
🟢 confirmed = bg-green-100
🔵 in_progress = bg-blue-100
✅ done = bg-sage-100
❌ cancelled = bg-red-100 (strikethrough)
```

### UI: Create Appointment (Multi-step modal)

```
Step 1: Customer
┌─────────────────────────────────┐
│ [🔍 Cari customer...          ] │
│ → Budi Santoso (08123456789)    │
└─────────────────────────────────┘

Step 2: Pet
┌─────────────────────────────────┐
│ Pilih pet:                       │
│ (●) 🐕 Max — Golden Retriever   │
│ ( ) 🐈 Mimi — Persia            │
│ ⚠️ Last note: "Kulit kering"     │
└─────────────────────────────────┘

Step 3: Service
┌─────────────────────────────────────────┐
│ [Packages] [Services]                    │
│                                          │
│ 🎫 Membership tersedia:                 │
│ [✓] Pakai "10x Grooming" (sisa 7)      │
│     Harga: Rp 0                          │
│                                          │
│ Package: Grooming Lengkap                │
│ 90 min • Mandi + Kuku + Ear             │
└─────────────────────────────────────────┘

Step 4: Groomer & Waktu
┌─────────────────────────────────────────┐
│ Groomer: [v Ahmad Groomer]              │
│                                          │
│ Tanggal: [📅 15 Juni 2026]             │
│ Waktu:   [⏰ 10:00]                    │
│                                          │
│ Catatan:                                 │
│ [Pet takut air, gentle handling        ] │
│                                          │
│        [Batal]  [Buat Appointment ✓]    │
└─────────────────────────────────────────┘
```

### UI: Groomer View

```
Groomer login → /appointments filtered by groomer_id = self

┌─────────────────────────────────────────────┐
│ Appointment Saya — Hari Ini                  │
├─────────────────────────────────────────────┤
│ 09:00 — 🐕 Max (Budi Santoso)              │
│ Grooming Lengkap • 90 min                    │
│ ⚠️ "Kulit kering punggung" (note terakhir)  │
│ Status: 🟡 Pending                           │
│ [Konfirmasi] [Mulai] [Cancel]               │
├─────────────────────────────────────────────┤
│ 11:00 — 🐈 Luna (Andi Pratama)             │
│ Mandi Basic • 45 min                         │
│ Status: 🟢 Confirmed                        │
│ [Mulai] [Cancel]                            │
└─────────────────────────────────────────────┘
```

### UI: Appointment Done → Grooming Notes Prompt

```
Saat groomer klik "Selesai" pada appointment:

┌──────────────────────────────────────┐
│ ✅ Appointment Selesai!               │
│                                      │
│ Isi catatan grooming untuk Max?      │
│                                      │
│ [Ya, isi catatan]  [Nanti saja]     │
└──────────────────────────────────────┘

Jika "Ya": redirect ke form grooming notes (lihat 08-pet.md)
```

---

## Business Rules

1. **Booking di masa lalu** → Tidak boleh.
2. **Double booking groomer** → Warning (bukan block) jika groomer sudah punya appointment di waktu yang overlap.
3. **Groomer lihat miliknya saja** — Kecuali groomer_id = null (unassigned), owner lihat semua.
4. **Price snapshot saat booking** — Jika harga service berubah setelah booking, appointment lama tetap pakai harga lama.
5. **Membership session berkurang HANYA saat done** — Cancel/reschedule tidak mengurangi.
6. **WhatsApp hanya jika consent** — Cek customer.notif_consent sebelum insert outbox.

---

## Testing Checklist

- [ ] Create appointment dengan service → success
- [ ] Create appointment dengan package → success
- [ ] Create appointment dengan membership → price = 0
- [ ] Create appointment di masa lalu → error
- [ ] Status: pending → confirmed → in_progress → done → OK
- [ ] Status: done → prompt grooming notes
- [ ] Appointment done + membership → remaining_sessions -1
- [ ] Appointment cancelled + membership → sessions unchanged
- [ ] Groomer only sees own appointments
- [ ] Owner sees all appointments
- [ ] Calendar view: correct day/time slot
- [ ] WA confirmation sent (jika consent)
- [ ] WA reminder H-1 sent (jika consent)
- [ ] Double booking warning shown
- [ ] Filter by date/status/groomer works
