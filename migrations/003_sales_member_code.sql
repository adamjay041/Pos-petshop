-- 003_sales_member_code.sql — modul Sales/POS + kartu member (barcode) untuk pets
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
