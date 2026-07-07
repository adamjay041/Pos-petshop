package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type SettingsHandler struct {
	uc *usecase.SettingsUsecase
}

func NewSettingsHandler(uc *usecase.SettingsUsecase) *SettingsHandler { return &SettingsHandler{uc} }

func (h *SettingsHandler) GetGroomingReward(c *gin.Context) {
	cfg, err := h.uc.GetGroomingReward(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, cfg)
}

func (h *SettingsHandler) UpdateGroomingReward(c *gin.Context) {
	var req dto.GroomingRewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	cfg := domain.GroomingRewardConfig{Enabled: req.Enabled, Threshold: req.Threshold}
	if err := h.uc.UpdateGroomingReward(c.Request.Context(), cfg); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, cfg)
}
