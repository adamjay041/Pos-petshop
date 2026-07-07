package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type MembershipTypeRepo struct{ pool *pgxpool.Pool }

func NewMembershipTypeRepo(pool *pgxpool.Pool) *MembershipTypeRepo { return &MembershipTypeRepo{pool} }

const mtCols = `t.id, t.tenant_id, t.name, COALESCE(t.description,''), t.service_id, t.total_sessions,
	t.price, t.validity_days, t.discount_percent, t.free_pickup, t.is_active, t.created_at, t.updated_at,
	COALESCE(s.name,''), COALESCE(s.price,0)`

func scanMembershipType(row interface{ Scan(...any) error }) (*domain.MembershipType, error) {
	var t domain.MembershipType
	err := row.Scan(&t.ID, &t.TenantID, &t.Name, &t.Description, &t.ServiceID, &t.TotalSessions,
		&t.Price, &t.ValidityDays, &t.DiscountPercent, &t.FreePickup, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
		&t.ServiceName, &t.ServicePrice)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &t, nil
}

func (r *MembershipTypeRepo) Create(ctx context.Context, t *domain.MembershipType) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO membership_types (id, tenant_id, name, description, service_id, total_sessions, price, validity_days, discount_percent, free_pickup, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		t.ID, t.TenantID, t.Name, t.Description, t.ServiceID, t.TotalSessions, t.Price, t.ValidityDays, t.DiscountPercent, t.FreePickup, t.IsActive)
	return err
}

func (r *MembershipTypeRepo) Update(ctx context.Context, t *domain.MembershipType) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE membership_types SET name=$3, description=$4, service_id=$5, total_sessions=$6, price=$7, validity_days=$8, discount_percent=$9, free_pickup=$10, is_active=$11, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`,
		t.TenantID, t.ID, t.Name, t.Description, t.ServiceID, t.TotalSessions, t.Price, t.ValidityDays, t.DiscountPercent, t.FreePickup, t.IsActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MembershipTypeRepo) Deactivate(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE membership_types SET is_active=false, updated_at=NOW() WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MembershipTypeRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.MembershipType, error) {
	return scanMembershipType(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+mtCols+` FROM membership_types t LEFT JOIN services s ON s.id = t.service_id
		 WHERE t.tenant_id=$1 AND t.id=$2`, tenantID, id))
}

func (r *MembershipTypeRepo) List(ctx context.Context, tenantID uuid.UUID, activeOnly bool) ([]domain.MembershipType, error) {
	sql := `SELECT ` + mtCols + ` FROM membership_types t LEFT JOIN services s ON s.id = t.service_id
		WHERE t.tenant_id=$1`
	if activeOnly {
		sql += ` AND t.is_active=true`
	}
	sql += ` ORDER BY t.name`
	rows, err := q(ctx, r.pool).Query(ctx, sql, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.MembershipType
	for rows.Next() {
		t, err := scanMembershipType(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

// --- Customer memberships ---

type CustomerMembershipRepo struct{ pool *pgxpool.Pool }

func NewCustomerMembershipRepo(pool *pgxpool.Pool) *CustomerMembershipRepo {
	return &CustomerMembershipRepo{pool}
}

const cmCols = `m.id, m.tenant_id, m.customer_id, m.membership_type_id, m.total_sessions, m.remaining_sessions,
	m.price_paid, m.purchased_at, m.expires_at, m.status, m.created_by, t.name, t.service_id, COALESCE(s.name,''), c.name,
	t.discount_percent, t.free_pickup`

const cmJoin = ` FROM customer_memberships m
	JOIN membership_types t ON t.id = m.membership_type_id
	LEFT JOIN services s ON s.id = t.service_id
	JOIN customers c ON c.id = m.customer_id`

func scanCustomerMembership(row interface{ Scan(...any) error }) (*domain.CustomerMembership, error) {
	var m domain.CustomerMembership
	err := row.Scan(&m.ID, &m.TenantID, &m.CustomerID, &m.MembershipTypeID, &m.TotalSessions, &m.RemainingSessions,
		&m.PricePaid, &m.PurchasedAt, &m.ExpiresAt, &m.Status, &m.CreatedBy, &m.TypeName, &m.ServiceID, &m.ServiceName, &m.CustomerName,
		&m.DiscountPercent, &m.FreePickup)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &m, nil
}

func (r *CustomerMembershipRepo) Create(ctx context.Context, m *domain.CustomerMembership) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO customer_memberships (id, tenant_id, customer_id, membership_type_id, total_sessions,
		   remaining_sessions, price_paid, purchased_at, expires_at, status, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		m.ID, m.TenantID, m.CustomerID, m.MembershipTypeID, m.TotalSessions,
		m.RemainingSessions, m.PricePaid, m.PurchasedAt, m.ExpiresAt, m.Status, m.CreatedBy)
	return err
}

func (r *CustomerMembershipRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.CustomerMembership, error) {
	return scanCustomerMembership(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+cmCols+cmJoin+` WHERE m.tenant_id=$1 AND m.id=$2`, tenantID, id))
}

func (r *CustomerMembershipRepo) ListByCustomer(ctx context.Context, tenantID, customerID uuid.UUID, activeOnly bool) ([]domain.CustomerMembership, error) {
	sql := `SELECT ` + cmCols + cmJoin + ` WHERE m.tenant_id=$1 AND m.customer_id=$2`
	if activeOnly {
		// membership benefit-only (total_sessions=0) tetap aktif walau tanpa sisa sesi
		sql += ` AND m.status = 'active' AND m.expires_at > NOW() AND (m.total_sessions = 0 OR m.remaining_sessions > 0)`
	}
	sql += ` ORDER BY m.purchased_at DESC`
	rows, err := q(ctx, r.pool).Query(ctx, sql, tenantID, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.CustomerMembership
	for rows.Next() {
		m, err := scanCustomerMembership(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *CustomerMembershipRepo) List(ctx context.Context, tenantID uuid.UUID, pg domain.Pagination) ([]domain.CustomerMembership, int64, error) {
	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*) FROM customer_memberships WHERE tenant_id=$1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+cmCols+cmJoin+` WHERE m.tenant_id=$1 ORDER BY m.purchased_at DESC LIMIT `+itoa(pg.PerPage)+` OFFSET `+itoa(pg.Offset()),
		tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.CustomerMembership
	for rows.Next() {
		m, err := scanCustomerMembership(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *m)
	}
	return out, total, rows.Err()
}

func (r *CustomerMembershipRepo) ConsumeSession(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE customer_memberships
		 SET remaining_sessions = remaining_sessions - 1,
		     status = CASE WHEN remaining_sessions - 1 <= 0 THEN 'completed' ELSE status END,
		     updated_at = NOW()
		 WHERE tenant_id=$1 AND id=$2 AND status='active' AND remaining_sessions > 0`,
		tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrInvalidInput
	}
	return nil
}

func (r *CustomerMembershipRepo) ExpireOverdue(ctx context.Context) (int64, error) {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE customer_memberships SET status='expired', updated_at=NOW()
		 WHERE status='active' AND expires_at < NOW()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
