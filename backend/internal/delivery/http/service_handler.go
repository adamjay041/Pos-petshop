package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type ServiceHandler struct {
	uc *usecase.ServiceUsecase
}

func NewServiceHandler(uc *usecase.ServiceUsecase) *ServiceHandler { return &ServiceHandler{uc} }

func serviceFromReq(req dto.ServiceRequest) *domain.Service {
	s := &domain.Service{Name: req.Name, Description: req.Description, Price: req.Price,
		DurationMinutes: req.DurationMinutes, IsActive: true}
	if req.IsActive != nil {
		s.IsActive = *req.IsActive
	}
	return s
}

func (h *ServiceHandler) Create(c *gin.Context) {
	var req dto.ServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	s := serviceFromReq(req)
	if err := h.uc.Create(c.Request.Context(), s); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromService(s))
}

func (h *ServiceHandler) Update(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.ServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	s := serviceFromReq(req)
	s.ID = id
	if err := h.uc.Update(c.Request.Context(), s); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromService(s))
}

func (h *ServiceHandler) Delete(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "deleted"})
}

func (h *ServiceHandler) List(c *gin.Context) {
	items, err := h.uc.List(c.Request.Context(), c.Query("active") == "true")
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromServices(items))
}
