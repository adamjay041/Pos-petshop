# Database Schema — Petshot POS

PostgreSQL. No ORM — raw SQL via `pgx`. Driver: `github.com/jackc/pgx/v5`.

## Rules (ALWAYS)

- Every table has `tenant_id UUID NOT NULL` — no exceptions
- Every table has `created_at`, `updated_at` TIMESTAMPTZ
- Money = `BIGINT` (integer rupiah). Example: Rp 12.500 → `12500`
- Soft delete via `deleted_at TIMESTAMPTZ NULL` (NULL = active)
- UUID primary keys (`gen_random_uuid()`)

---

## Tables

### tenants
```sql
CREATE TABLE tenants (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name       VARCHAR(255) NOT NULL,
  slug       VARCHAR(100) NOT NULL UNIQUE,  -- subdomain slug for SaaS later
  is_active  BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### users
```sql
CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  email       VARCHAR(255) NOT NULL,
  password    VARCHAR(255) NOT NULL,  -- bcrypt hash
  role        VARCHAR(50) NOT NULL,   -- 'owner' | 'cashier' | 'groomer'
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, email)
);
```

### products
```sql
CREATE TABLE products (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  sku         VARCHAR(100),
  category    VARCHAR(100),
  price       BIGINT NOT NULL,        -- rupiah integer
  cost_price  BIGINT NOT NULL DEFAULT 0,
  stock       INTEGER NOT NULL DEFAULT 0,
  min_stock   INTEGER NOT NULL DEFAULT 0,  -- low-stock alert threshold
  unit        VARCHAR(50) NOT NULL DEFAULT 'pcs',
  is_active   BOOLEAN NOT NULL DEFAULT true,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, sku)
);
```

### stock_movements
```sql
CREATE TABLE stock_movements (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  product_id  UUID NOT NULL REFERENCES products(id),
  type        VARCHAR(50) NOT NULL,  -- 'sale' | 'purchase' | 'adjustment' | 'return'
  quantity    INTEGER NOT NULL,       -- negative = out, positive = in
  notes       TEXT,
  reference_id UUID NULL,             -- sale_id or purchase_id
  created_by  UUID NOT NULL REFERENCES users(id),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### customers
```sql
CREATE TABLE customers (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  phone       VARCHAR(50),
  email       VARCHAR(255),
  address     TEXT,
  notif_consent BOOLEAN NOT NULL DEFAULT false,  -- UU PDP WhatsApp consent
  loyalty_points INTEGER NOT NULL DEFAULT 0,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### pets
```sql
CREATE TABLE pets (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  customer_id UUID NOT NULL REFERENCES customers(id),
  name        VARCHAR(255) NOT NULL,
  species     VARCHAR(100) NOT NULL,  -- 'dog' | 'cat' | 'rabbit' | etc
  breed       VARCHAR(100),
  birth_date  DATE,
  weight_kg   NUMERIC(5,2),
  notes       TEXT,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### services (grooming services catalog)
```sql
CREATE TABLE services (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  description TEXT,
  price       BIGINT NOT NULL,
  duration_minutes INTEGER NOT NULL DEFAULT 60,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### appointments
```sql
CREATE TABLE appointments (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  customer_id  UUID NOT NULL REFERENCES customers(id),
  pet_id       UUID NOT NULL REFERENCES pets(id),
  service_id   UUID NOT NULL REFERENCES services(id),
  groomer_id   UUID REFERENCES users(id),
  scheduled_at TIMESTAMPTZ NOT NULL,
  duration_minutes INTEGER NOT NULL DEFAULT 60,
  status       VARCHAR(50) NOT NULL DEFAULT 'pending',
                -- 'pending' | 'confirmed' | 'in_progress' | 'done' | 'cancelled'
  notes        TEXT,
  price_snapshot BIGINT NOT NULL,   -- snapshot of service.price at booking time
  created_by   UUID NOT NULL REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### sales
```sql
CREATE TABLE sales (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  sale_number     VARCHAR(50) NOT NULL,  -- e.g. INV-20240601-001
  customer_id     UUID REFERENCES customers(id),  -- NULL for walk-in
  cashier_id      UUID NOT NULL REFERENCES users(id),
  subtotal        BIGINT NOT NULL,
  discount        BIGINT NOT NULL DEFAULT 0,
  total           BIGINT NOT NULL,
  payment_method  VARCHAR(50) NOT NULL,  -- 'cash' | 'qris' | 'transfer' | 'card'
  payment_amount  BIGINT NOT NULL,
  change_amount   BIGINT NOT NULL DEFAULT 0,
  loyalty_points_earned   INTEGER NOT NULL DEFAULT 0,
  loyalty_points_redeemed INTEGER NOT NULL DEFAULT 0,
  status          VARCHAR(50) NOT NULL DEFAULT 'completed',
                  -- 'completed' | 'voided'
  voided_at       TIMESTAMPTZ NULL,
  voided_by       UUID REFERENCES users(id),
  void_reason     TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, sale_number)
);
```

### sale_items
```sql
CREATE TABLE sale_items (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  sale_id     UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  product_id  UUID REFERENCES products(id),  -- NULL if product deleted later
  name_snapshot VARCHAR(255) NOT NULL,  -- snapshot at sale time
  unit_price  BIGINT NOT NULL,           -- SNAPSHOT — never join product for this
  quantity    INTEGER NOT NULL,
  discount    BIGINT NOT NULL DEFAULT 0,
  subtotal    BIGINT NOT NULL,           -- (unit_price * quantity) - discount
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### loyalty_transactions
```sql
CREATE TABLE loyalty_transactions (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  customer_id UUID NOT NULL REFERENCES customers(id),
  sale_id     UUID REFERENCES sales(id),
  type        VARCHAR(50) NOT NULL,  -- 'earn' | 'redeem' | 'adjustment'
  points      INTEGER NOT NULL,       -- positive = earn, negative = redeem
  balance_after INTEGER NOT NULL,
  notes       TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### notification_outbox (transactional outbox pattern)
```sql
CREATE TABLE notification_outbox (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  recipient   VARCHAR(50) NOT NULL,   -- phone number (WhatsApp)
  template    VARCHAR(100) NOT NULL,  -- e.g. 'appointment_reminder'
  payload     JSONB NOT NULL,
  status      VARCHAR(50) NOT NULL DEFAULT 'pending',
              -- 'pending' | 'sent' | 'failed'
  attempts    INTEGER NOT NULL DEFAULT 0,
  sent_at     TIMESTAMPTZ NULL,
  error       TEXT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notif_outbox_pending ON notification_outbox(status) WHERE status = 'pending';
```

---

## Indexes

```sql
-- tenant_id indexes (every table that gets queried frequently)
CREATE INDEX idx_products_tenant ON products(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_tenant ON customers(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_pets_tenant ON pets(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_sales_tenant ON sales(tenant_id);
CREATE INDEX idx_sales_created ON sales(tenant_id, created_at DESC);
CREATE INDEX idx_appointments_tenant ON appointments(tenant_id, scheduled_at);
CREATE INDEX idx_stock_movements_product ON stock_movements(product_id, created_at DESC);
```

---

## Migration Convention

Files in `migrations/` — numbered prefix:
```
migrations/
  001_init.sql
  002_add_notif_consent.sql
  003_...
```

Apply manually with `psql` during pilot phase. Do NOT use auto-migration on startup.
