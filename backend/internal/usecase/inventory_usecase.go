package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type InventoryUsecase struct {
	productRepo  domain.ProductRepository
	movementRepo domain.StockMovementRepository
	txManager    domain.TxManager
}

func NewInventoryUsecase(p domain.ProductRepository, m domain.StockMovementRepository, tx domain.TxManager) *InventoryUsecase {
	return &InventoryUsecase{productRepo: p, movementRepo: m, txManager: tx}
}

func (u *InventoryUsecase) CreateProduct(ctx context.Context, p *domain.Product) error {
	if strings.TrimSpace(p.Name) == "" || p.Price < 0 {
		return fmt.Errorf("InventoryUsecase.CreateProduct: %w", domain.ErrInvalidInput)
	}
	tenantID := domain.TenantFromCtx(ctx)
	p.ID = uuid.New()
	p.TenantID = tenantID
	p.IsActive = true
	initialStock := p.Stock

	err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := u.productRepo.Create(txCtx, p); err != nil {
			return err
		}
		if initialStock > 0 {
			return u.movementRepo.Create(txCtx, &domain.StockMovement{
				ID:        uuid.New(),
				TenantID:  tenantID,
				ProductID: p.ID,
				Type:      "adjustment",
				Quantity:  initialStock,
				Notes:     "Stok awal",
				CreatedBy: domain.UserFromCtx(ctx),
			})
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("InventoryUsecase.CreateProduct: %w", err)
	}
	return nil
}

func (u *InventoryUsecase) UpdateProduct(ctx context.Context, p *domain.Product) error {
	if strings.TrimSpace(p.Name) == "" || p.Price < 0 {
		return fmt.Errorf("InventoryUsecase.UpdateProduct: %w", domain.ErrInvalidInput)
	}
	p.TenantID = domain.TenantFromCtx(ctx)
	if err := u.productRepo.Update(ctx, p); err != nil {
		return fmt.Errorf("InventoryUsecase.UpdateProduct: %w", err)
	}
	return nil
}

func (u *InventoryUsecase) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	if err := u.productRepo.SoftDelete(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("InventoryUsecase.DeleteProduct: %w", err)
	}
	return nil
}

func (u *InventoryUsecase) GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := u.productRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("InventoryUsecase.GetProduct: %w", err)
	}
	return p, nil
}

func (u *InventoryUsecase) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error) {
	f.Normalize()
	items, total, err := u.productRepo.List(ctx, domain.TenantFromCtx(ctx), f)
	if err != nil {
		return nil, 0, fmt.Errorf("InventoryUsecase.ListProducts: %w", err)
	}
	return items, total, nil
}

var validMovementTypes = map[string]bool{
	"purchase": true, "sale": true, "adjustment": true, "damaged": true, "return": true,
}

// RecordMovement — input/output stok. quantity positif = masuk, negatif = keluar.
func (u *InventoryUsecase) RecordMovement(ctx context.Context, productID uuid.UUID, movType string, quantity int, notes string) (*domain.Product, error) {
	if !validMovementTypes[movType] || quantity == 0 {
		return nil, fmt.Errorf("InventoryUsecase.RecordMovement: %w", domain.ErrInvalidInput)
	}
	tenantID := domain.TenantFromCtx(ctx)

	err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := u.productRepo.AdjustStock(txCtx, tenantID, productID, quantity); err != nil {
			return err
		}
		return u.movementRepo.Create(txCtx, &domain.StockMovement{
			ID:        uuid.New(),
			TenantID:  tenantID,
			ProductID: productID,
			Type:      movType,
			Quantity:  quantity,
			Notes:     notes,
			CreatedBy: domain.UserFromCtx(ctx),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("InventoryUsecase.RecordMovement: %w", err)
	}
	p, err := u.productRepo.FindByID(ctx, tenantID, productID)
	if err != nil {
		return nil, fmt.Errorf("InventoryUsecase.RecordMovement: reload: %w", err)
	}
	return p, nil
}

func (u *InventoryUsecase) ListMovements(ctx context.Context, productID *uuid.UUID, p domain.Pagination) ([]domain.StockMovement, int64, error) {
	p.Normalize()
	tenantID := domain.TenantFromCtx(ctx)
	if productID != nil {
		items, total, err := u.movementRepo.ListByProduct(ctx, tenantID, *productID, p)
		if err != nil {
			return nil, 0, fmt.Errorf("InventoryUsecase.ListMovements: %w", err)
		}
		return items, total, nil
	}
	items, total, err := u.movementRepo.List(ctx, tenantID, p)
	if err != nil {
		return nil, 0, fmt.Errorf("InventoryUsecase.ListMovements: %w", err)
	}
	return items, total, nil
}
