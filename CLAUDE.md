# Petshot POS

Custom POS system for Petshot pet shop (Soreang, Bandung). Built as a pilot project
with SaaS multi-tenant architecture baked in from day one. Solo developer.

## Stack

- **Frontend:** Next.js 14 (App Router) + TypeScript + Tailwind CSS
  (keputusan 2026-07-06: ganti dari rencana awal Nuxt 3 — referensi Nuxt/Pinia di docs lama dibaca sebagai padanan Next.js)
- **Backend:** Go 1.22+ + Gin + Clean Architecture
- **Database:** PostgreSQL (pgx driver, no ORM)
- **Auth:** JWT (access token 15m, refresh token 7d)
- **Notifications:** WhatsApp via NotificationSender interface (provider-agnostic)

## Repo Structure

```
petshot-pos/
├── backend/
│   ├── cmd/api/          # main.go — entrypoint
│   ├── internal/
│   │   ├── domain/       # entities + repository interfaces (no external deps)
│   │   ├── usecase/      # business logic (depends only on domain)
│   │   ├── repository/   # DB implementations of domain interfaces
│   │   ├── delivery/
│   │   │   ├── http/     # Gin handlers + middleware + router
│   │   │   └── dto/      # request/response structs (JSON binding)
│   │   └── infrastructure/
│   │       ├── db/       # postgres connection, migrations
│   │       └── notif/    # WhatsApp adapter implementations
│   └── config/           # env-based config struct
├── frontend/
│   ├── app/              # Next.js App Router pages
│   ├── components/
│   └── lib/              # api client, types, formatters
├── docker-compose.yml    # db + backend + frontend
├── migrations/           # .sql files, numbered: 001_init.sql
└── docs/                 # architecture, API spec, module plans
```

## Dev Commands

```bash
# Backend
cd backend
go run cmd/api/main.go          # run dev server
go test ./...                   # run all tests
go build -o bin/api cmd/api/    # build binary

# Frontend
cd frontend
pnpm dev                        # dev server (port 3000)
pnpm build && pnpm preview      # production build

# Database
psql $DATABASE_URL -f migrations/001_init.sql   # apply migration manually
```

## Architecture Rules — NEVER BREAK

1. **Dependency direction:** `delivery → usecase → domain ← repository`
   - `domain/` has ZERO imports from Gin, pgx, or any external lib
   - `usecase/` only imports `domain/` interfaces — never calls DB directly
   - `repository/` implements domain interfaces — never imported by usecase directly

2. **Multi-tenancy:** Every DB table has `tenant_id UUID NOT NULL`.
   - ALL repository queries MUST filter by `tenant_id` — no exceptions
   - `tenant_id` is extracted from JWT claims in middleware, injected via `context.Context`
   - Helper: `tenantID := ctx.Value(domain.TenantIDKey).(uuid.UUID)`

3. **Money:** Store as `BIGINT` (integer rupiah). NEVER use float for currency.
   - Example: Rp 12.500 → `12500` in DB
   - Format for display only in frontend

4. **Sale pricing integrity:** `sale_items.unit_price` is a **snapshot** of price at time of sale.
   - Never JOIN to products table to get price for completed sales

5. **Notification delivery:** Use `NotificationSender` interface — never call WhatsApp HTTP directly from usecase.
   - Pattern: transactional outbox → background worker polls → calls adapter

## Code Conventions

```go
// Error wrapping — always add context
return fmt.Errorf("SaleUsecase.Create: %w", err)

// Repository interface lives in domain/
type SaleRepository interface {
    Create(ctx context.Context, sale *Sale) error
    FindByID(ctx context.Context, tenantID, saleID uuid.UUID) (*Sale, error)
}

// HTTP handler → usecase only (no business logic in handlers)
func (h *SaleHandler) Create(c *gin.Context) {
    var req dto.CreateSaleRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    result, err := h.saleUsecase.Create(c.Request.Context(), req.ToCommand())
    // ...
}
```

```ts
// Nuxt: one Pinia store per module
// stores/sale.ts — handles POS cart + transaction state
// Never call $fetch directly from components — always through stores/composables
```

## API Conventions

- Base path: `/api/v1`
- Auth header: `Authorization: Bearer <access_token>`
- Tenant resolved from JWT — never passed as URL param
- Error response: `{ "error": "human-readable message", "code": "MACHINE_CODE" }`
- Success list response: `{ "data": [...], "meta": { "total": n, "page": n, "per_page": n } }`

## Architecture Approach

**Opsi A: App First, SaaS Later.**
- Build POS sebagai standalone app (tenant_id tetap ada di DB untuk data isolation)
- SaaS platform (billing, tenant mgmt, auth gateway, app catalog) = project terpisah nanti
- Tujuan: platform bisa host multiple apps (POS, salon, klinik, dll)

## Phase 1 — Core + High Value (Pilot Petshot)

| Module | Go package | Nuxt pages |
|---|---|---|
| Auth | `internal/auth` | `/login` |
| Sales / POS | `internal/sale` | `/kasir`, `/sales` |
| Inventory | `internal/inventory` | `/inventory` |
| Customer | `internal/customer` | `/customers` |
| Pet | `internal/pet` | `/customers/[id]/pets` |
| Appointment | `internal/appointment` | `/appointments` |
| Loyalty | `internal/loyalty` | (embedded in customer) |
| Analytics | `internal/analytics` | `/dashboard` |
| Retur / Refund | `internal/retur` | `/sales/[id]/retur` |
| Promo & Diskon | `internal/promo` | `/promo` |
| Grooming Packages | `internal/service` | (embedded in appointment) |
| Membership | `internal/membership` | `/membership` |
| Kategori Produk | (in `internal/inventory`) | (embedded in inventory) |
| Pet Grooming Notes | (in `internal/pet`) | (embedded in pet/appointment) |

## Phase 2 — Nice-to-Have

| Module | Notes |
|---|---|
| Pet Hotel / Penitipan | Check-in/out, harga per malam, feeding schedule |
| Vaksinasi & Medical Record | Jadwal vaksin, history sakit, reminder |
| Barcode Scanner | Scan produk saat kasir |
| Multi-cabang | Stok terpisah per lokasi |
| Export Excel/PDF | Report untuk accounting |
| Customer Self-booking | Booking grooming via WA link |
| Integrasi Marketplace | Sync stok ke Shopee/Tokopedia |

## Excluded

- Payroll karyawan
- Foto pet
- E-commerce / online shop
- AI recommendation
- Multi-currency
- Franchise management

## Additional Phase 1 Modules

| Module | Go package | Nuxt pages |
|---|---|---|
| Supplier & Purchase (simple) | `internal/purchase` | `/purchases`, `/suppliers` |

Scope: catat barang masuk + harga beli + track utang supplier. NO PO flow.

## Key References

> Load these with `@` when working on the relevant area. Don't load all at once.

| File | Load ketika... |
|---|---|
| `@docs/architecture.md` | buat/review Go code, pattern baru, error handling |
| `@docs/db-schema.md` | buat migration, query, repository method |
| `@docs/modules.md` | tanya scope fitur, apakah sesuatu in/out of scope |
| `@docs/api-spec.md` | buat handler baru, cek endpoint yang ada |
| `@docs/design-system.md` | buat komponen Nuxt/Vue, styling Tailwind |
| `@docs/phase1-features.md` | overview flow semua fitur Phase 1 |
| `@docs/features/README.md` | index semua feature docs + build order + dependencies |
| `@docs/features/phase1a/01-auth.md` | Auth module detail (schema, API, flow, UI) |
| `@docs/features/phase1a/02-categories.md` | Categories module detail |
| `@docs/features/phase1a/03-inventory.md` | Inventory module detail |
| `@docs/features/phase1a/04-customer.md` | Customer module detail |
| `@docs/features/phase1b/05-loyalty.md` | Loyalty module detail |
| `@docs/features/phase1b/06-promo.md` | Promo & Diskon module detail |
| `@docs/features/phase1b/07-sales-pos.md` | Sales/POS module detail (main feature) |
| `@docs/features/phase1c/08-pet.md` | Pet + Grooming Notes detail |
| `@docs/features/phase1c/09-services-packages.md` | Services + Packages detail |
| `@docs/features/phase1c/10-membership.md` | Membership module detail |
| `@docs/features/phase1c/11-appointment.md` | Appointment module detail |
| `@docs/features/phase1d/12-retur.md` | Retur/Refund module detail |
| `@docs/features/phase1d/13-supplier-purchase.md` | Supplier & Purchase detail |
| `@docs/features/phase1d/14-consignment.md` | Consignment module detail |
| `@docs/features/phase1d/15-analytics.md` | Analytics/Dashboard detail |
| `@frontend/assets/css/tokens.css` | butuh CSS variable langsung |

## Environment Variables

```
DATABASE_URL=postgres://user:pass@localhost:5432/petshot
JWT_SECRET=
JWT_REFRESH_SECRET=
NOTIF_PROVIDER=fonnte          # or: wablas, qiscus, meta
NOTIF_API_KEY=
APP_ENV=development             # or: production
PORT=8080
```
