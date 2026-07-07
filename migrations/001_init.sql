-- 001_init.sql — Petshot POS initial schema
-- Money = BIGINT (integer rupiah). Every table has tenant_id.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE tenants (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name       VARCHAR(255) NOT NULL,
  slug       VARCHAR(100) NOT NULL UNIQUE,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  email       VARCHAR(255) NOT NULL,
  password    VARCHAR(255) NOT NULL, -- bcrypt hash
  role        VARCHAR(50) NOT NULL,  -- 'owner' | 'cashier' | 'groomer'
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, email)
);

CREATE TABLE refresh_tokens (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  UUID NOT NULL REFERENCES tenants(id),
  user_id    UUID NOT NULL REFERENCES users(id),
  token_hash VARCHAR(255) NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id) WHERE revoked_at IS NULL;

CREATE TABLE tenant_settings (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  key         VARCHAR(100) NOT NULL,
  value       JSONB NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, key)
);

CREATE TABLE customers (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      UUID NOT NULL REFERENCES tenants(id),
  name           VARCHAR(255) NOT NULL,
  phone          VARCHAR(50),
  email          VARCHAR(255),
  address        TEXT,
  notif_consent  BOOLEAN NOT NULL DEFAULT false,
  deleted_at     TIMESTAMPTZ NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_customers_tenant ON customers(tenant_id) WHERE deleted_at IS NULL;

CREATE TABLE pets (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  customer_id UUID NOT NULL REFERENCES customers(id),
  name        VARCHAR(255) NOT NULL,
  species     VARCHAR(100) NOT NULL,  -- 'cat' | 'dog' | ...
  breed       VARCHAR(100),
  gender      VARCHAR(20),            -- 'male' | 'female'
  color       VARCHAR(100),
  birth_date  DATE,
  weight_kg   NUMERIC(5,2),
  notes       TEXT,                   -- catatan grooming / kondisi khusus
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_pets_tenant ON pets(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_pets_customer ON pets(customer_id) WHERE deleted_at IS NULL;

CREATE TABLE services (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        UUID NOT NULL REFERENCES tenants(id),
  name             VARCHAR(255) NOT NULL,
  description      TEXT,
  price            BIGINT NOT NULL,
  duration_minutes INTEGER NOT NULL DEFAULT 60,
  is_active        BOOLEAN NOT NULL DEFAULT true,
  deleted_at       TIMESTAMPTZ NULL,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_services_tenant ON services(tenant_id) WHERE deleted_at IS NULL;

CREATE TABLE products (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  sku         VARCHAR(100),
  category    VARCHAR(100),
  price       BIGINT NOT NULL,
  cost_price  BIGINT NOT NULL DEFAULT 0,
  stock       INTEGER NOT NULL DEFAULT 0,
  min_stock   INTEGER NOT NULL DEFAULT 0,
  unit        VARCHAR(50) NOT NULL DEFAULT 'pcs',
  is_active   BOOLEAN NOT NULL DEFAULT true,
  deleted_at  TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, sku)
);
CREATE INDEX idx_products_tenant ON products(tenant_id) WHERE deleted_at IS NULL;

CREATE TABLE stock_movements (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  product_id   UUID NOT NULL REFERENCES products(id),
  type         VARCHAR(50) NOT NULL,  -- 'purchase' | 'sale' | 'adjustment' | 'damaged' | 'return'
  quantity     INTEGER NOT NULL,      -- positive = in, negative = out
  notes        TEXT,
  reference_id UUID NULL,
  created_by   UUID NOT NULL REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stock_movements_product ON stock_movements(product_id, created_at DESC);
CREATE INDEX idx_stock_movements_tenant ON stock_movements(tenant_id, created_at DESC);

CREATE TABLE promos (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id           UUID NOT NULL REFERENCES tenants(id),
  name                VARCHAR(255) NOT NULL,
  description         TEXT,
  type                VARCHAR(50) NOT NULL,  -- 'percentage' | 'nominal' | 'min_purchase'
  value               BIGINT NOT NULL,       -- percentage: 20 (=20%), nominal: 5000, min_purchase: 10 (=10%)
  applies_to          VARCHAR(50) NOT NULL DEFAULT 'all',  -- 'all' | 'category' | 'products'
  category_filter     VARCHAR(100),
  min_purchase_amount BIGINT NOT NULL DEFAULT 0,
  max_discount        BIGINT,
  start_date          TIMESTAMPTZ NOT NULL,
  end_date            TIMESTAMPTZ NOT NULL,
  is_active           BOOLEAN NOT NULL DEFAULT true,
  is_stackable        BOOLEAN NOT NULL DEFAULT false,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_promos_active ON promos(tenant_id, start_date, end_date) WHERE is_active = true;

CREATE TABLE promo_products (
  promo_id   UUID NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  product_id UUID NOT NULL REFERENCES products(id),
  tenant_id  UUID NOT NULL REFERENCES tenants(id),
  PRIMARY KEY (promo_id, product_id)
);

CREATE TABLE membership_types (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      UUID NOT NULL REFERENCES tenants(id),
  name           VARCHAR(255) NOT NULL,
  description    TEXT,
  service_id     UUID NOT NULL REFERENCES services(id),
  total_sessions INTEGER NOT NULL,
  price          BIGINT NOT NULL,
  validity_days  INTEGER NOT NULL DEFAULT 180,
  is_active      BOOLEAN NOT NULL DEFAULT true,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_membership_types_tenant ON membership_types(tenant_id) WHERE is_active = true;

CREATE TABLE customer_memberships (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          UUID NOT NULL REFERENCES tenants(id),
  customer_id        UUID NOT NULL REFERENCES customers(id),
  membership_type_id UUID NOT NULL REFERENCES membership_types(id),
  total_sessions     INTEGER NOT NULL,
  remaining_sessions INTEGER NOT NULL,
  price_paid         BIGINT NOT NULL,
  purchased_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at         TIMESTAMPTZ NOT NULL,
  status             VARCHAR(50) NOT NULL DEFAULT 'active',
                     -- 'active' | 'completed' | 'expired' | 'cancelled'
  created_by         UUID NOT NULL REFERENCES users(id),
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_customer_memberships ON customer_memberships(tenant_id, customer_id) WHERE status = 'active';

CREATE TABLE appointments (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        UUID NOT NULL REFERENCES tenants(id),
  customer_id      UUID NOT NULL REFERENCES customers(id),
  pet_id           UUID NOT NULL REFERENCES pets(id),
  service_id       UUID NOT NULL REFERENCES services(id),
  membership_id    UUID NULL REFERENCES customer_memberships(id),
  groomer_id       UUID NULL REFERENCES users(id),
  scheduled_at     TIMESTAMPTZ NOT NULL,
  duration_minutes INTEGER NOT NULL DEFAULT 60,
  status           VARCHAR(50) NOT NULL DEFAULT 'pending',
                   -- 'pending' | 'confirmed' | 'in_progress' | 'done' | 'cancelled'
  price_snapshot   BIGINT NOT NULL,      -- snapshot harga service saat booking (0 jika reward/membership)
  is_reward        BOOLEAN NOT NULL DEFAULT false,  -- gratis dari punch-card 10x grooming
  notes            TEXT,
  cancel_reason    TEXT,
  cancelled_by     UUID REFERENCES users(id),
  contacted_at     TIMESTAMPTZ NULL,     -- admin sudah menghubungi client (reminder H-1)
  contacted_by     UUID REFERENCES users(id),
  created_by       UUID NOT NULL REFERENCES users(id),
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_appointments_tenant ON appointments(tenant_id, scheduled_at);
CREATE INDEX idx_appointments_groomer ON appointments(groomer_id, scheduled_at) WHERE groomer_id IS NOT NULL;
CREATE INDEX idx_appointments_customer ON appointments(customer_id);
CREATE INDEX idx_appointments_status ON appointments(tenant_id, status, scheduled_at);

CREATE TABLE notification_outbox (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  UUID NOT NULL REFERENCES tenants(id),
  recipient  VARCHAR(50) NOT NULL,
  template   VARCHAR(100) NOT NULL,
  payload    JSONB NOT NULL,
  status     VARCHAR(50) NOT NULL DEFAULT 'pending',  -- 'pending' | 'sent' | 'failed'
  attempts   INTEGER NOT NULL DEFAULT 0,
  sent_at    TIMESTAMPTZ NULL,
  error      TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notif_outbox_pending ON notification_outbox(status) WHERE status = 'pending';
