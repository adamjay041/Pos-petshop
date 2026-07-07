package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type OutboxRepo struct{ pool *pgxpool.Pool }

func NewOutboxRepo(pool *pgxpool.Pool) *OutboxRepo { return &OutboxRepo{pool} }

func (r *OutboxRepo) Insert(ctx context.Context, m *domain.OutboxMessage) error {
	payload, err := json.Marshal(m.Payload)
	if err != nil {
		return err
	}
	_, err = q(ctx, r.pool).Exec(ctx,
		`INSERT INTO notification_outbox (id, tenant_id, recipient, template, payload, status)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		m.ID, m.TenantID, m.Recipient, m.Template, payload, m.Status)
	return err
}

func (r *OutboxRepo) FetchPending(ctx context.Context, limit int) ([]domain.OutboxMessage, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT id, tenant_id, recipient, template, payload, status, attempts, sent_at, COALESCE(error,''), created_at
		 FROM notification_outbox WHERE status='pending' AND attempts < 3
		 ORDER BY created_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.OutboxMessage
	for rows.Next() {
		var m domain.OutboxMessage
		var payload []byte
		if err := rows.Scan(&m.ID, &m.TenantID, &m.Recipient, &m.Template, &payload, &m.Status,
			&m.Attempts, &m.SentAt, &m.Error, &m.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(payload, &m.Payload)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *OutboxRepo) MarkSent(ctx context.Context, id uuid.UUID) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE notification_outbox SET status='sent', sent_at=NOW(), updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *OutboxRepo) MarkFailed(ctx context.Context, id uuid.UUID, attempts int, errMsg string) error {
	status := "pending"
	if attempts >= 3 {
		status = "failed"
	}
	_, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE notification_outbox SET status=$2, attempts=$3, error=$4, updated_at=NOW() WHERE id=$1`,
		id, status, attempts, errMsg)
	return err
}

func (r *OutboxRepo) ExistsForAppointmentReminder(ctx context.Context, tenantID, appointmentID uuid.UUID) (bool, error) {
	var exists bool
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM notification_outbox
		   WHERE tenant_id=$1 AND template='appointment_reminder' AND payload->>'appointment_id' = $2
		 )`, tenantID, appointmentID.String()).Scan(&exists)
	return exists, err
}
