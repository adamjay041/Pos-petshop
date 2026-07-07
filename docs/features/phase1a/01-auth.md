# Module: Auth & Users (M1)

> **Phase:** 1A — Foundation  
> **Priority:** #1 (harus pertama, semua modul bergantung pada ini)  
> **Go Package:** `internal/auth`  
> **Nuxt Pages:** `/login`, `/settings/users`  
> **Terhubung dengan:** SEMUA modul (setiap request butuh auth)

---

## Tujuan / Kegunaan

Modul ini menyediakan:
1. Autentikasi user (login/logout) via JWT
2. Otorisasi berdasarkan role (owner/cashier/groomer)
3. Manajemen user oleh owner (CRUD)
4. Middleware yang inject `tenant_id` dan `user_id` ke context untuk semua modul lain

Tanpa modul ini, tidak ada modul lain yang bisa berfungsi karena semua endpoint memerlukan JWT token yang berisi tenant_id.

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Sales/POS | Butuh `cashier_id` dari JWT, role check (cashier/owner) |
| Inventory | Role check: hanya owner yang bisa CRUD produk |
| Customer | Semua role bisa akses |
| Appointment | Groomer hanya lihat miliknya, owner lihat semua |
| Analytics | Hanya owner |
| Promo | Hanya owner |
| Retur | Owner untuk approval |
| Membership | Hanya owner manage types |
| Purchase | Hanya owner |

---

## Database Schema

### Table: `users`

```sql
CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  email       VARCHAR(255) NOT NULL,
  password    VARCHAR(255) NOT NULL,  -- bcrypt hash, cost 12
  role        VARCHAR(50) NOT NULL,   -- 'owner' | 'cashier' | 'groomer'
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, email)
);

CREATE INDEX idx_users_tenant ON users(tenant_id) WHERE is_active = true;
```

### Table: `refresh_tokens`

```sql
CREATE TABLE refresh_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  user_id     UUID NOT NULL REFERENCES users(id),
  token       VARCHAR(500) NOT NULL UNIQUE,
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token ON refresh_tokens(token);
```

### Table: `tenants` (sudah ada, reference saja)

```sql
CREATE TABLE tenants (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name       VARCHAR(255) NOT NULL,
  slug       VARCHAR(100) NOT NULL UNIQUE,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## API Endpoints

### Public (tanpa auth)

```
POST /api/v1/auth/login
POST /api/v1/auth/refresh
```

### Protected (butuh auth)

```
POST /api/v1/auth/logout
GET  /api/v1/auth/me
GET  /api/v1/users              (owner only)
POST /api/v1/users              (owner only)
GET  /api/v1/users/:id          (owner only)
PUT  /api/v1/users/:id          (owner only)
PATCH /api/v1/users/:id/status  (owner only)
```

---

## Detail API Request/Response

### POST /api/v1/auth/login

**Request:**
```json
{
  "email": "cashier@petshot.id",
  "password": "password123"
}
```

**Success Response (200):**
```json
{
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "eyJhbGciOi...",
    "user": {
      "id": "uuid",
      "name": "Siti Kasir",
      "email": "cashier@petshot.id",
      "role": "cashier"
    }
  }
}
```

**Error Response (401):**
```json
{
  "error": "Email atau password salah",
  "code": "INVALID_CREDENTIALS"
}
```

**Backend Logic:**
1. Find user by email + tenant_id (dari login form atau subdomain)
   - Pilot phase: tenant_id di-hardcode atau dari env karena single tenant
2. Compare password hash (bcrypt)
3. Check `is_active = true`
4. Generate access token (JWT, expire 15 menit):
   ```json
   {
     "sub": "user_id",
     "tenant_id": "uuid",
     "role": "cashier",
     "exp": 1234567890
   }
   ```
5. Generate refresh token (JWT, expire 7 hari)
6. Store refresh token di DB (table refresh_tokens)
7. Return tokens + user info

### POST /api/v1/auth/refresh

**Request:**
```json
{
  "refresh_token": "eyJhbGciOi..."
}
```

**Success Response (200):**
```json
{
  "data": {
    "access_token": "eyJhbGciOi..."
  }
}
```

**Backend Logic:**
1. Validate refresh token (JWT signature + expiry)
2. Check token exists di DB (belum di-revoke)
3. Check user masih `is_active = true`
4. Generate new access token
5. Return new access token (refresh token TIDAK di-rotate)

### POST /api/v1/auth/logout

**Request:**
```json
{
  "refresh_token": "eyJhbGciOi..."
}
```

**Response:** 204 No Content

**Backend Logic:**
1. Delete refresh token dari DB
2. Access token akan expire sendiri (15m)

### GET /api/v1/auth/me

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Siti Kasir",
    "email": "cashier@petshot.id",
    "role": "cashier",
    "tenant_id": "uuid"
  }
}
```

### POST /api/v1/users (Owner Only)

**Request:**
```json
{
  "name": "Ahmad Groomer",
  "email": "ahmad@petshot.id",
  "password": "initial_password",
  "role": "groomer"
}
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Ahmad Groomer",
    "email": "ahmad@petshot.id",
    "role": "groomer",
    "is_active": true,
    "created_at": "2026-06-08T10:00:00+07:00"
  }
}
```

**Validation:**
- name: required, max 255
- email: required, valid email, unique per tenant
- password: required, min 8 chars
- role: required, must be 'cashier' or 'groomer' (tidak bisa buat owner baru)

### PATCH /api/v1/users/:id/status (Owner Only)

**Request:**
```json
{
  "is_active": false
}
```

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "is_active": false
  }
}
```

**Backend Logic:**
- Set `is_active = false` → user tidak bisa login
- TIDAK hard delete (data referensi tetap ada: sale.cashier_id, appointment.groomer_id)
- Jika deactivate diri sendiri → tolak (403)

---

## Middleware

### AuthMiddleware

Dijalankan di SEMUA endpoint kecuali `/api/v1/auth/login` dan `/api/v1/auth/refresh`.

```go
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Extract token dari header "Authorization: Bearer <token>"
        // 2. Validate JWT signature + expiry
        // 3. Extract claims: sub (user_id), tenant_id, role
        // 4. Inject ke context:
        //    ctx = context.WithValue(ctx, domain.TenantIDKey, tenantID)
        //    ctx = context.WithValue(ctx, domain.UserIDKey, userID)
        //    ctx = context.WithValue(ctx, domain.UserRoleKey, role)
        // 5. c.Request = c.Request.WithContext(ctx)
        // 6. c.Next()
        //
        // Jika invalid: return 401 { "error": "...", "code": "UNAUTHENTICATED" }
    }
}
```

### RoleMiddleware

```go
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        role := c.Request.Context().Value(domain.UserRoleKey).(string)
        for _, allowed := range allowedRoles {
            if role == allowed {
                c.Next()
                return
            }
        }
        c.JSON(403, gin.H{"error": "Akses ditolak", "code": "FORBIDDEN"})
        c.Abort()
    }
}
```

---

## Go File Structure

```
backend/internal/auth/
├── domain.go          # Entity: User, TokenPair, RefreshToken
├── repository.go      # Interface: UserRepository, TokenRepository
├── usecase.go         # AuthUsecase: Login, Refresh, Logout, CreateUser, etc.
├── handler.go         # Gin handlers: AuthHandler, UserHandler
├── repo_impl.go       # pgx implementation of repositories
└── middleware.go      # AuthMiddleware, RoleMiddleware
```

### domain.go

```go
package auth

import (
    "context"
    "time"
    "github.com/google/uuid"
)

type User struct {
    ID        uuid.UUID
    TenantID  uuid.UUID
    Name      string
    Email     string
    Password  string // bcrypt hash
    Role      string // "owner" | "cashier" | "groomer"
    IsActive  bool
    CreatedAt time.Time
    UpdatedAt time.Time
}

type TokenPair struct {
    AccessToken  string
    RefreshToken string
}

type RefreshToken struct {
    ID        uuid.UUID
    TenantID  uuid.UUID
    UserID    uuid.UUID
    Token     string
    ExpiresAt time.Time
    CreatedAt time.Time
}

type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*User, error)
    FindByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*User, error)
    List(ctx context.Context, tenantID uuid.UUID) ([]User, error)
    Update(ctx context.Context, user *User) error
    UpdateStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, isActive bool) error
}

type TokenRepository interface {
    Create(ctx context.Context, token *RefreshToken) error
    FindByToken(ctx context.Context, token string) (*RefreshToken, error)
    DeleteByToken(ctx context.Context, token string) error
    DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}
```

### usecase.go

```go
package auth

import (
    "context"
    "fmt"
    "time"
    "golang.org/x/crypto/bcrypt"
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

type AuthUsecase struct {
    userRepo     UserRepository
    tokenRepo    TokenRepository
    jwtSecret    string
    refreshSecret string
}

// Methods:
// - Login(ctx, tenantID, email, password) (*TokenPair, *User, error)
// - Refresh(ctx, refreshToken string) (string, error)  // returns new access token
// - Logout(ctx, refreshToken string) error
// - CreateUser(ctx, user *User) error
// - GetUser(ctx, tenantID, userID) (*User, error)
// - ListUsers(ctx, tenantID) ([]User, error)
// - UpdateUser(ctx, user *User) error
// - UpdateUserStatus(ctx, tenantID, userID, isActive) error
```

---

## Frontend (Nuxt 3)

### Pages

| Page | File | Role |
|------|------|------|
| Login | `pages/login.vue` | Public |
| User Management | `pages/settings/users.vue` | Owner only |

### Stores

**`stores/auth.ts`**

```ts
export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const isLoggedIn = computed(() => !!user.value)
  const isOwner = computed(() => user.value?.role === 'owner')
  const isCashier = computed(() => user.value?.role === 'cashier')
  const isGroomer = computed(() => user.value?.role === 'groomer')

  async function login(email: string, password: string) {
    const { data } = await useApi('/auth/login', {
      method: 'POST',
      body: { email, password }
    })
    // Set cookies: access_token, refresh_token
    // Set user state
    // Navigate to appropriate page based on role
  }

  async function logout() {
    await useApi('/auth/logout', { method: 'POST', body: { refresh_token } })
    // Clear cookies
    // Clear user state
    // Navigate to /login
  }

  async function fetchMe() {
    const { data } = await useApi('/auth/me')
    user.value = data.value
  }

  return { user, isLoggedIn, isOwner, isCashier, isGroomer, login, logout, fetchMe }
})
```

### Middleware (Nuxt)

**`middleware/auth.ts`** — redirect ke /login jika belum login

```ts
export default defineNuxtRouteMiddleware((to) => {
  const auth = useAuthStore()
  if (!auth.isLoggedIn && to.path !== '/login') {
    return navigateTo('/login')
  }
})
```

**`middleware/role.ts`** — check role per page

```ts
export default defineNuxtRouteMiddleware((to) => {
  const auth = useAuthStore()
  const requiredRole = to.meta.role as string | string[]
  // Check if user.role is in requiredRole
  // If not: redirect to /kasir (cashier) or /appointments (groomer)
})
```

### Composables

**`composables/useApi.ts`** — centralized API caller

```ts
export const useApi = <T>(url: string, options?: any) => {
  const accessToken = useCookie('access_token')
  
  return useFetch<T>(url, {
    baseURL: '/api/v1',
    headers: {
      Authorization: `Bearer ${accessToken.value}`
    },
    onResponseError({ response }) {
      if (response.status === 401) {
        // Try refresh token
        // If refresh fails: redirect to /login
      }
    },
    ...options,
  })
}
```

---

## UI Design

### Login Page (`/login`)

```
┌─────────────────────────────────────────┐
│          (center of screen)              │
│                                          │
│        🐾 Petshot POS                    │
│                                          │
│   ┌─────────────────────────────────┐   │
│   │ Email                            │   │
│   │ [cashier@petshot.id           ] │   │
│   └─────────────────────────────────┘   │
│   ┌─────────────────────────────────┐   │
│   │ Password                         │   │
│   │ [••••••••••                   ] │   │
│   └─────────────────────────────────┘   │
│                                          │
│   [        Masuk (primary btn)       ]   │
│                                          │
│   Error message tampil di sini (merah)   │
└─────────────────────────────────────────┘

Background: bg-surface-50
Card: bg-surface-100, rounded-xl, shadow-lg, max-w-md mx-auto
Button: bg-primary-500, full width
```

### User Management Page (`/settings/users`)

```
┌─────────────────────────────────────────────────────┐
│ Sidebar │ Manajemen User                [+ Tambah]  │
│         │                                            │
│         │ ┌────────────────────────────────────────┐ │
│         │ │ Name          │ Email       │ Role │ ⚡ │ │
│         │ ├────────────────────────────────────────┤ │
│         │ │ Siti Kasir    │ siti@...    │ 🟢 cashier │ │
│         │ │ Ahmad Groomer │ ahmad@...   │ 🟢 groomer │ │
│         │ │ Budi (inactive)│ budi@...   │ 🔴 cashier │ │
│         │ └────────────────────────────────────────┘ │
│         │                                            │
│         │ Modal: Tambah/Edit User                    │
│         │ ┌──────────────────────────┐              │
│         │ │ Nama: [_______________]  │              │
│         │ │ Email: [_______________] │              │
│         │ │ Password: [___________]  │              │
│         │ │ Role: [v Cashier      ]  │              │
│         │ │ [Simpan]  [Batal]        │              │
│         │ └──────────────────────────┘              │
└─────────────────────────────────────────────────────┘
```

---

## Validation Rules

| Field | Rules |
|-------|-------|
| email | required, valid email format, unique per tenant |
| password | required, min 8 chars (login), min 8 chars (create user) |
| name | required, max 255 chars |
| role | required, enum: 'cashier' \| 'groomer' (create), 'owner' \| 'cashier' \| 'groomer' (existing) |

---

## Error Codes

| Code | HTTP | Kapan |
|------|------|-------|
| INVALID_CREDENTIALS | 401 | Email/password salah |
| UNAUTHENTICATED | 401 | Token expired/invalid |
| FORBIDDEN | 403 | Role tidak punya akses |
| USER_INACTIVE | 401 | User sudah di-deactivate |
| EMAIL_DUPLICATE | 409 | Email sudah dipakai di tenant ini |
| VALIDATION_ERROR | 400 | Input tidak valid |

---

## Testing Checklist

- [ ] Login success → dapat access + refresh token
- [ ] Login dengan password salah → 401
- [ ] Login user inactive → 401
- [ ] Access protected endpoint tanpa token → 401
- [ ] Access protected endpoint dengan expired token → 401
- [ ] Refresh token → dapat access token baru
- [ ] Refresh dengan token yang sudah di-revoke → 401
- [ ] Logout → refresh token dihapus dari DB
- [ ] Owner create user → success
- [ ] Cashier create user → 403
- [ ] Owner deactivate user → user tidak bisa login
- [ ] Owner deactivate diri sendiri → 403
- [ ] Create user dengan email duplicate → 409

---

## Seed Data (Development)

```sql
-- Tenant
INSERT INTO tenants (id, name, slug) VALUES
  ('11111111-1111-1111-1111-111111111111', 'Petshot Soreang', 'petshot-soreang');

-- Owner user (password: "owner123")
INSERT INTO users (id, tenant_id, name, email, password, role) VALUES
  ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111',
   'Pemilik Petshot', 'owner@petshot.id',
   '$2a$12$...hashed...', 'owner');

-- Cashier (password: "cashier123")
INSERT INTO users (id, tenant_id, name, email, password, role) VALUES
  ('33333333-3333-3333-3333-333333333333', '11111111-1111-1111-1111-111111111111',
   'Kasir Siti', 'kasir@petshot.id',
   '$2a$12$...hashed...', 'cashier');
```
