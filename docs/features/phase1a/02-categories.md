# Module: Kategori Produk Bertingkat (F13)

> **Phase:** 1A — Foundation  
> **Priority:** #2 (sebelum Inventory, karena produk butuh category_id)  
> **Go Package:** `internal/category` (atau embedded di `internal/inventory`)  
> **Nuxt Pages:** `/settings/categories` (atau sidebar di `/inventory`)  
> **Terhubung dengan:** Inventory (M3), Promo (F10), POS/Sales (M2)

---

## Tujuan / Kegunaan

Menggantikan field `category VARCHAR` yang flat menjadi sistem kategori bertingkat (hierarchical).
Manfaat:
1. Filter produk lebih terstruktur (Makanan > Anjing > Dry Food)
2. Promo bisa target satu kategori termasuk semua sub-kategorinya
3. Laporan bisa breakdown per kategori
4. POS bisa filter by kategori saat search produk

---

## Koneksi ke Modul Lain

| Modul | Hubungan |
|-------|----------|
| Inventory (M3) | products.category_id → categories.id |
| Promo (F10) | promo.category_filter bisa target parent category (include semua child) |
| Sales/POS (M2) | Filter produk by category saat search di kasir |
| Analytics (M8) | Report penjualan per kategori |

---

## Konsep Hierarki

```
Level 0 (root):
├── Makanan
│   ├── Anjing
│   │   ├── Dry Food
│   │   └── Wet Food
│   ├── Kucing
│   │   ├── Dry Food
│   │   └── Wet Food
│   └── Lainnya
├── Aksesoris
│   ├── Kalung & Tali
│   ├── Tempat Makan
│   └── Mainan
├── Obat & Vitamin
│   ├── Obat Kutu
│   ├── Vitamin
│   └── Shampoo Medicated
├── Perawatan
│   ├── Shampoo
│   ├── Parfum
│   └── Grooming Tools
└── Kandang & Habitat
```

**Max depth:** 3 level (cukup untuk petshop)

---

## Database Schema

### Table: `categories`

```sql
CREATE TABLE categories (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   UUID NOT NULL REFERENCES tenants(id),
  name        VARCHAR(255) NOT NULL,
  slug        VARCHAR(255) NOT NULL,     -- 'makanan-anjing-dry-food'
  parent_id   UUID REFERENCES categories(id) ON DELETE RESTRICT,
  path        VARCHAR(500) NOT NULL,     -- materialized path: 'makanan/anjing/dry-food'
  level       INTEGER NOT NULL DEFAULT 0, -- 0 = root, 1 = child, 2 = grandchild
  sort_order  INTEGER NOT NULL DEFAULT 0, -- urutan tampil dalam satu level
  is_active   BOOLEAN NOT NULL DEFAULT true,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, path)
);

CREATE INDEX idx_categories_tenant ON categories(tenant_id) WHERE is_active = true;
CREATE INDEX idx_categories_parent ON categories(tenant_id, parent_id);
CREATE INDEX idx_categories_path ON categories(tenant_id, path);
```

### Update products table

```sql
-- Tambah kolom category_id (nullable dulu untuk migrasi)
ALTER TABLE products ADD COLUMN category_id UUID REFERENCES categories(id);
CREATE INDEX idx_products_category ON products(tenant_id, category_id) WHERE deleted_at IS NULL;

-- Setelah migrasi data dari category VARCHAR ke category_id:
-- ALTER TABLE products DROP COLUMN category;  (nanti)
```

---

## Materialized Path — Cara Kerja

**Insert "Dry Food" di bawah "Anjing" di bawah "Makanan":**
```
path = "makanan/anjing/dry-food"
level = 2
parent_id = (id dari "Anjing")
```

**Query semua child dari "Makanan" (termasuk nested):**
```sql
SELECT * FROM categories 
WHERE tenant_id = $1 
  AND path LIKE 'makanan/%' 
  AND is_active = true
ORDER BY path, sort_order;
```

**Query direct children dari "Makanan":**
```sql
SELECT * FROM categories 
WHERE tenant_id = $1 
  AND parent_id = $2  -- id dari "Makanan"
  AND is_active = true
ORDER BY sort_order;
```

**Query produk by kategori "Makanan" (termasuk semua sub-kategori):**
```sql
SELECT p.* FROM products p
JOIN categories c ON p.category_id = c.id
WHERE p.tenant_id = $1
  AND (c.id = $2 OR c.path LIKE 'makanan/%')
  AND p.deleted_at IS NULL;
```

---

## API Endpoints

```
GET    /api/v1/categories            # tree view (semua categories)
GET    /api/v1/categories/:id        # detail + children
POST   /api/v1/categories            # create (owner only)
PUT    /api/v1/categories/:id        # update (owner only)
DELETE /api/v1/categories/:id        # soft delete — hanya jika tidak ada produk
PATCH  /api/v1/categories/reorder    # update sort_order (owner only)
```

---

## Detail API Request/Response

### GET /api/v1/categories

**Response (200):** (tree structure)
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Makanan",
      "slug": "makanan",
      "level": 0,
      "sort_order": 0,
      "children": [
        {
          "id": "uuid",
          "name": "Anjing",
          "slug": "anjing",
          "level": 1,
          "sort_order": 0,
          "children": [
            {
              "id": "uuid",
              "name": "Dry Food",
              "slug": "dry-food",
              "level": 2,
              "sort_order": 0,
              "children": []
            }
          ]
        }
      ]
    }
  ]
}
```

**Backend Logic:**
1. Query semua categories WHERE tenant_id AND is_active
2. Build tree in-memory (group by parent_id)
3. Return nested JSON

### POST /api/v1/categories (Owner Only)

**Request:**
```json
{
  "name": "Dry Food",
  "parent_id": "uuid-of-anjing"  // null untuk root category
}
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "name": "Dry Food",
    "slug": "dry-food",
    "parent_id": "uuid-of-anjing",
    "path": "makanan/anjing/dry-food",
    "level": 2,
    "sort_order": 0
  }
}
```

**Backend Logic:**
1. Validate: name required, max 255 chars
2. Generate slug from name (lowercase, replace spaces with '-', remove special chars)
3. If parent_id provided:
   - Find parent → get parent.path, parent.level
   - Validate: parent.level < 2 (max 3 levels, 0-indexed)
   - path = parent.path + "/" + slug
   - level = parent.level + 1
4. If parent_id null:
   - path = slug
   - level = 0
5. sort_order = (max sort_order in same parent) + 1
6. Insert category

### DELETE /api/v1/categories/:id (Owner Only)

**Response:** 204 or 409

**Backend Logic:**
1. Check: apakah ada produk dengan category_id = id ini?
2. Check: apakah ada child categories?
3. Jika ada produk atau children → 409 Conflict:
   ```json
   { "error": "Kategori tidak bisa dihapus karena masih ada produk/sub-kategori", "code": "CATEGORY_IN_USE" }
   ```
4. Jika kosong → set is_active = false (soft delete)

### PATCH /api/v1/categories/reorder (Owner Only)

**Request:**
```json
{
  "items": [
    { "id": "uuid-1", "sort_order": 0 },
    { "id": "uuid-2", "sort_order": 1 },
    { "id": "uuid-3", "sort_order": 2 }
  ]
}
```

**Response:** 200

---

## Go File Structure

```
backend/internal/category/
├── domain.go          # Entity: Category
├── repository.go      # Interface: CategoryRepository
├── usecase.go         # CategoryUsecase: CRUD + tree building
├── handler.go         # Gin handlers
└── repo_impl.go       # pgx implementation
```

### domain.go

```go
package category

import (
    "context"
    "time"
    "github.com/google/uuid"
)

type Category struct {
    ID        uuid.UUID
    TenantID  uuid.UUID
    Name      string
    Slug      string
    ParentID  *uuid.UUID // nil for root
    Path      string
    Level     int
    SortOrder int
    IsActive  bool
    CreatedAt time.Time
    UpdatedAt time.Time
    Children  []Category // populated in tree building
}

type CategoryRepository interface {
    Create(ctx context.Context, cat *Category) error
    FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Category, error)
    List(ctx context.Context, tenantID uuid.UUID) ([]Category, error)
    Update(ctx context.Context, cat *Category) error
    Delete(ctx context.Context, tenantID, id uuid.UUID) error
    HasProducts(ctx context.Context, tenantID, id uuid.UUID) (bool, error)
    HasChildren(ctx context.Context, tenantID, id uuid.UUID) (bool, error)
    UpdateSortOrders(ctx context.Context, tenantID uuid.UUID, items []SortOrderItem) error
}

type SortOrderItem struct {
    ID        uuid.UUID
    SortOrder int
}
```

---

## Frontend (Nuxt 3)

### Stores

**`stores/category.ts`**

```ts
export const useCategoryStore = defineStore('category', () => {
  const categories = ref<CategoryTree[]>([])  // nested tree
  const flatCategories = ref<Category[]>([])  // flat list for dropdowns

  async function fetchCategories() {
    const { data } = await useApi('/categories')
    categories.value = data.value?.data ?? []
    flatCategories.value = flattenTree(categories.value)
  }

  async function createCategory(payload: CreateCategoryPayload) { ... }
  async function updateCategory(id: string, payload: UpdateCategoryPayload) { ... }
  async function deleteCategory(id: string) { ... }

  return { categories, flatCategories, fetchCategories, createCategory, ... }
})
```

### Components

**`components/CategoryPicker.vue`** — reusable dropdown/tree picker

```
Props:
  - modelValue: string (category_id)
  - placeholder: string
Emits:
  - update:modelValue

UI: Dropdown dengan indented tree:
  Makanan
    ├ Anjing
    │  ├ Dry Food    ← selectable
    │  └ Wet Food    ← selectable
    ├ Kucing
    ...
```

**`components/CategoryTree.vue`** — tree view untuk management page

```
Props:
  - categories: CategoryTree[]
  - editable: boolean
Emits:
  - edit(id)
  - delete(id)
  - reorder(items)

UI: Expandable tree dengan drag-to-reorder + edit/delete buttons
```

---

## UI Design

### Category Management (embedded di Settings atau Inventory sidebar)

```
┌─────────────────────────────────────────┐
│ Kategori Produk              [+ Tambah] │
├─────────────────────────────────────────┤
│ ▼ Makanan                      [✏️][🗑️] ���
│   ▼ Anjing                     [✏️][🗑️] │
│     • Dry Food                 [✏️][🗑️] │
│     • Wet Food                 [✏️][🗑️] │
│   ▶ Kucing                     [✏️][🗑️] │
│   • Lainnya                    [✏️][🗑️] │
│ ▶ Aksesoris                    [✏️][🗑️] │
│ ▶ Obat & Vitamin               [✏️][🗑️] │
│ ▶ Perawatan                    [✏️][🗑️] │
│ ▶ Kandang & Habitat            [✏️][🗑️] │
└─────────────────────────────────────────┘
```

### Category Picker (di form produk)

```
┌─────────────────────────────┐
│ Kategori: [v Pilih...     ] │
│ ��─────────────────────────┐ │
│ │ Makanan                  │ │
│ │   Anjing                 │ │
│ │     ✓ Dry Food           │ │  ← selected
│ │     Wet Food             │ │
│ │   Kucing                 │ │
│ │ Aksesoris                │ │
│ │   Kalung & Tali          │ │
│ └─────────────────────────┘ │
└─────────────────────────────┘
```

---

## Seed Data (Development)

```sql
-- Root categories
INSERT INTO categories (id, tenant_id, name, slug, parent_id, path, level, sort_order) VALUES
  ('cat-001', 'tenant-1', 'Makanan', 'makanan', NULL, 'makanan', 0, 0),
  ('cat-002', 'tenant-1', 'Aksesoris', 'aksesoris', NULL, 'aksesoris', 0, 1),
  ('cat-003', 'tenant-1', 'Obat & Vitamin', 'obat-vitamin', NULL, 'obat-vitamin', 0, 2),
  ('cat-004', 'tenant-1', 'Perawatan', 'perawatan', NULL, 'perawatan', 0, 3);

-- Level 1
INSERT INTO categories (id, tenant_id, name, slug, parent_id, path, level, sort_order) VALUES
  ('cat-011', 'tenant-1', 'Anjing', 'anjing', 'cat-001', 'makanan/anjing', 1, 0),
  ('cat-012', 'tenant-1', 'Kucing', 'kucing', 'cat-001', 'makanan/kucing', 1, 1);

-- Level 2
INSERT INTO categories (id, tenant_id, name, slug, parent_id, path, level, sort_order) VALUES
  ('cat-111', 'tenant-1', 'Dry Food', 'dry-food', 'cat-011', 'makanan/anjing/dry-food', 2, 0),
  ('cat-112', 'tenant-1', 'Wet Food', 'wet-food', 'cat-011', 'makanan/anjing/wet-food', 2, 1);
```

---

## Testing Checklist

- [ ] Create root category → success
- [ ] Create child under parent → path correct, level correct
- [ ] Create at level 3 (grandchild) → success
- [ ] Create at level 4 → error (max depth exceeded)
- [ ] GET /categories → returns tree structure
- [ ] Delete category with products → 409
- [ ] Delete category with children → 409
- [ ] Delete empty category → success (soft delete)
- [ ] Reorder categories → sort_order updated
- [ ] Category picker in product form works
- [ ] Filter products by parent category → includes all children products
