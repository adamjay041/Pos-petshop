-- 004_membership_benefits_sale_services.sql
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
