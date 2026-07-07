package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type MembershipHandler struct {
	uc *usecase.MembershipUsecase
}

func NewMembershipHandler(uc *usecase.MembershipUsecase) *MembershipHandler {
	return &MembershipHandler{uc}
}

func membershipTypeFromReq(req dto.MembershipTypeRequest) (*domain.MembershipType, error) {
	serviceID, err := parseUUIDPtr(req.ServiceID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	t := &domain.MembershipType{Name: req.Name, Description: req.Description, ServiceID: serviceID,
		TotalSessions: req.TotalSessions, Price: req.Price, ValidityDays: req.ValidityDays,
		DiscountPercent: req.DiscountPercent, FreePickup: req.FreePickup, IsActive: true}
	if req.IsActive != nil {
		t.IsActive = *req.IsActive
	}
	return t, nil
}

func (h *MembershipHandler) CreateType(c *gin.Context) {
	var req dto.MembershipTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	t, err := membershipTypeFromReq(req)
	if err != nil {
		respondErr(c, err)
		return
	}
	if err := h.uc.CreateType(c.Request.Context(), t); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromMembershipType(t))
}

func (h *MembershipHandler) UpdateType(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.MembershipTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	t, err := membershipTypeFromReq(req)
	if err != nil {
		respondErr(c, err)
		return
	}
	t.ID = id
	if err := h.uc.UpdateType(c.Request.Context(), t); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromMembershipType(t))
}

func (h *MembershipHandler) DeleteType(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.DeactivateType(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "deactivated"})
}

func (h *MembershipHandler) ListTypes(c *gin.Context) {
	items, err := h.uc.ListTypes(c.Request.Context(), c.Query("active") == "true")
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromMembershipTypes(items))
}

// Sell — POST /customers/:id/memberships
func (h *MembershipHandler) Sell(c *gin.Context) {
	customerID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.SellMembershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	typeID, err := uuid.Parse(req.MembershipTypeID)
	if err != nil {
		respondErr(c, domain.ErrInvalidInput)
		return
	}
	m, err := h.uc.Sell(c.Request.Context(), customerID, typeID)
	if err != nil {
		respondErr(c, err)
		return
	}
	full, err := h.uc.ListByCustomer(c.Request.Context(), customerID, false)
	if err == nil {
		for i := range full {
			if full[i].ID == m.ID {
				respondData(c, nethttp.StatusCreated, dto.FromCustomerMembership(&full[i]))
				return
			}
		}
	}
	respondData(c, nethttp.StatusCreated, dto.FromCustomerMembership(m))
}

func (h *MembershipHandler) ListByCustomer(c *gin.Context) {
	customerID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	items, err := h.uc.ListByCustomer(c.Request.Context(), customerID, c.Query("active") == "true")
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromCustomerMemberships(items))
}

func (h *MembershipHandler) List(c *gin.Context) {
	p := pagination(c)
	items, total, err := h.uc.List(c.Request.Context(), p)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromCustomerMemberships(items), total, p.Page, p.PerPage)
}
