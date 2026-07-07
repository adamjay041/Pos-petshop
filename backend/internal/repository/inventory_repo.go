package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type ProductRepo struct{ pool *pgxpool.Pool }

func NewProductRepo(pool *pgxpool.Pool) *ProductRepo { return &ProductRepo{pool} }

const productCols = `id, tenant_id, name, COALESCE(sku,''), COALESCE(category,''), price, cost_price,
	stock, min_stock, unit, is_active, created_at, updated_at`

func scanProduct(row interface{ Scan(...any) error }) (*domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.TenantID, &p.Name, &p.SKU, &p.Category, &p.Price, &p.CostPrice,
		&p.Stock, &p.MinStock, &p.Unit, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &p, nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (r *ProductRepo) Create(ctx context.Context, p *domain.Product) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO products (id, tenant_id, name, sku, category, price, cost_price, stock, min_stock, unit, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		p.ID, p.TenantID, p.Name, nilIfEmpty(p.SKU), p.Category, p.Price, p.CostPrice, p.Stock, p.MinStock, p.Unit, p.IsActive)
	return err
}

func (r *ProductRepo) Update(ctx context.Context, p *domain.Product) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE products SET name=$3, sku=$4, category=$5, price=$6, cost_price=$7, min_stock=$8, unit=$9, is_active=$10, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		p.TenantID, p.ID, p.Name, nilIfEmpty(p.SKU), p.Category, p.Price, p.CostPrice, p.MinStock, p.Unit, p.IsActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProductRepo) SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE products SET deleted_at=NOW(), is_active=false WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProductRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error) {
	return scanProduct(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+productCols+` FROM products WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`, tenantID, id))
}

func (r *ProductRepo) List(ctx context.Context, tenantID uuid.UUID, f domain.ProductFilter) ([]domain.Product, int64, error) {
	where := ` WHERE tenant_id=$1 AND deleted_at IS NULL`
	args := []any{tenantID}
	i := 2
	if f.Search != "" {
		where += ` AND (name ILIKE $` + itoa(i) + ` OR sku ILIKE $` + itoa(i) + `)`
		args = append(args, "%"+f.Search+"%")
		i++
	}
	if f.Category != "" {
		where += ` AND category = $` + itoa(i)
		args = append(args, f.Category)
		i++
	}
	if f.LowStock {
		where += ` AND stock <= min_stock`
	}

	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM products`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+productCols+` FROM products`+where+` ORDER BY name LIMIT `+itoa(f.PerPage)+` OFFSET `+itoa(f.Offset()),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	return out, total, rows.Err()
}

func (r *ProductRepo) AdjustStock(ctx context.Context, tenantID, id uuid.UUID, delta int) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE products SET stock = stock + $3, updated_at = NOW()
		 WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL AND stock + $3 >= 0`,
		tenantID, id, delta)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// Either product missing or stock would go negative
		if _, err := r.FindByID(ctx, tenantID, id); err != nil {
			return err
		}
		return domain.ErrStockInsufficient
	}
	return nil
}

// --- Stock movements ---

type StockMovementRepo struct{ pool *pgxpool.Pool }

func NewStockMovementRepo(pool *pgxpool.Pool) *StockMovementRepo { return &StockMovementRepo{pool} }

func (r *StockMovementRepo) Create(ctx context.Context, m *domain.StockMovement) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO stock_movements (id, tenant_id, product_id, type, quantity, notes, reference_id, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		m.ID, m.TenantID, m.ProductID, m.Type, m.Quantity, m.Notes, m.ReferenceID, m.CreatedBy)
	return err
}

const movementSelect = `SELECT m.id, m.tenant_id, m.product_id, m.type, m.quantity, COALESCE(m.notes,''),
	m.reference_id, m.created_by, m.created_at, p.name, u.name
	FROM stock_movements m
	JOIN products p ON p.id = m.product_id
	JOIN users u ON u.id = m.created_by`

func scanMovements(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]domain.StockMovement, error) {
	rows, err := q(ctx, pool).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.StockMovement
	for rows.Next() {
		var m domain.StockMovement
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ProductID, &m.Type, &m.Quantity, &m.Notes,
			&m.ReferenceID, &m.CreatedBy, &m.CreatedAt, &m.ProductName, &m.CreatedByName); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *StockMovementRepo) ListByProduct(ctx context.Context, tenantID, productID uuid.UUID, p domain.Pagination) ([]domain.StockMovement, int64, error) {
	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&total); err != nil {
		return nil, 0, err
	}
	items, err := scanMovements(ctx, r.pool,
		movementSelect+` WHERE m.tenant_id=$1 AND m.product_id=$2 ORDER BY m.created_at DESC LIMIT `+itoa(p.PerPage)+` OFFSET `+itoa(p.Offset()),
		tenantID, productID)
	return items, total, err
}

func (r *StockMovementRepo) List(ctx context.Context, tenantID uuid.UUID, p domain.Pagination) ([]domain.StockMovement, int64, error) {
	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*) FROM stock_movements WHERE tenant_id=$1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	items, err := scanMovements(ctx, r.pool,
		movementSelect+` WHERE m.tenant_id=$1 ORDER BY m.created_at DESC LIMIT `+itoa(p.PerPage)+` OFFSET `+itoa(p.Offset()),
		tenantID)
	return items, total, err
}
