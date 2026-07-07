package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type MembershipType struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	Name          string
	Description   string
	ServiceID     *uuid.UUID // opsional — nil berarti membership tanpa paket sesi grooming
	TotalSessions int        // 0 jika tanpa paket grooming
	Price         int64
	ValidityDays  int
	// Benefit tambahan (berlaku selama membership aktif):
	DiscountPercent int  // diskon otomatis di transaksi kasir (0–100)
	FreePickup      bool // free antar jemput
	IsActive        bool
	ServiceName     string // joined
	ServicePrice    int64  // joined, for savings display
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// HasBenefit — membership harus punya minimal satu benefit.
func (t *MembershipType) HasBenefit() bool {
	return (t.ServiceID != nil && t.TotalSessions > 0) || t.DiscountPercent > 0 || t.FreePickup
}

const (
	MembershipActive    = "active"
	MembershipCompleted = "completed"
	MembershipExpired   = "expired"
	MembershipCancelled = "cancelled"
)

type CustomerMembership struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CustomerID        uuid.UUID
	MembershipTypeID  uuid.UUID
	TotalSessions     int
	RemainingSessions int
	PricePaid         int64
	PurchasedAt       time.Time
	ExpiresAt         time.Time
	Status            string
	CreatedBy         uuid.UUID

	TypeName        string     // joined
	ServiceID       *uuid.UUID // joined from type (nil = tanpa paket grooming)
	ServiceName     string     // joined
	CustomerName    string     // joined
	DiscountPercent int        // joined from type
	FreePickup      bool       // joined from type
}

type MembershipTypeRepository interface {
	Create(ctx context.Context, t *MembershipType) error
	Update(ctx context.Context, t *MembershipType) error
	Deactivate(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*MembershipType, error)
	List(ctx context.Context, tenantID uuid.UUID, activeOnly bool) ([]MembershipType, error)
}

type CustomerMembershipRepository interface {
	Create(ctx context.Context, m *CustomerMembership) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*CustomerMembership, error)
	ListByCustomer(ctx context.Context, tenantID, customerID uuid.UUID, activeOnly bool) ([]CustomerMembership, error)
	List(ctx context.Context, tenantID uuid.UUID, p Pagination) ([]CustomerMembership, int64, error)
	// ConsumeSession decrements remaining_sessions and marks completed at zero.
	ConsumeSession(ctx context.Context, tenantID, id uuid.UUID) error
	ExpireOverdue(ctx context.Context) (int64, error)
}
