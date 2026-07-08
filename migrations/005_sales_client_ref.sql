-- 005_sales_client_ref.sql — idempotency key untuk transaksi offline (PWA Fase C)
-- Frontend mengirim client_ref unik per transaksi; kalau request yang sama dikirim
-- ulang (retry setelah offline), backend mengembalikan sale yang sudah ada
-- alih-alih mencatat dobel.

ALTER TABLE sales ADD COLUMN client_ref VARCHAR(64);
CREATE UNIQUE INDEX idx_sales_client_ref ON sales(tenant_id, client_ref) WHERE client_ref IS NOT NULL;
