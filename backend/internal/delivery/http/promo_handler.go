package http

import (
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type PromoHandler struct {
	uc *usecase.PromoUsecase
}

func NewPromoHandler(uc *usecase.PromoUsecase) *PromoHandler { return &PromoHandler{uc} }

func promoFromReq(req dto.PromoRequest) (*domain.Promo, error) {
	appliesTo := req.AppliesTo
	if appliesTo == "" {
		appliesTo = "all"
	}
	p := &domain.Promo{Name: req.Name, Description: req.Description, Type: req.Type, Value: req.Value,
		AppliesTo: appliesTo, CategoryFilter: req.CategoryFilter, MinPurchaseAmount: req.MinPurchaseAmount,
		MaxDiscount: req.MaxDiscount, StartDate: req.StartDate, EndDate: req.EndDate,
		IsActive: true, IsStackable: req.IsStackable}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}
	for _, s := range req.ProductIDs {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		p.ProductIDs = append(p.ProductIDs, id)
	}
	return p, nil
}

func (h *PromoHandler) Create(c *gin.Context) {
	var req dto.PromoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	p, err := promoFromReq(req)
	if err != nil {
		respondErr(c, err)
		return
	}
	if err := h.uc.Create(c.Request.Context(), p); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromPromo(p))
}

func (h *PromoHandler) Update(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.PromoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	p, err := promoFromReq(req)
	if err != nil {
		respondErr(c, err)
		return
	}
	p.ID = id
	if err := h.uc.Update(c.Request.Context(), p); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromPromo(p))
}

func (h *PromoHandler) Delete(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.Deactivate(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "deactivated"})
}

func (h *PromoHandler) Get(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	p, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromPromo(p))
}

func (h *PromoHandler) List(c *gin.Context) {
	p := pagination(c)
	items, total, err := h.uc.List(c.Request.Context(), c.Query("status"), p)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromPromos(items), total, p.Page, p.PerPage)
}

// Applicable — GET /promos/applicable?product_ids=a,b,c&subtotal=150000
func (h *PromoHandler) Applicable(c *gin.Context) {
	var productIDs []uuid.UUID
	if raw := c.Query("product_ids"); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			id, err := uuid.Parse(strings.TrimSpace(s))
			if err != nil {
				respondErr(c, domain.ErrInvalidInput)
				return
			}
			productIDs = append(productIDs, id)
		}
	}
	subtotal, _ := strconv.ParseInt(c.Query("subtotal"), 10, 64)
	result, err := h.uc.CalculateApplicable(c.Request.Context(), productIDs, subtotal)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, result)
}
