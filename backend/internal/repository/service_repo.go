package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type ServiceRepo struct{ pool *pgxpool.Pool }

func NewServiceRepo(pool *pgxpool.Pool) *ServiceRepo { return &ServiceRepo{pool} }

const svcCols = `id, tenant_id, name, COALESCE(description,''), price, duration_minutes, is_active, created_at, updated_at`

func scanService(row interface{ Scan(...any) error }) (*domain.Service, error) {
	var s domain.Service
	err := row.Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Price, &s.DurationMinutes, &s.IsActive, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &s, nil
}

func (r *ServiceRepo) Create(ctx context.Context, s *domain.Service) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO services (id, tenant_id, name, description, price, duration_minutes, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		s.ID, s.TenantID, s.Name, s.Description, s.Price, s.DurationMinutes, s.IsActive)
	return err
}

func (r *ServiceRepo) Update(ctx context.Context, s *domain.Service) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE services SET name=$3, description=$4, price=$5, duration_minutes=$6, is_active=$7, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		s.TenantID, s.ID, s.Name, s.Description, s.Price, s.DurationMinutes, s.IsActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ServiceRepo) SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE services SET deleted_at=NOW(), is_active=false WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ServiceRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Service, error) {
	return scanService(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+svcCols+` FROM services WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`, tenantID, id))
}

func (r *ServiceRepo) List(ctx context.Context, tenantID uuid.UUID, activeOnly bool) ([]domain.Service, error) {
	sql := `SELECT ` + svcCols + ` FROM services WHERE tenant_id=$1 AND deleted_at IS NULL`
	if activeOnly {
		sql += ` AND is_active = true`
	}
	sql += ` ORDER BY name`
	rows, err := q(ctx, r.pool).Query(ctx, sql, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Service
	for rows.Next() {
		s, err := scanService(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}
