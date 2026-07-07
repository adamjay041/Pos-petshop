package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type PromoUsecase struct {
	promoRepo   domain.PromoRepository
	productRepo domain.ProductRepository
	txManager   domain.TxManager
}

func NewPromoUsecase(p domain.PromoRepository, prod domain.ProductRepository, tx domain.TxManager) *PromoUsecase {
	return &PromoUsecase{promoRepo: p, productRepo: prod, txManager: tx}
}

var validPromoTypes = map[string]bool{
	domain.PromoPercentage: true, domain.PromoNominal: true, domain.PromoMinPurchase: true,
}

func (u *PromoUsecase) validate(p *domain.Promo) error {
	if strings.TrimSpace(p.Name) == "" || !validPromoTypes[p.Type] || p.Value <= 0 {
		return domain.ErrInvalidInput
	}
	if p.Type == domain.PromoPercentage && p.Value > 100 {
		return domain.ErrInvalidInput
	}
	if p.EndDate.Before(p.StartDate) {
		return domain.ErrInvalidInput
	}
	if p.AppliesTo != "all" && p.AppliesTo != "category" && p.AppliesTo != "products" {
		return domain.ErrInvalidInput
	}
	if p.Type == domain.PromoMinPurchase && p.MinPurchaseAmount <= 0 {
		return domain.ErrInvalidInput
	}
	return nil
}

func (u *PromoUsecase) Create(ctx context.Context, p *domain.Promo) error {
	if err := u.validate(p); err != nil {
		return fmt.Errorf("PromoUsecase.Create: %w", err)
	}
	tenantID := domain.TenantFromCtx(ctx)
	p.ID = uuid.New()
	p.TenantID = tenantID
	p.IsActive = true

	err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := u.promoRepo.Create(txCtx, p); err != nil {
			return err
		}
		if p.AppliesTo == "products" && len(p.ProductIDs) > 0 {
			return u.promoRepo.ReplaceProducts(txCtx, tenantID, p.ID, p.ProductIDs)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("PromoUsecase.Create: %w", err)
	}
	return nil
}

func (u *PromoUsecase) Update(ctx context.Context, p *domain.Promo) error {
	if err := u.validate(p); err != nil {
		return fmt.Errorf("PromoUsecase.Update: %w", err)
	}
	tenantID := domain.TenantFromCtx(ctx)
	p.TenantID = tenantID
	err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := u.promoRepo.Update(txCtx, p); err != nil {
			return err
		}
		return u.promoRepo.ReplaceProducts(txCtx, tenantID, p.ID, p.ProductIDs)
	})
	if err != nil {
		return fmt.Errorf("PromoUsecase.Update: %w", err)
	}
	return nil
}

func (u *PromoUsecase) Deactivate(ctx context.Context, id uuid.UUID) error {
	if err := u.promoRepo.Deactivate(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("PromoUsecase.Deactivate: %w", err)
	}
	return nil
}

func (u *PromoUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.Promo, error) {
	p, err := u.promoRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("PromoUsecase.Get: %w", err)
	}
	return p, nil
}

func (u *PromoUsecase) List(ctx context.Context, status string, pg domain.Pagination) ([]domain.Promo, int64, error) {
	pg.Normalize()
	items, total, err := u.promoRepo.List(ctx, domain.TenantFromCtx(ctx), status, pg)
	if err != nil {
		return nil, 0, fmt.Errorf("PromoUsecase.List: %w", err)
	}
	return items, total, nil
}

// --- Applicable calculation (auto-apply di kasir) ---

type ApplicableItem struct {
	ProductID     uuid.UUID `json:"product_id"`
	OriginalPrice int64     `json:"original_price"`
	Discount      int64     `json:"discount"`
	FinalPrice    int64     `json:"final_price"`
}

type ApplicablePromo struct {
	PromoID         uuid.UUID        `json:"promo_id"`
	Name            string           `json:"name"`
	Type            string           `json:"type"`
	IsStackable     bool             `json:"is_stackable"`
	ApplicableItems []ApplicableItem `json:"applicable_items"`
	TotalDiscount   int64            `json:"total_discount"`
}

func capDiscount(d int64, maxDiscount *int64) int64 {
	if maxDiscount != nil && d > *maxDiscount {
		return *maxDiscount
	}
	return d
}

// CalculateApplicable menghitung promo yang berlaku untuk sekumpulan produk + subtotal.
func (u *PromoUsecase) CalculateApplicable(ctx context.Context, productIDs []uuid.UUID, subtotal int64) ([]ApplicablePromo, error) {
	tenantID := domain.TenantFromCtx(ctx)
	promos, err := u.promoRepo.ListActive(ctx, tenantID, time.Now())
	if err != nil {
		return nil, fmt.Errorf("PromoUsecase.CalculateApplicable: %w", err)
	}

	products := make(map[uuid.UUID]*domain.Product, len(productIDs))
	for _, id := range productIDs {
		p, err := u.productRepo.FindByID(ctx, tenantID, id)
		if err != nil {
			continue // produk tidak ditemukan → skip
		}
		products[id] = p
	}

	result := []ApplicablePromo{}
	for _, promo := range promos {
		ap := ApplicablePromo{PromoID: promo.ID, Name: promo.Name, Type: promo.Type, IsStackable: promo.IsStackable}

		switch promo.Type {
		case domain.PromoMinPurchase:
			if subtotal < promo.MinPurchaseAmount {
				continue
			}
			d := subtotal * promo.Value / 100
			ap.TotalDiscount = capDiscount(d, promo.MaxDiscount)

		case domain.PromoPercentage, domain.PromoNominal:
			targetSet := map[uuid.UUID]bool{}
			for _, pid := range promo.ProductIDs {
				targetSet[pid] = true
			}
			for id, prod := range products {
				match := false
				switch promo.AppliesTo {
				case "all":
					match = true
				case "category":
					match = promo.CategoryFilter != "" && strings.HasPrefix(prod.Category, promo.CategoryFilter)
				case "products":
					match = targetSet[id]
				}
				if !match {
					continue
				}
				var d int64
				if promo.Type == domain.PromoPercentage {
					d = prod.Price * promo.Value / 100
				} else {
					d = promo.Value
					if d > prod.Price {
						d = prod.Price
					}
				}
				d = capDiscount(d, promo.MaxDiscount)
				ap.ApplicableItems = append(ap.ApplicableItems, ApplicableItem{
					ProductID:     id,
					OriginalPrice: prod.Price,
					Discount:      d,
					FinalPrice:    prod.Price - d,
				})
				ap.TotalDiscount += d
			}
			if len(ap.ApplicableItems) == 0 {
				continue
			}
		}

		if ap.TotalDiscount > 0 {
			result = append(result, ap)
		}
	}
	return result, nil
}
