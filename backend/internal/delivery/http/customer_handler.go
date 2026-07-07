package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type CustomerHandler struct {
	uc           *usecase.CustomerUsecase
	membershipUC *usecase.MembershipUsecase
}

func NewCustomerHandler(uc *usecase.CustomerUsecase, m *usecase.MembershipUsecase) *CustomerHandler {
	return &CustomerHandler{uc: uc, membershipUC: m}
}

func (h *CustomerHandler) Create(c *gin.Context) {
	var req dto.CustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	cust := &domain.Customer{Name: req.Name, Phone: req.Phone, Email: req.Email,
		Address: req.Address, NotifConsent: req.NotifConsent}
	if err := h.uc.Create(c.Request.Context(), cust); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromCustomer(cust))
}

func (h *CustomerHandler) Update(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.CustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	cust := &domain.Customer{ID: id, Name: req.Name, Phone: req.Phone, Email: req.Email,
		Address: req.Address, NotifConsent: req.NotifConsent}
	if err := h.uc.Update(c.Request.Context(), cust); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromCustomer(cust))
}

func (h *CustomerHandler) Delete(c *gin.Context) {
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

func (h *CustomerHandler) Get(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	cust, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromCustomer(cust))
}

func (h *CustomerHandler) List(c *gin.Context) {
	f := domain.CustomerFilter{Search: c.Query("search"), Pagination: pagination(c)}
	items, total, err := h.uc.List(c.Request.Context(), f)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromCustomers(items), total, f.Page, f.PerPage)
}

// --- Pets ---

func (h *CustomerHandler) CreatePet(c *gin.Context) {
	customerID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.PetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	pet := &domain.Pet{CustomerID: customerID, Name: req.Name, Species: req.Species, Breed: req.Breed,
		Gender: req.Gender, Color: req.Color, BirthDate: req.BirthDate, WeightKg: req.WeightKg, Notes: req.Notes}
	if err := h.uc.CreatePet(c.Request.Context(), pet); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromPet(pet))
}

func (h *CustomerHandler) UpdatePet(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	existing, err := h.uc.GetPet(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	var req dto.PetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	pet := &domain.Pet{ID: id, CustomerID: existing.CustomerID, Name: req.Name, Species: req.Species,
		Breed: req.Breed, Gender: req.Gender, Color: req.Color, BirthDate: req.BirthDate,
		WeightKg: req.WeightKg, Notes: req.Notes, MemberCode: existing.MemberCode}
	if err := h.uc.UpdatePet(c.Request.Context(), pet); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromPet(pet))
}

func (h *CustomerHandler) DeletePet(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.DeletePet(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "deleted"})
}

// ScanMember — lookup kartu member dari kode barcode (scanner fisik atau kamera),
// sekaligus membership aktif untuk menampilkan benefit di kasir.
func (h *CustomerHandler) ScanMember(c *gin.Context) {
	pet, cust, err := h.uc.FindMember(c.Request.Context(), c.Param("code"))
	if err != nil {
		respondErr(c, err)
		return
	}
	memberships, err := h.membershipUC.ListByCustomer(c.Request.Context(), cust.ID, true)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.MemberScanResponse{
		Pet:         dto.FromPet(pet),
		Customer:    dto.FromCustomer(cust),
		Memberships: dto.FromCustomerMemberships(memberships),
	})
}

func (h *CustomerHandler) ListPets(c *gin.Context) {
	customerID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	pets, err := h.uc.ListPets(c.Request.Context(), customerID)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromPets(pets))
}
