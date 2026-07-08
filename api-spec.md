# API Specification — Petshop POS

Base URL: `/api/v1`  
Auth: `Authorization: Bearer <access_token>` (semua endpoint kecuali `/auth/*`)  
Content-Type: `application/json`

---

## Response Format

### Success (single)
```json
{ "data": { ... } }
```

### Success (list)
```json
{
  "data": [ ... ],
  "meta": {
    "total": 100,
    "page": 1,
    "per_page": 20
  }
}
```

### Error
```json
{
  "error": "Pesan error yang bisa dibaca manusia",
  "code": "MACHINE_READABLE_CODE"
}
```

### HTTP Status Codes
| Code | Kapan |
|---|---|
| 200 | GET / PUT / PATCH berhasil |
| 201 | POST berhasil (resource dibuat) |
| 204 | DELETE berhasil |
| 400 | Bad request / validation error |
| 401 | Unauthenticated |
| 403 | Unauthorized (role tidak punya akses) |
| 404 | Resource tidak ditemukan |
| 409 | Conflict (duplicate, stale data) |
| 500 | Internal server error |

---

## Pagination

Query params untuk list endpoint:
```
?page=1&per_page=20&sort=created_at&order=desc
```

---

## Endpoints

### Auth

```
POST   /api/v1/auth/login           # { email, password } → { access_token, refresh_token, user }
POST   /api/v1/auth/refresh         # { refresh_token } → { access_token }
POST   /api/v1/auth/logout          # { refresh_token } → 204
GET    /api/v1/auth/me              # → { user }
```

### Users (owner only)

```
GET    /api/v1/users                # list users
POST   /api/v1/users                # create user { name, email, password, role }
GET    /api/v1/users/:id
PUT    /api/v1/users/:id            # update { name, email, role }
PATCH  /api/v1/users/:id/status     # { is_active: bool }
```

### Products

```
GET    /api/v1/products             # ?search=&category=&low_stock=true
POST   /api/v1/products             # owner only
GET    /api/v1/products/:id
PUT    /api/v1/products/:id         # owner only
DELETE /api/v1/products/:id         # owner only — soft delete
PATCH  /api/v1/products/:id/stock   # { quantity, type, notes } — manual adjustment
GET    /api/v1/products/:id/movements  # stock movement history
```

### Sales

```
GET    /api/v1/sales                # ?from=&to=&customer_id=&page=&per_page=
POST   /api/v1/sales                # create sale (kasir)
GET    /api/v1/sales/:id
POST   /api/v1/sales/:id/void       # owner only { reason }
```

Sale create request body:
```json
{
  "customer_id": "uuid|null",
  "items": [
    { "product_id": "uuid", "quantity": 2, "discount": 0 }
  ],
  "payment_method": "cash|qris|transfer|card",
  "payment_amount": 50000,
  "loyalty_points_redeemed": 0
}
```

### Customers

```
GET    /api/v1/customers            # ?search=
POST   /api/v1/customers
GET    /api/v1/customers/:id
PUT    /api/v1/customers/:id
DELETE /api/v1/customers/:id        # soft delete
PATCH  /api/v1/customers/:id/consent  # { notif_consent: bool }
GET    /api/v1/customers/:id/sales     # riwayat transaksi
GET    /api/v1/customers/:id/appointments
GET    /api/v1/customers/:id/loyalty   # { balance, transactions[] }
```

### Pets

```
GET    /api/v1/customers/:customer_id/pets
POST   /api/v1/customers/:customer_id/pets
GET    /api/v1/pets/:id
PUT    /api/v1/pets/:id
DELETE /api/v1/pets/:id             # soft delete
```

### Services (grooming catalog)

```
GET    /api/v1/services
POST   /api/v1/services             # owner only
GET    /api/v1/services/:id
PUT    /api/v1/services/:id         # owner only
DELETE /api/v1/services/:id         # owner only
```

### Appointments

```
GET    /api/v1/appointments         # ?date=&status=&groomer_id=
POST   /api/v1/appointments
GET    /api/v1/appointments/:id
PUT    /api/v1/appointments/:id
PATCH  /api/v1/appointments/:id/status  # { status }
DELETE /api/v1/appointments/:id     # soft cancel
```

Appointment create request body:
```json
{
  "customer_id": "uuid",
  "pet_id": "uuid",
  "service_id": "uuid",
  "groomer_id": "uuid|null",
  "scheduled_at": "2024-06-15T10:00:00+07:00",
  "notes": ""
}
```

### Loyalty

```
GET    /api/v1/loyalty/config               # { earn_rate, redeem_rate }
PUT    /api/v1/loyalty/config               # owner only
POST   /api/v1/customers/:id/loyalty/adjust # owner only { points, notes }
```

### Analytics

```
GET    /api/v1/analytics/dashboard          # revenue today/week/month, top products, alerts
GET    /api/v1/analytics/sales-report       # ?from=&to= → daily breakdown + totals
GET    /api/v1/analytics/top-products       # ?from=&to=&limit=10
```

---

## Middleware Stack (Gin)

```
Router
  └── CORS
  └── RequestLogger
  └── Recovery (panic handler)
  └── /api/v1/auth/* (no auth)
  └── /api/v1/* 
        └── AuthMiddleware (validate JWT, inject user + tenant_id to ctx)
        └── RoleMiddleware (per route group)
```

## Context Keys

```go
// domain/context.go
const (
  TenantIDKey  = contextKey("tenant_id")   // uuid.UUID
  UserIDKey    = contextKey("user_id")     // uuid.UUID
  UserRoleKey  = contextKey("user_role")   // string
)
```

Selalu ambil dari context, jangan dari query param atau body:
```go
tenantID := ctx.Value(domain.TenantIDKey).(uuid.UUID)
```
