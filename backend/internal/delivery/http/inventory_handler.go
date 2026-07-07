package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type InventoryHandler struct {
	uc *usecase.InventoryUsecase
}

func NewInventoryHandler(uc *usecase.InventoryUsecase) *InventoryHandler {
	return &InventoryHandler{uc}
}

func productFromReq(req dto.ProductRequest) *domain.Product {
	unit := req.Unit
	if unit == "" {
		unit = "pcs"
	}
	p := &domain.Product{Name: req.Name, SKU: req.SKU, Category: req.Category, Price: req.Price,
		CostPrice: req.CostPrice, Stock: req.Stock, MinStock: req.MinStock, Unit: unit, IsActive: true}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}
	return p
}

func (h *InventoryHandler) CreateProduct(c *gin.Context) {
	var req dto.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	p := productFromReq(req)
	if err := h.uc.CreateProduct(c.Request.Context(), p); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromProduct(p))
}

func (h *InventoryHandler) UpdateProduct(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	p := productFromReq(req)
	p.ID = id
	if err := h.uc.UpdateProduct(c.Request.Context(), p); err != nil {
		respondErr(c, err)
		return
	}
	updated, err := h.uc.GetProduct(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromProduct(updated))
}

func (h *InventoryHandler) DeleteProduct(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.DeleteProduct(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "deleted"})
}

func (h *InventoryHandler) GetProduct(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	p, err := h.uc.GetProduct(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromProduct(p))
}

func (h *InventoryHandler) ListProducts(c *gin.Context) {
	f := domain.ProductFilter{
		Search:     c.Query("search"),
		Category:   c.Query("category"),
		LowStock:   c.Query("low_stock") == "true",
		Pagination: pagination(c),
	}
	items, total, err := h.uc.ListProducts(c.Request.Context(), f)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromProducts(items), total, f.Page, f.PerPage)
}

// RecordMovement — POST /products/:id/stock (input/output stok)
func (h *InventoryHandler) RecordMovement(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.StockMovementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	p, err := h.uc.RecordMovement(c.Request.Context(), id, req.Type, req.Quantity, req.Notes)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromProduct(p))
}

func (h *InventoryHandler) ListMovements(c *gin.Context) {
	var productID *uuid.UUID
	if pid := c.Query("product_id"); pid != "" {
		id, err := uuid.Parse(pid)
		if err != nil {
			respondErr(c, domain.ErrInvalidInput)
			return
		}
		productID = &id
	}
	p := pagination(c)
	items, total, err := h.uc.ListMovements(c.Request.Context(), productID, p)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromMovements(items), total, p.Page, p.PerPage)
}
