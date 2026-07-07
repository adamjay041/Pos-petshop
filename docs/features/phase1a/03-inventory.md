# Module: Inventory / Products (M3)

> **Phase:** 1A — Foundation  
> **Priority:** #3 (setelah Auth + Categories, sebelum POS)  
> **Go Package:** `internal/inventory`  
> **Nuxt Pages:** `/inventory`, `/inventory/[id]`  
> **Terhubung dengan:** Categories (F13), Sales (M2), Promo (F10), Retur (F9), Purchase (F15), Consignment (F14)

---

## Tujuan / Kegunaan

Mengelola seluruh produk yang dijual di toko:
1. CRUD produk (nama, SKU, harga jual, harga beli, stok, unit)
2. Tracking pergerakan stok (masuk/keluar/adjustment)
3. Low-stock alert (stok di bawah minimum)
4. Hubungan ke kategori bertingkat
5. Dasar untuk POS (search + stock validation)

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Categories (F13) | products.category_id → categories.id |
| Sales/POS (M2) | POS ambil produk dari sini, decrement stock saat sale |
| Promo (F10) | Promo target produk tertentu atau kategori |
| Retur (F9) | Retur increment stock kembali |
| Purchase (F15) | Purchase increment stock + update cost_price |
| Consignment (F14) | Produk titipan = produk biasa + flag is_consignment |
| Analytics (M8) | Top products, low stock report |

---

## Database Schema

### Table: `products`

```sql
CREATE TABLE products (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       UUID NOT NULL REFERENCES tenants(id),
  name            VARCHAR(255) NOT NULL,
  sku             VARCHAR(100),
  category_id     UUID REFERENCES categories(id),
  price           BIGINT NOT NULL,          -- harga jual (rupiah integer)
  cost_price      BIGINT NOT NULL DEFAULT 0, -- harga beli/modal
  stock           INTEGER NOT NULL DEFAULT 0,
  min_stock       INTEGER NOT NULL DEFAULT 0, -- threshold low-stock alert
  unit            VARCHAR(50) NOT NULL DEFAULT 'pcs',
                  -- 'pcs' | 'kg' | 'liter' | 'pack' | 'box' | 'sachet' | 'botol'
  barcode         VARCHAR(100),              -- untuk barcode scanner (Phase 2)
  is_consignment  BOOLEAN NOT NULL DEFAULT false,
  is_active       BOOLEAN NOT NULL DEFAULT true,
  deleted_at      TIMESTAMPTZ NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, sku)
);

CREATE INDEX idx_products_tenant ON products(tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_category ON products(tenant_id, category_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_search ON products(tenant_id, name) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_low_stock ON products(tenant_id) WHERE stock <= min_stock AND deleted_at IS NULL AND is_active = true;
```

### Table: `stock_movements`

```sql
CREATE TABLE stock_movements (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     UUID NOT NULL REFERENCES tenants(id),
  product_id    UUID NOT NULL REFERENCES products(id),
  type          VARCHAR(50) NOT NULL,
                -- 'sale' | 'purchase' | 'adjustment' | 'return' | 'consignment_in' | 'consignment_out'
  quantity      INTEGER NOT NULL,  -- positive = stock in, negative = stock out
  stock_before  INTEGER NOT NULL,  -- stok sebelum movement
  stock_after   INTEGER NOT NULL,  -- stok setelah movement
  reference_id  UUID,              -- sale_id, purchase_id, return_id (tergantung type)
  notes         TEXT,
  created_by    UUID NOT NULL REFERENCES users(id),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_stock_movements_product ON stock_movements(product_id, created_at DESC);
CREATE INDEX idx_stock_movements_tenant ON stock_movements(tenant_id, created_at DESC);
```

---

## API Endpoints

```
GET    /api/v1/products                    # list + search + filter
POST   /api/v1/products                    # create (owner only)
GET    /api/v1/products/:id                # detail
PUT    /api/v1/products/:id                # update (owner only)
DELETE /api/v1/products/:id                # soft delete (owner only)
PATCH  /api/v1/products/:id/stock          # manual stock adjustment (owner only)
GET    /api/v1/products/:id/movements      # stock movement history
GET    /api/v1/products/low-stock          # list produk low stock
```

---

## Detail API Request/Response

### GET /api/v1/products

**Query Params:**
```
?search=royal           # search by name or SKU (ILIKE)
&category_id=uuid       # filter by category (termasuk sub-kategori)
&low_stock=true         # hanya produk yang stock <= min_stock
&is_active=true         # default true
&page=1&per_page=20
&sort=name&order=asc    # atau: price, stock, created_at
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Royal Canin Adult 1kg",
      "sku": "RC-ADL-1KG",
      "category": {
        "id": "uuid",
        "name": "Dry Food",
        "path": "makanan/anjing/dry-food"
      },
      "price": 125000,
      "cost_price": 95000,
      "stock": 15,
      "min_stock": 5,
      "unit": "pcs",
      "is_consignment": false,
      "is_low_stock": false,
      "created_at": "2026-06-08T10:00:00+07:00"
    }
  ],
  "meta": { "total": 150, "page": 1, "per_page": 20 }
}
```

### POST /api/v1/products (Owner Only)

**Request:**
```json
{
  "name": "Royal Canin Adult 1kg",
  "sku": "RC-ADL-1KG",
  "category_id": "uuid",
  "price": 125000,
  "cost_price": 95000,
  "stock": 20,
  "min_stock": 5,
  "unit": "pcs"
}
```

**Validation:**
- name: required, max 255
- sku: optional, unique per tenant, max 100
- category_id: optional, must exist
- price: required, > 0 (integer rupiah)
- cost_price: optional, >= 0
- stock: required, >= 0
- min_stock: optional, >= 0
- unit: required, enum

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Royal Canin Adult 1kg",
    ...full product object...
  }
}
```

### PATCH /api/v1/products/:id/stock (Owner Only)

**Request:**
```json
{
  "quantity": 10,
  "type": "adjustment",
  "notes": "Stok opname: selisih 10 pcs"
}
```

**Validation:**
- quantity: required, integer (bisa negatif untuk adjustment keluar)
- type: must be 'adjustment'
- notes: required untuk adjustment

**Backend Logic (1 transaction):**
1. Lock product row: `SELECT stock FROM products WHERE id = $1 FOR UPDATE`
2. Calculate new stock: `new_stock = current_stock + quantity`
3. Validate: `new_stock >= 0` (tidak boleh stok negatif)
4. Update product: `UPDATE products SET stock = $new_stock`
5. Insert stock_movement: `{ type, quantity, stock_before, stock_after, notes, created_by }`

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "stock": 30,
    "movement": {
      "id": "uuid",
      "type": "adjustment",
      "quantity": 10,
      "stock_before": 20,
      "stock_after": 30,
      "notes": "Stok opname: selisih 10 pcs"
    }
  }
}
```

### GET /api/v1/products/:id/movements

**Query Params:**
```
?page=1&per_page=20
```

**Response (200):**
```json
{
  "data": [
    {
      "id": "uuid",
      "type": "sale",
      "quantity": -2,
      "stock_before": 20,
      "stock_after": 18,
      "reference_id": "sale-uuid",
      "notes": null,
      "created_by": { "id": "uuid", "name": "Kasir Siti" },
      "created_at": "2026-06-08T14:30:00+07:00"
    },
    {
      "id": "uuid",
      "type": "purchase",
      "quantity": 20,
      "stock_before": 0,
      "stock_after": 20,
      "reference_id": "purchase-uuid",
      "notes": null,
      "created_by": { "id": "uuid", "name": "Owner" },
      "created_at": "2026-06-07T09:00:00+07:00"
    }
  ],
  "meta": { "total": 45, "page": 1, "per_page": 20 }
}
```

---

## Go File Structure

```
backend/internal/inventory/
├── domain.go          # Entity: Product, StockMovement
├── repository.go      # Interface: ProductRepository, StockMovementRepository
├── usecase.go         # InventoryUsecase
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

### domain.go

```go
package inventory

import (
    "context"
    "time"
    "github.com/google/uuid"
)

type Product struct {
    ID             uuid.UUID
    TenantID       uuid.UUID
    Name           string
    SKU            *string
    CategoryID     *uuid.UUID
    Price          int64   // harga jual (rupiah)
    CostPrice      int64   // harga beli
    Stock          int
    MinStock       int
    Unit           string
    Barcode        *string
    IsConsignment  bool
    IsActive       bool
    DeletedAt      *time.Time
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

type StockMovement struct {
    ID          uuid.UUID
    TenantID    uuid.UUID
    ProductID   uuid.UUID
    Type        string // 'sale' | 'purchase' | 'adjustment' | 'return' | 'consignment_in' | 'consignment_out'
    Quantity    int    // positive = in, negative = out
    StockBefore int
    StockAfter  int
    ReferenceID *uuid.UUID
    Notes       *string
    CreatedBy   uuid.UUID
    CreatedAt   time.Time
}

type ProductFilter struct {
    Search     *string
    CategoryID *uuid.UUID
    LowStock   bool
    IsActive   *bool
    Page       int
    PerPage    int
    SortBy     string
    SortOrder  string
}

type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Product, error)
    FindBySKU(ctx context.Context, tenantID uuid.UUID, sku string) (*Product, error)
    List(ctx context.Context, tenantID uuid.UUID, filter ProductFilter) ([]Product, int64, error)
    Update(ctx context.Context, product *Product) error
    SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
    UpdateStock(ctx context.Context, tenantID, id uuid.UUID, newStock int) error
    GetLowStock(ctx context.Context, tenantID uuid.UUID) ([]Product, error)
    DecrementStock(ctx context.Context, tenantID, id uuid.UUID, qty int) error
    IncrementStock(ctx context.Context, tenantID, id uuid.UUID, qty int) error
}

type StockMovementRepository interface {
    Create(ctx context.Context, movement *StockMovement) error
    ListByProduct(ctx context.Context, tenantID, productID uuid.UUID, page, perPage int) ([]StockMovement, int64, error)
}
```

---

## Frontend (Nuxt 3)

### Pages

| Page | File | Deskripsi |
|------|------|-----------|
| Product List | `pages/inventory/index.vue` | List + search + filter |
| Product Detail | `pages/inventory/[id].vue` | Detail + stock movements |

### Stores

**`stores/inventory.ts`**

```ts
export const useInventoryStore = defineStore('inventory', () => {
  const products = ref<Product[]>([])
  const totalProducts = ref(0)
  const lowStockProducts = ref<Product[]>([])

  async function fetchProducts(filter: ProductFilter) {
    const { data } = await useApi('/products', { params: filter })
    products.value = data.value?.data ?? []
    totalProducts.value = data.value?.meta.total ?? 0
  }

  async function fetchLowStock() {
    const { data } = await useApi('/products/low-stock')
    lowStockProducts.value = data.value?.data ?? []
  }

  async function createProduct(payload: CreateProductPayload) { ... }
  async function updateProduct(id: string, payload: UpdateProductPayload) { ... }
  async function deleteProduct(id: string) { ... }
  async function adjustStock(id: string, payload: StockAdjustPayload) { ... }

  return { products, totalProducts, lowStockProducts, fetchProducts, ... }
})
```

---

## UI Design

### Product List (`/inventory`)

```
┌──────────────────────────────────────────────────────────────────┐
│ Sidebar │ Inventory                                   [+ Produk] │
│         │                                                         │
│         │ [🔍 Cari produk...        ] [Kategori ▼] [⚠️ Low Stock]│
│         │                                                         │
│         │ ┌──────────────────────────────────────────────────────┐│
│         │ │ Produk            │ SKU     │ Stok │ Harga   │ ⚡    ││
│         │ ├──────────────────────────────────────────────────────┤│
│         │ │ Royal Canin 1kg   │ RC-1KG  │ 15   │ Rp 125K │ [✏️] ││
│         │ │ Whiskas Tuna 400g │ WK-T400 │ ⚠️ 2 │ Rp 28K  │ [✏️] ││  ← low stock = merah
│         │ │ Kalung Anjing M   │ KA-M    │ 8    │ Rp 45K  │ [✏️] ││
│         │ └──────────────────────────────────────────────────────┘│
│         │                                                         │
│         │ Showing 1-20 of 150        [< 1 2 3 ... 8 >]           │
└──────────────────────────────────────────────────────────────────┘
```

### Product Form (Modal)

```
┌─────────────────────────────────────┐
│ Tambah Produk                    [x] │
├─────────────────────────────────────┤
│ Nama Produk *                        │
│ [Royal Canin Adult 1kg            ] │
│                                      │
│ SKU                                  │
│ [RC-ADL-1KG                       ] │
│                                      │
│ Kategori                             │
│ [v Makanan > Anjing > Dry Food    ] │ ← CategoryPicker component
│                                      │
│ ┌────────────┐ ┌────────────────┐   │
│ │ Harga Jual*│ │ Harga Beli     │   │
│ │ [125.000  ]│ │ [95.000       ]│   │
│ └────────────┘ └────────────────┘   │
│                                      │
│ ┌──────────┐ ┌──────────┐ ┌──────┐ │
│ │ Stok Awal│ │ Min Stok │ │ Unit │ │
│ │ [20     ]│ │ [5      ]│ │[pcs▼]│ │
│ └──────────┘ └──────────┘ └──────┘ │
│                                      │
│         [Batal]  [Simpan ✓]          │
└─────────────────────────────────────┘
```

### Product Detail (`/inventory/[id]`)

```
Tab: [Info] [Stok & Riwayat]

Tab Info: detail produk (editable for owner)
Tab Stok:
  ┌─────────────────────────────────────────────────┐
  │ Stok saat ini: 15 pcs    [+ Adjustment]         │
  ├─────────────────────────────────────────────────┤
  │ Riwayat Pergerakan Stok                          │
  │                                                   │
  │ 8 Jun 2026 14:30 │ Sale     │ -2  │ 17→15 │ Siti│
  │ 8 Jun 2026 09:00 │ Purchase │ +20 │ -3→17 │ Owner│
  │ 7 Jun 2026 16:00 │ Sale     │ -1  │ -2→-3 │ Siti│
  │ 7 Jun 2026 10:00 │ Adjust.  │ +5  │ -7→-2 │ Owner│
  └─────────────────────────────────────────────────┘
```

---

## Business Rules

1. **Harga:** BIGINT rupiah. Rp 125.000 disimpan sebagai `125000`. TIDAK boleh float.
2. **Stok negatif:** Bisa terjadi (overselling), tapi kasir diberi warning di POS.
3. **Soft delete:** Product.deleted_at diisi. Tidak tampil di POS/inventory list. Tapi masih bisa di-reference dari sale_items lama.
4. **SKU optional:** Banyak produk petshop kecil tidak punya SKU.
5. **Unit:** Tampilan saja. Tidak ada konversi unit.
6. **Stock movement selalu di-insert** setiap ada perubahan stok — tidak ada update stok tanpa movement record.

---

## Error Codes

| Code | HTTP | Kapan |
|------|------|-------|
| SKU_DUPLICATE | 409 | SKU sudah dipakai di tenant ini |
| PRODUCT_NOT_FOUND | 404 | Product tidak ditemukan atau sudah di-delete |
| INSUFFICIENT_STOCK | 400 | Stock adjustment menghasilkan stok < 0 (warning, bukan blocker di POS) |
| VALIDATION_ERROR | 400 | Input tidak valid |

---

## Testing Checklist

- [ ] Create product → success, muncul di list
- [ ] Create product duplicate SKU → 409
- [ ] Create product tanpa SKU → success
- [ ] Update product → success
- [ ] Soft delete product → tidak muncul di list, masih ada di DB
- [ ] Stock adjustment (+) → stock naik, movement tercatat
- [ ] Stock adjustment (-) → stock turun, movement tercatat
- [ ] Stock adjustment sampai negatif → error (atau warning tergantung config)
- [ ] GET /products?search=royal → filter by name
- [ ] GET /products?category_id=X → filter by category (termasuk sub-kategori)
- [ ] GET /products?low_stock=true → hanya produk stock <= min_stock
- [ ] GET /products/:id/movements → list movements sorted desc
- [ ] Movement tercatat saat sale (tested via Sale module)
- [ ] Movement tercatat saat purchase (tested via Purchase module)

---

## Seed Data (Development)

```sql
INSERT INTO products (id, tenant_id, name, sku, category_id, price, cost_price, stock, min_stock, unit) VALUES
  ('prod-001', 'tenant-1', 'Royal Canin Adult 1kg', 'RC-ADL-1KG', 'cat-111', 125000, 95000, 20, 5, 'pcs'),
  ('prod-002', 'tenant-1', 'Whiskas Tuna 400g', 'WK-T400', 'cat-112', 28000, 20000, 3, 5, 'pcs'),
  ('prod-003', 'tenant-1', 'Kalung Anjing Size M', 'KA-M', 'cat-021', 45000, 25000, 8, 3, 'pcs'),
  ('prod-004', 'tenant-1', 'Shampoo Anti Kutu 250ml', 'SAK-250', 'cat-031', 35000, 22000, 12, 5, 'botol'),
  ('prod-005', 'tenant-1', 'Vitamin Bulu 100ml', 'VB-100', 'cat-032', 55000, 38000, 6, 3, 'botol');
```
