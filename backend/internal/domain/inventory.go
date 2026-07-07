package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	SKU       string
	Category  string
	Price     int64
	CostPrice int64
	Stock     int
	MinStock  int
	Unit      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type StockMovement struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	ProductID   uuid.UUID
	Type        string // 'purchase' | 'sale' | 'adjustment' | 'damaged' | 'return'
	Quantity    int    // positive = in, negative = out
	Notes       string
	ReferenceID *uuid.UUID
	CreatedBy   uuid.UUID
	CreatedAt   time.Time

	ProductName   string // joined
	CreatedByName string // joined
}

type ProductFilter struct {
	Search   string
	Category string
	LowStock bool
	Pagination
}

type ProductRepository interface {
	Create(ctx context.Context, p *Product) error
	Update(ctx context.Context, p *Product) error
	SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Product, error)
	List(ctx context.Context, tenantID uuid.UUID, f ProductFilter) ([]Product, int64, error)
	// AdjustStock atomically changes stock; returns ErrStockInsufficient if it would go negative.
	AdjustStock(ctx context.Context, tenantID, id uuid.UUID, delta int) error
}

type StockMovementRepository interface {
	Create(ctx context.Context, m *StockMovement) error
	ListByProduct(ctx context.Context, tenantID, productID uuid.UUID, p Pagination) ([]StockMovement, int64, error)
	List(ctx context.Context, tenantID uuid.UUID, p Pagination) ([]StockMovement, int64, error)
}
