package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	PromoPercentage  = "percentage"
	PromoNominal     = "nominal"
	PromoMinPurchase = "min_purchase"
)

type Promo struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	Name              string
	Description       string
	Type              string
	Value             int64
	AppliesTo         string // 'all' | 'category' | 'products'
	CategoryFilter    string
	MinPurchaseAmount int64
	MaxDiscount       *int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	IsStackable       bool
	ProductIDs        []uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type PromoRepository interface {
	Create(ctx context.Context, p *Promo) error
	Update(ctx context.Context, p *Promo) error
	Deactivate(ctx context.Context, tenantID, id uuid.UUID) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Promo, error)
	List(ctx context.Context, tenantID uuid.UUID, status string, p Pagination) ([]Promo, int64, error)
	ListActive(ctx context.Context, tenantID uuid.UUID, at time.Time) ([]Promo, error)
	ReplaceProducts(ctx context.Context, tenantID, promoID uuid.UUID, productIDs []uuid.UUID) error
}
