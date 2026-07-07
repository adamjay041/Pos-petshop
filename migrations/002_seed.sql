-- 002_seed.sql — data awal pilot Petshot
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
