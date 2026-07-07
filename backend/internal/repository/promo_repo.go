package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type PromoRepo struct{ pool *pgxpool.Pool }

func NewPromoRepo(pool *pgxpool.Pool) *PromoRepo { return &PromoRepo{pool} }

const promoCols = `id, tenant_id, name, COALESCE(description,''), type, value, applies_to,
	COALESCE(category_filter,''), min_purchase_amount, max_discount, start_date, end_date,
	is_active, is_stackable, created_at, updated_at`

func scanPromo(row interface{ Scan(...any) error }) (*domain.Promo, error) {
	var p domain.Promo
	err := row.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Type, &p.Value, &p.AppliesTo,
		&p.CategoryFilter, &p.MinPurchaseAmount, &p.MaxDiscount, &p.StartDate, &p.EndDate,
		&p.IsActive, &p.IsStackable, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &p, nil
}

func (r *PromoRepo) Create(ctx context.Context, p *domain.Promo) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO promos (id, tenant_id, name, description, type, value, applies_to, category_filter,
		   min_purchase_amount, max_discount, start_date, end_date, is_active, is_stackable)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		p.ID, p.TenantID, p.Name, p.Description, p.Type, p.Value, p.AppliesTo, nilIfEmpty(p.CategoryFilter),
		p.MinPurchaseAmount, p.MaxDiscount, p.StartDate, p.EndDate, p.IsActive, p.IsStackable)
	return err
}

func (r *PromoRepo) Update(ctx context.Context, p *domain.Promo) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE promos SET name=$3, description=$4, type=$5, value=$6, applies_to=$7, category_filter=$8,
		   min_purchase_amount=$9, max_discount=$10, start_date=$11, end_date=$12, is_active=$13, is_stackable=$14, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`,
		p.TenantID, p.ID, p.Name, p.Description, p.Type, p.Value, p.AppliesTo, nilIfEmpty(p.CategoryFilter),
		p.MinPurchaseAmount, p.MaxDiscount, p.StartDate, p.EndDate, p.IsActive, p.IsStackable)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PromoRepo) Deactivate(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE promos SET is_active=false, updated_at=NOW() WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PromoRepo) loadProductIDs(ctx context.Context, promoID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := q(ctx, r.pool).Query(ctx, `SELECT product_id FROM promo_products WHERE promo_id=$1`, promoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *PromoRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Promo, error) {
	p, err := scanPromo(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+promoCols+` FROM promos WHERE tenant_id=$1 AND id=$2`, tenantID, id))
	if err != nil {
		return nil, err
	}
	p.ProductIDs, err = r.loadProductIDs(ctx, p.ID)
	return p, err
}

func (r *PromoRepo) List(ctx context.Context, tenantID uuid.UUID, status string, pg domain.Pagination) ([]domain.Promo, int64, error) {
	where := ` WHERE tenant_id=$1`
	switch status {
	case "active":
		where += ` AND is_active=true AND start_date <= NOW() AND end_date >= NOW()`
	case "upcoming":
		where += ` AND is_active=true AND start_date > NOW()`
	case "ended":
		where += ` AND (is_active=false OR end_date < NOW())`
	}
	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM promos`+where, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+promoCols+` FROM promos`+where+` ORDER BY start_date DESC LIMIT `+itoa(pg.PerPage)+` OFFSET `+itoa(pg.Offset()),
		tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Promo
	for rows.Next() {
		p, err := scanPromo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range out {
		ids, err := r.loadProductIDs(ctx, out[i].ID)
		if err != nil {
			return nil, 0, err
		}
		out[i].ProductIDs = ids
	}
	return out, total, nil
}

func (r *PromoRepo) ListActive(ctx context.Context, tenantID uuid.UUID, at time.Time) ([]domain.Promo, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+promoCols+` FROM promos
		 WHERE tenant_id=$1 AND is_active=true AND start_date <= $2 AND end_date >= $2`, tenantID, at)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Promo
	for rows.Next() {
		p, err := scanPromo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		ids, err := r.loadProductIDs(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].ProductIDs = ids
	}
	return out, nil
}

func (r *PromoRepo) ReplaceProducts(ctx context.Context, tenantID, promoID uuid.UUID, productIDs []uuid.UUID) error {
	if _, err := q(ctx, r.pool).Exec(ctx,
		`DELETE FROM promo_products WHERE promo_id=$1 AND tenant_id=$2`, promoID, tenantID); err != nil {
		return err
	}
	for _, pid := range productIDs {
		if _, err := q(ctx, r.pool).Exec(ctx,
			`INSERT INTO promo_products (promo_id, product_id, tenant_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
			promoID, pid, tenantID); err != nil {
			return err
		}
	}
	return nil
}
