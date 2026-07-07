package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SettingsRepo struct{ pool *pgxpool.Pool }

func NewSettingsRepo(pool *pgxpool.Pool) *SettingsRepo { return &SettingsRepo{pool} }

func (r *SettingsRepo) Get(ctx context.Context, tenantID uuid.UUID, key string) ([]byte, error) {
	var raw []byte
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT value FROM tenant_settings WHERE tenant_id=$1 AND key=$2`, tenantID, key).Scan(&raw)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return raw, nil
}

func (r *SettingsRepo) Set(ctx context.Context, tenantID uuid.UUID, key string, value []byte) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO tenant_settings (tenant_id, key, value) VALUES ($1,$2,$3)
		 ON CONFLICT (tenant_id, key) DO UPDATE SET value=$3, updated_at=NOW()`,
		tenantID, key, value)
	return err
}
