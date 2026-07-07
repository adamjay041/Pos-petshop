package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

func mapPgErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return domain.ErrConflict
	}
	return err
}

// --- Users ---

type UserRepo struct{ pool *pgxpool.Pool }

func NewUserRepo(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool} }

const userCols = `id, tenant_id, name, email, password, role, is_active, created_at, updated_at`

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &u, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, tenantSlug, email string) (*domain.User, error) {
	return scanUser(q(ctx, r.pool).QueryRow(ctx,
		`SELECT u.id, u.tenant_id, u.name, u.email, u.password, u.role, u.is_active, u.created_at, u.updated_at
		 FROM users u JOIN tenants t ON t.id = u.tenant_id
		 WHERE t.slug = $1 AND u.email = $2`, tenantSlug, email))
}

func (r *UserRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.User, error) {
	return scanUser(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE tenant_id = $1 AND id = $2`, tenantID, id))
}

func (r *UserRepo) List(ctx context.Context, tenantID uuid.UUID, role string) ([]domain.User, error) {
	sql := `SELECT ` + userCols + ` FROM users WHERE tenant_id = $1 AND is_active = true`
	args := []any{tenantID}
	if role != "" {
		sql += ` AND role = $2`
		args = append(args, role)
	}
	sql += ` ORDER BY name`
	rows, err := q(ctx, r.pool).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (r *UserRepo) ListAll(ctx context.Context, tenantID uuid.UUID) ([]domain.User, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+userCols+` FROM users WHERE tenant_id = $1 ORDER BY is_active DESC, name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (r *UserRepo) Update(ctx context.Context, u *domain.User) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE users SET name=$3, role=$4, is_active=$5, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`,
		u.TenantID, u.ID, u.Name, u.Role, u.IsActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepo) UpdatePassword(ctx context.Context, tenantID, id uuid.UUID, passwordHash string) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE users SET password=$3, updated_at=NOW() WHERE tenant_id=$1 AND id=$2`,
		tenantID, id, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepo) CountActiveOwners(ctx context.Context, tenantID uuid.UUID) (int, error) {
	var n int
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE tenant_id = $1 AND role = 'owner' AND is_active = true`,
		tenantID).Scan(&n)
	return n, err
}

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO users (id, tenant_id, name, email, password, role, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		u.ID, u.TenantID, u.Name, u.Email, u.Password, u.Role, u.IsActive)
	return mapPgErr(err) // email duplikat (unique tenant_id+email) → ErrConflict
}

func (r *UserRepo) CountByTenant(ctx context.Context, tenantID uuid.UUID) (int, error) {
	var n int
	err := q(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE tenant_id = $1`, tenantID).Scan(&n)
	return n, err
}

// --- Refresh tokens ---

type RefreshTokenRepo struct{ pool *pgxpool.Pool }

func NewRefreshTokenRepo(pool *pgxpool.Pool) *RefreshTokenRepo { return &RefreshTokenRepo{pool} }

func (r *RefreshTokenRepo) Store(ctx context.Context, rt *domain.RefreshToken) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO refresh_tokens (id, tenant_id, user_id, token_hash, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		rt.ID, rt.TenantID, rt.UserID, rt.TokenHash, rt.ExpiresAt)
	return err
}

func (r *RefreshTokenRepo) FindValid(ctx context.Context, userID uuid.UUID, tokenHash string) (*domain.RefreshToken, error) {
	var rt domain.RefreshToken
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT id, tenant_id, user_id, token_hash, expires_at, revoked_at
		 FROM refresh_tokens
		 WHERE user_id = $1 AND token_hash = $2 AND revoked_at IS NULL AND expires_at > NOW()`,
		userID, tokenHash).Scan(&rt.ID, &rt.TenantID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.RevokedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &rt, nil
}

func (r *RefreshTokenRepo) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, id)
	return err
}

func (r *RefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

// --- Tenants ---

type TenantRepo struct{ pool *pgxpool.Pool }

func NewTenantRepo(pool *pgxpool.Pool) *TenantRepo { return &TenantRepo{pool} }

func (r *TenantRepo) FindBySlug(ctx context.Context, slug string) (*domain.Tenant, error) {
	var t domain.Tenant
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT id, name, slug, is_active FROM tenants WHERE slug = $1`, slug).
		Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive)
	if err != nil {
		return nil, fmt.Errorf("TenantRepo.FindBySlug: %w", mapPgErr(err))
	}
	return &t, nil
}
