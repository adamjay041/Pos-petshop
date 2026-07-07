package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type MembershipUsecase struct {
	typeRepo     domain.MembershipTypeRepository
	memberRepo   domain.CustomerMembershipRepository
	serviceRepo  domain.ServiceRepository
	customerRepo domain.CustomerRepository
}

func NewMembershipUsecase(t domain.MembershipTypeRepository, m domain.CustomerMembershipRepository, s domain.ServiceRepository, c domain.CustomerRepository) *MembershipUsecase {
	return &MembershipUsecase{typeRepo: t, memberRepo: m, serviceRepo: s, customerRepo: c}
}

// validateType — aturan benefit membership:
// minimal satu benefit (paket sesi grooming / diskon transaksi / free antar jemput).
func validateType(t *domain.MembershipType) error {
	if strings.TrimSpace(t.Name) == "" || t.Price < 0 || t.ValidityDays <= 0 {
		return domain.ErrInvalidInput
	}
	if t.DiscountPercent < 0 || t.DiscountPercent > 100 {
		return fmt.Errorf("diskon harus 0-100%%: %w", domain.ErrInvalidInput)
	}
	if t.ServiceID != nil && t.TotalSessions <= 0 {
		return fmt.Errorf("jumlah sesi wajib > 0 jika ada paket grooming: %w", domain.ErrInvalidInput)
	}
	if t.ServiceID == nil {
		t.TotalSessions = 0
	}
	if !t.HasBenefit() {
		return fmt.Errorf("pilih minimal satu benefit (sesi grooming / diskon / antar jemput): %w", domain.ErrInvalidInput)
	}
	return nil
}

func (u *MembershipUsecase) CreateType(ctx context.Context, t *domain.MembershipType) error {
	tenantID := domain.TenantFromCtx(ctx)
	if err := validateType(t); err != nil {
		return fmt.Errorf("MembershipUsecase.CreateType: %w", err)
	}
	if t.ServiceID != nil {
		if _, err := u.serviceRepo.FindByID(ctx, tenantID, *t.ServiceID); err != nil {
			return fmt.Errorf("MembershipUsecase.CreateType: service: %w", err)
		}
	}
	t.ID = uuid.New()
	t.TenantID = tenantID
	t.IsActive = true
	if err := u.typeRepo.Create(ctx, t); err != nil {
		return fmt.Errorf("MembershipUsecase.CreateType: %w", err)
	}
	return nil
}

func (u *MembershipUsecase) UpdateType(ctx context.Context, t *domain.MembershipType) error {
	tenantID := domain.TenantFromCtx(ctx)
	if err := validateType(t); err != nil {
		return fmt.Errorf("MembershipUsecase.UpdateType: %w", err)
	}
	if t.ServiceID != nil {
		if _, err := u.serviceRepo.FindByID(ctx, tenantID, *t.ServiceID); err != nil {
			return fmt.Errorf("MembershipUsecase.UpdateType: service: %w", err)
		}
	}
	t.TenantID = tenantID
	if err := u.typeRepo.Update(ctx, t); err != nil {
		return fmt.Errorf("MembershipUsecase.UpdateType: %w", err)
	}
	return nil
}

func (u *MembershipUsecase) DeactivateType(ctx context.Context, id uuid.UUID) error {
	if err := u.typeRepo.Deactivate(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("MembershipUsecase.DeactivateType: %w", err)
	}
	return nil
}

func (u *MembershipUsecase) ListTypes(ctx context.Context, activeOnly bool) ([]domain.MembershipType, error) {
	items, err := u.typeRepo.List(ctx, domain.TenantFromCtx(ctx), activeOnly)
	if err != nil {
		return nil, fmt.Errorf("MembershipUsecase.ListTypes: %w", err)
	}
	return items, nil
}

// Sell: jual membership ke customer (dicatat langsung, tanpa POS flow).
func (u *MembershipUsecase) Sell(ctx context.Context, customerID, typeID uuid.UUID) (*domain.CustomerMembership, error) {
	tenantID := domain.TenantFromCtx(ctx)
	if _, err := u.customerRepo.FindByID(ctx, tenantID, customerID); err != nil {
		return nil, fmt.Errorf("MembershipUsecase.Sell: customer: %w", err)
	}
	mt, err := u.typeRepo.FindByID(ctx, tenantID, typeID)
	if err != nil {
		return nil, fmt.Errorf("MembershipUsecase.Sell: type: %w", err)
	}
	if !mt.IsActive {
		return nil, fmt.Errorf("MembershipUsecase.Sell: type inactive: %w", domain.ErrInvalidInput)
	}

	// Rule: 1 membership aktif per service per customer;
	// untuk membership benefit-only: 1 aktif per tipe per customer.
	existing, err := u.memberRepo.ListByCustomer(ctx, tenantID, customerID, true)
	if err != nil {
		return nil, fmt.Errorf("MembershipUsecase.Sell: check existing: %w", err)
	}
	for _, m := range existing {
		if mt.ServiceID != nil && m.ServiceID != nil && *m.ServiceID == *mt.ServiceID {
			return nil, fmt.Errorf("MembershipUsecase.Sell: customer sudah punya membership aktif untuk service ini: %w", domain.ErrConflict)
		}
		if mt.ServiceID == nil && m.MembershipTypeID == mt.ID {
			return nil, fmt.Errorf("MembershipUsecase.Sell: customer sudah punya membership aktif tipe ini: %w", domain.ErrConflict)
		}
	}

	cm := &domain.CustomerMembership{
		ID:                uuid.New(),
		TenantID:          tenantID,
		CustomerID:        customerID,
		MembershipTypeID:  typeID,
		TotalSessions:     mt.TotalSessions,
		RemainingSessions: mt.TotalSessions,
		PricePaid:         mt.Price,
		PurchasedAt:       time.Now(),
		ExpiresAt:         time.Now().AddDate(0, 0, mt.ValidityDays),
		Status:            domain.MembershipActive,
		CreatedBy:         domain.UserFromCtx(ctx),
	}
	if err := u.memberRepo.Create(ctx, cm); err != nil {
		return nil, fmt.Errorf("MembershipUsecase.Sell: %w", err)
	}
	return cm, nil
}

func (u *MembershipUsecase) ListByCustomer(ctx context.Context, customerID uuid.UUID, activeOnly bool) ([]domain.CustomerMembership, error) {
	items, err := u.memberRepo.ListByCustomer(ctx, domain.TenantFromCtx(ctx), customerID, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("MembershipUsecase.ListByCustomer: %w", err)
	}
	return items, nil
}

func (u *MembershipUsecase) List(ctx context.Context, pg domain.Pagination) ([]domain.CustomerMembership, int64, error) {
	pg.Normalize()
	items, total, err := u.memberRepo.List(ctx, domain.TenantFromCtx(ctx), pg)
	if err != nil {
		return nil, 0, fmt.Errorf("MembershipUsecase.List: %w", err)
	}
	return items, total, nil
}
