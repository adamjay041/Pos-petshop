package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	AppointmentPending    = "pending"
	AppointmentConfirmed  = "confirmed"
	AppointmentInProgress = "in_progress"
	AppointmentDone       = "done"
	AppointmentCancelled  = "cancelled"
)

type Appointment struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	CustomerID      uuid.UUID
	PetID           uuid.UUID
	ServiceID       uuid.UUID
	MembershipID    *uuid.UUID
	GroomerID       *uuid.UUID
	ScheduledAt     time.Time
	DurationMinutes int
	Status          string
	PriceSnapshot   int64
	IsReward        bool
	Notes           string
	CancelReason    string
	ContactedAt     *time.Time
	ContactedBy     *uuid.UUID
	CreatedBy       uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time

	// Joined display fields
	CustomerName  string
	CustomerPhone string
	PetName       string
	PetSpecies    string
	ServiceName   string
	GroomerName   string
}

type AppointmentFilter struct {
	From      *time.Time
	To        *time.Time
	Statuses  []string
	GroomerID *uuid.UUID
	Pagination
}

type AppointmentRepository interface {
	Create(ctx context.Context, a *Appointment) error
	Update(ctx context.Context, a *Appointment) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Appointment, error)
	List(ctx context.Context, tenantID uuid.UUID, f AppointmentFilter) ([]Appointment, int64, error)
	UpdateStatus(ctx context.Context, tenantID, id uuid.UUID, status, cancelReason string, cancelledBy *uuid.UUID) error
	MarkContacted(ctx context.Context, tenantID, id, userID uuid.UUID) error
	// CountRewardProgress: done paid groomings & reward bookings for the punch card.
	CountRewardProgress(ctx context.Context, tenantID, customerID uuid.UUID) (paidDone int, rewardsBooked int, err error)
	// ListForReminder: upcoming (window) appointments still pending/confirmed.
	ListForReminder(ctx context.Context, tenantID uuid.UUID, from, to time.Time) ([]Appointment, error)
	// ListDueReminderAllTenants is used by the background worker (crosses tenants intentionally).
	ListDueReminderAllTenants(ctx context.Context, from, to time.Time) ([]Appointment, error)
}
