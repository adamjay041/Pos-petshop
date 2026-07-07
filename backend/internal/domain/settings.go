package domain

import (
	"context"

	"github.com/google/uuid"
)

// GroomingRewardConfig — punch card: setiap Threshold grooming selesai, 1 gratis.
type GroomingRewardConfig struct {
	Enabled   bool `json:"enabled"`
	Threshold int  `json:"threshold"`
}

func DefaultGroomingReward() GroomingRewardConfig {
	return GroomingRewardConfig{Enabled: true, Threshold: 10}
}

const SettingGroomingReward = "grooming_reward"

type SettingsRepository interface {
	Get(ctx context.Context, tenantID uuid.UUID, key string) ([]byte, error) // ErrNotFound if unset
	Set(ctx context.Context, tenantID uuid.UUID, key string, value []byte) error
}
