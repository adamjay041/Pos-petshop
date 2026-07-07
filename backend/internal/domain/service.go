package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	Name            string
	Description     string
	Price           int64
	DurationMinutes int
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ServiceRepository interface {
	Create(ctx context.Context, s *Service) error
	Update(ctx context.Context, s *Service) error
	SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Service, error)
	List(ctx context.Context, tenantID uuid.UUID, activeOnly bool) ([]Service, error)
}
