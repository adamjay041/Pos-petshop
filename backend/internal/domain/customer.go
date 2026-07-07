package domain

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	Name         string
	Phone        string
	Email        string
	Address      string
	NotifConsent bool
	PetCount     int // joined count for list views
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Pet struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	CustomerID uuid.UUID
	Name       string
	Species    string
	Breed      string
	Gender     string
	Color      string
	BirthDate  *time.Time
	WeightKg   *float64
	Notes      string
	MemberCode string // kode kartu member, dicetak sebagai barcode Code 128
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// memberCodeAlphabet tanpa karakter ambigu (0/O, 1/I) agar mudah dibaca kasir.
const memberCodeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// NewMemberCode menghasilkan kode kartu member acak, contoh: PS7K2QW9XD.
func NewMemberCode() string {
	b := make([]byte, 8)
	max := big.NewInt(int64(len(memberCodeAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			// fallback deterministik dari UUID — tetap unik secara praktis
			return "PS" + uuid.NewString()[:8]
		}
		b[i] = memberCodeAlphabet[n.Int64()]
	}
	return "PS" + string(b)
}

type CustomerFilter struct {
	Search string
	Pagination
}

type CustomerRepository interface {
	Create(ctx context.Context, c *Customer) error
	Update(ctx context.Context, c *Customer) error
	SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Customer, error)
	List(ctx context.Context, tenantID uuid.UUID, f CustomerFilter) ([]Customer, int64, error)
}

type PetRepository interface {
	Create(ctx context.Context, p *Pet) error
	Update(ctx context.Context, p *Pet) error
	SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Pet, error)
	FindByMemberCode(ctx context.Context, tenantID uuid.UUID, code string) (*Pet, error)
	ListByCustomer(ctx context.Context, tenantID, customerID uuid.UUID) ([]Pet, error)
}
