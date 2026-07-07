package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/petshot/pos-backend/internal/domain"
)

type SettingsUsecase struct {
	repo domain.SettingsRepository
}

func NewSettingsUsecase(r domain.SettingsRepository) *SettingsUsecase {
	return &SettingsUsecase{repo: r}
}

func (u *SettingsUsecase) GetGroomingReward(ctx context.Context) (domain.GroomingRewardConfig, error) {
	cfg := domain.DefaultGroomingReward()
	raw, err := u.repo.Get(ctx, domain.TenantFromCtx(ctx), domain.SettingGroomingReward)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("SettingsUsecase.GetGroomingReward: %w", err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return domain.DefaultGroomingReward(), nil
	}
	return cfg, nil
}

func (u *SettingsUsecase) UpdateGroomingReward(ctx context.Context, cfg domain.GroomingRewardConfig) error {
	if cfg.Threshold < 1 || cfg.Threshold > 100 {
		return fmt.Errorf("SettingsUsecase.UpdateGroomingReward: threshold 1-100: %w", domain.ErrInvalidInput)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("SettingsUsecase.UpdateGroomingReward: %w", err)
	}
	if err := u.repo.Set(ctx, domain.TenantFromCtx(ctx), domain.SettingGroomingReward, raw); err != nil {
		return fmt.Errorf("SettingsUsecase.UpdateGroomingReward: %w", err)
	}
	return nil
}
