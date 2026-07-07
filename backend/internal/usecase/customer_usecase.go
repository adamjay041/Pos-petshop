package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type CustomerUsecase struct {
	customerRepo domain.CustomerRepository
	petRepo      domain.PetRepository
}

func NewCustomerUsecase(c domain.CustomerRepository, p domain.PetRepository) *CustomerUsecase {
	return &CustomerUsecase{customerRepo: c, petRepo: p}
}

func (u *CustomerUsecase) Create(ctx context.Context, c *domain.Customer) error {
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("CustomerUsecase.Create: name required: %w", domain.ErrInvalidInput)
	}
	c.ID = uuid.New()
	c.TenantID = domain.TenantFromCtx(ctx)
	if err := u.customerRepo.Create(ctx, c); err != nil {
		return fmt.Errorf("CustomerUsecase.Create: %w", err)
	}
	return nil
}

func (u *CustomerUsecase) Update(ctx context.Context, c *domain.Customer) error {
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("CustomerUsecase.Update: name required: %w", domain.ErrInvalidInput)
	}
	c.TenantID = domain.TenantFromCtx(ctx)
	if err := u.customerRepo.Update(ctx, c); err != nil {
		return fmt.Errorf("CustomerUsecase.Update: %w", err)
	}
	return nil
}

func (u *CustomerUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.customerRepo.SoftDelete(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("CustomerUsecase.Delete: %w", err)
	}
	return nil
}

func (u *CustomerUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.Customer, error) {
	c, err := u.customerRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("CustomerUsecase.Get: %w", err)
	}
	return c, nil
}

func (u *CustomerUsecase) List(ctx context.Context, f domain.CustomerFilter) ([]domain.Customer, int64, error) {
	f.Normalize()
	items, total, err := u.customerRepo.List(ctx, domain.TenantFromCtx(ctx), f)
	if err != nil {
		return nil, 0, fmt.Errorf("CustomerUsecase.List: %w", err)
	}
	return items, total, nil
}

// --- Pets (biodata kucing/anjing) ---

func (u *CustomerUsecase) CreatePet(ctx context.Context, p *domain.Pet) error {
	tenantID := domain.TenantFromCtx(ctx)
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Species) == "" {
		return fmt.Errorf("CustomerUsecase.CreatePet: name & species required: %w", domain.ErrInvalidInput)
	}
	if _, err := u.customerRepo.FindByID(ctx, tenantID, p.CustomerID); err != nil {
		return fmt.Errorf("CustomerUsecase.CreatePet: customer: %w", err)
	}
	p.ID = uuid.New()
	p.TenantID = tenantID
	p.MemberCode = domain.NewMemberCode()
	if err := u.petRepo.Create(ctx, p); err != nil {
		return fmt.Errorf("CustomerUsecase.CreatePet: %w", err)
	}
	return nil
}

// FindMember mencari pet + pemiliknya dari kode kartu member (hasil scan barcode).
func (u *CustomerUsecase) FindMember(ctx context.Context, code string) (*domain.Pet, *domain.Customer, error) {
	tenantID := domain.TenantFromCtx(ctx)
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, nil, fmt.Errorf("CustomerUsecase.FindMember: kode kosong: %w", domain.ErrInvalidInput)
	}
	pet, err := u.petRepo.FindByMemberCode(ctx, tenantID, code)
	if err != nil {
		return nil, nil, fmt.Errorf("CustomerUsecase.FindMember: %w", err)
	}
	cust, err := u.customerRepo.FindByID(ctx, tenantID, pet.CustomerID)
	if err != nil {
		return nil, nil, fmt.Errorf("CustomerUsecase.FindMember: owner: %w", err)
	}
	return pet, cust, nil
}

func (u *CustomerUsecase) UpdatePet(ctx context.Context, p *domain.Pet) error {
	p.TenantID = domain.TenantFromCtx(ctx)
	if err := u.petRepo.Update(ctx, p); err != nil {
		return fmt.Errorf("CustomerUsecase.UpdatePet: %w", err)
	}
	return nil
}

func (u *CustomerUsecase) DeletePet(ctx context.Context, id uuid.UUID) error {
	if err := u.petRepo.SoftDelete(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("CustomerUsecase.DeletePet: %w", err)
	}
	return nil
}

func (u *CustomerUsecase) GetPet(ctx context.Context, id uuid.UUID) (*domain.Pet, error) {
	p, err := u.petRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("CustomerUsecase.GetPet: %w", err)
	}
	return p, nil
}

func (u *CustomerUsecase) ListPets(ctx context.Context, customerID uuid.UUID) ([]domain.Pet, error) {
	pets, err := u.petRepo.ListByCustomer(ctx, domain.TenantFromCtx(ctx), customerID)
	if err != nil {
		return nil, fmt.Errorf("CustomerUsecase.ListPets: %w", err)
	}
	return pets, nil
}
