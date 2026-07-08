package http

import (
	nethttp "net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type SaleHandler struct {
	uc *usecase.SaleUsecase
}

func NewSaleHandler(uc *usecase.SaleUsecase) *SaleHandler { return &SaleHandler{uc} }

func (h *SaleHandler) Checkout(c *gin.Context) {
	var req dto.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	customerID, err := parseUUIDPtr(req.CustomerID)
	if err != nil {
		respondErr(c, err)
		return
	}
	petID, err := parseUUIDPtr(req.PetID)
	if err != nil {
		respondErr(c, err)
		return
	}
	cmd := usecase.CheckoutCommand{
		CustomerID:    customerID,
		PetID:         petID,
		Discount:      req.Discount,
		PaymentMethod: req.PaymentMethod,
		PaidAmount:    req.PaidAmount,
		Notes:         req.Notes,
		ClientRef:     req.ClientRef,
	}
	for _, it := range req.Items {
		item := usecase.CheckoutItem{Type: it.Type, Quantity: it.Quantity}
		if item.Type == "" {
			item.Type = domain.SaleItemProduct
		}
		switch item.Type {
		case domain.SaleItemProduct:
			pid, err := uuid.Parse(it.ProductID)
			if err != nil {
				respondErr(c, domain.ErrInvalidInput)
				return
			}
			item.ProductID = &pid
		case domain.SaleItemService:
			sid, err := uuid.Parse(it.ServiceID)
			if err != nil {
				respondErr(c, domain.ErrInvalidInput)
				return
			}
			item.ServiceID = &sid
		}
		cmd.Items = append(cmd.Items, item)
	}
	sale, err := h.uc.Checkout(c.Request.Context(), cmd)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromSale(sale))
}

func (h *SaleHandler) Get(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	sale, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromSale(sale))
}

func (h *SaleHandler) List(c *gin.Context) {
	f := domain.SaleFilter{Search: c.Query("search"), Pagination: pagination(c)}
	if v := c.Query("customer_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			respondErr(c, domain.ErrInvalidInput)
			return
		}
		f.CustomerID = &id
	}
	if v := c.Query("date_from"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			f.DateFrom = &t
		}
	}
	if v := c.Query("date_to"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			end := t.AddDate(0, 0, 1) // inklusif sampai akhir hari
			f.DateTo = &end
		}
	}
	items, total, err := h.uc.List(c.Request.Context(), f)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromSales(items), total, f.Page, f.PerPage)
}
