package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type ServiceUsecase struct {
	repo domain.ServiceRepository
}

func NewServiceUsecase(r domain.ServiceRepository) *ServiceUsecase {
	return &ServiceUsecase{repo: r}
}

func (u *ServiceUsecase) validate(s *domain.Service) error {
	if strings.TrimSpace(s.Name) == "" || s.Price < 0 || s.DurationMinutes <= 0 {
		return domain.ErrInvalidInput
	}
	return nil
}

func (u *ServiceUsecase) Create(ctx context.Context, s *domain.Service) error {
	if err := u.validate(s); err != nil {
		return fmt.Errorf("ServiceUsecase.Create: %w", err)
	}
	s.ID = uuid.New()
	s.TenantID = domain.TenantFromCtx(ctx)
	s.IsActive = true
	if err := u.repo.Create(ctx, s); err != nil {
		return fmt.Errorf("ServiceUsecase.Create: %w", err)
	}
	return nil
}

func (u *ServiceUsecase) Update(ctx context.Context, s *domain.Service) error {
	if err := u.validate(s); err != nil {
		return fmt.Errorf("ServiceUsecase.Update: %w", err)
	}
	s.TenantID = domain.TenantFromCtx(ctx)
	if err := u.repo.Update(ctx, s); err != nil {
		return fmt.Errorf("ServiceUsecase.Update: %w", err)
	}
	return nil
}

func (u *ServiceUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.repo.SoftDelete(ctx, domain.TenantFromCtx(ctx), id); err != nil {
		return fmt.Errorf("ServiceUsecase.Delete: %w", err)
	}
	return nil
}

func (u *ServiceUsecase) List(ctx context.Context, activeOnly bool) ([]domain.Service, error) {
	items, err := u.repo.List(ctx, domain.TenantFromCtx(ctx), activeOnly)
	if err != nil {
		return nil, fmt.Errorf("ServiceUsecase.List: %w", err)
	}
	return items, nil
}
