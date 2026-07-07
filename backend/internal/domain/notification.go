package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type NotificationMessage struct {
	To       string
	Template string
	Payload  map[string]any
}

// NotificationSender is implemented by WhatsApp provider adapters in infrastructure/notif.
type NotificationSender interface {
	Send(ctx context.Context, msg NotificationMessage) error
}

type OutboxMessage struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Recipient string
	Template  string
	Payload   map[string]any
	Status    string
	Attempts  int
	SentAt    *time.Time
	Error     string
	CreatedAt time.Time
}

type OutboxRepository interface {
	Insert(ctx context.Context, m *OutboxMessage) error
	FetchPending(ctx context.Context, limit int) ([]OutboxMessage, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, attempts int, errMsg string) error
	ExistsForAppointmentReminder(ctx context.Context, tenantID uuid.UUID, appointmentID uuid.UUID) (bool, error)
}
