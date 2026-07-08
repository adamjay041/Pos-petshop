-- ============================================================
-- Gabungan migration 001-004 untuk ditempel sekali jalan
-- di Neon Console → SQL Editor (console.neon.tech).
-- Jangan commit perubahan skema baru ke file ini — file per
-- migration di folder migrations/ tetap yang jadi sumber utama.
-- ============================================================

-- ==================== 001_init.sql ====================
-- Petshot POS initial schema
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


-- ==================== 002_seed.sql ====================
-- Data awal pilot Petshot
-- Owner user dibuat otomatis oleh backend saat startup (env DEFAULT_ADMIN_EMAIL/PASSWORD)
-- karena bcrypt hash tidak bisa ditulis statis dengan aman di SQL.

INSERT INTO tenants (id, name, slug)
VALUES ('11111111-1111-1111-1111-111111111111', 'Petshot', 'petshot')
ON CONFLICT (slug) DO NOTHING;

-- Konfigurasi punch-card grooming: setiap N grooming selesai → 1 gratis (adjustable via /settings)
INSERT INTO tenant_settings (tenant_id, key, value)
VALUES ('11111111-1111-1111-1111-111111111111', 'grooming_reward', '{"enabled": true, "threshold": 10}')
ON CONFLICT (tenant_id, key) DO NOTHING;

INSERT INTO services (tenant_id, name, description, price, duration_minutes) VALUES
  ('11111111-1111-1111-1111-111111111111', 'Mandi Basic', 'Mandi + blow dry', 50000, 45),
  ('11111111-1111-1111-1111-111111111111', 'Grooming Lengkap', 'Mandi + potong bulu + kuku + telinga', 70000, 90),
  ('11111111-1111-1111-1111-111111111111', 'Potong Kuku', 'Potong kuku saja', 15000, 15)
ON CONFLICT DO NOTHING;

INSERT INTO products (tenant_id, name, sku, category, price, cost_price, stock, min_stock, unit) VALUES
  ('11111111-1111-1111-1111-111111111111', 'Whiskas Adult 1kg', 'WSK-001', 'makanan-kucing', 55000, 45000, 20, 5, 'pcs'),
  ('11111111-1111-1111-1111-111111111111', 'Royal Canin Kitten 1kg', 'RC-001', 'makanan-kucing', 120000, 100000, 10, 3, 'pcs'),
  ('11111111-1111-1111-1111-111111111111', 'Shampoo Anti Kutu', 'SHP-001', 'perawatan', 35000, 25000, 15, 5, 'botol'),
  ('11111111-1111-1111-1111-111111111111', 'Pasir Kucing 10L', 'PSR-001', 'perlengkapan', 45000, 35000, 30, 10, 'karung')
ON CONFLICT DO NOTHING;


-- ==================== 003_sales_member_code.sql ====================
-- Modul Sales/POS + kartu member (barcode) untuk pets
-- Money = BIGINT (integer rupiah). Every table has tenant_id.

-- Kartu member: kode unik per pet, dicetak sebagai barcode Code 128 di kartu.
ALTER TABLE pets ADD COLUMN member_code VARCHAR(20);
UPDATE pets SET member_code = 'PS' || upper(substr(md5(id::text || random()::text), 1, 8))
WHERE member_code IS NULL;
ALTER TABLE pets ALTER COLUMN member_code SET NOT NULL;
CREATE UNIQUE INDEX idx_pets_member_code ON pets(tenant_id, member_code);

CREATE TABLE sales (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      UUID NOT NULL REFERENCES tenants(id),
  invoice_no     VARCHAR(50) NOT NULL,
  customer_id    UUID NULL REFERENCES customers(id),
  pet_id         UUID NULL REFERENCES pets(id),
  subtotal       BIGINT NOT NULL,
  discount       BIGINT NOT NULL DEFAULT 0,
  total          BIGINT NOT NULL,
  paid_amount    BIGINT NOT NULL,
  change_amount  BIGINT NOT NULL DEFAULT 0,
  payment_method VARCHAR(20) NOT NULL DEFAULT 'cash',  -- 'cash' | 'qris' | 'transfer'
  notes          TEXT,
  created_by     UUID NOT NULL REFERENCES users(id),
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, invoice_no)
);
CREATE INDEX idx_sales_tenant ON sales(tenant_id, created_at DESC);
CREATE INDEX idx_sales_customer ON sales(customer_id) WHERE customer_id IS NOT NULL;

CREATE TABLE sale_items (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  sale_id      UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  product_id   UUID NOT NULL REFERENCES products(id),
  product_name VARCHAR(255) NOT NULL,  -- snapshot nama saat transaksi
  unit_price   BIGINT NOT NULL,        -- snapshot harga saat transaksi — jangan JOIN ke products
  quantity     INTEGER NOT NULL CHECK (quantity > 0),
  subtotal     BIGINT NOT NULL
);
CREATE INDEX idx_sale_items_sale ON sale_items(sale_id);


-- ==================== 004_membership_benefits_sale_services.sql ====================
-- 1) Benefit membership: diskon transaksi kasir (%), free antar jemput, paket grooming jadi opsional
-- 2) Kasir bisa menjual layanan (services), bukan hanya produk
-- 3) Diskon member otomatis tercatat terpisah di sales

-- Membership: benefit baru + service opsional
ALTER TABLE membership_types ALTER COLUMN service_id DROP NOT NULL;
ALTER TABLE membership_types ADD COLUMN discount_percent INTEGER NOT NULL DEFAULT 0
  CHECK (discount_percent >= 0 AND discount_percent <= 100);
ALTER TABLE membership_types ADD COLUMN free_pickup BOOLEAN NOT NULL DEFAULT false;

-- Sale items: dukung layanan (product XOR service)
ALTER TABLE sale_items ADD COLUMN item_type VARCHAR(10) NOT NULL DEFAULT 'product'; -- 'product' | 'service'
ALTER TABLE sale_items ALTER COLUMN product_id DROP NOT NULL;
ALTER TABLE sale_items ADD COLUMN service_id UUID NULL REFERENCES services(id);
ALTER TABLE sale_items ADD CONSTRAINT chk_sale_item_ref CHECK (
  (item_type = 'product' AND product_id IS NOT NULL AND service_id IS NULL) OR
  (item_type = 'service' AND service_id IS NOT NULL AND product_id IS NULL)
);

-- Sales: diskon member otomatis (terpisah dari diskon manual) + jejak membership yang dipakai
ALTER TABLE sales ADD COLUMN member_discount BIGINT NOT NULL DEFAULT 0;
ALTER TABLE sales ADD COLUMN membership_id UUID NULL REFERENCES customer_memberships(id);
