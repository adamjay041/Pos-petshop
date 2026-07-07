package http

import (
	nethttp "net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type AppointmentHandler struct {
	uc *usecase.AppointmentUsecase
}

func NewAppointmentHandler(uc *usecase.AppointmentUsecase) *AppointmentHandler {
	return &AppointmentHandler{uc}
}

func (h *AppointmentHandler) Create(c *gin.Context) {
	var req dto.AppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	customerID, _ := uuid.Parse(req.CustomerID)
	petID, _ := uuid.Parse(req.PetID)
	serviceID, _ := uuid.Parse(req.ServiceID)
	membershipID, err := parseUUIDPtr(req.MembershipID)
	if err != nil {
		respondErr(c, err)
		return
	}
	groomerID, err := parseUUIDPtr(req.GroomerID)
	if err != nil {
		respondErr(c, err)
		return
	}

	appt, err := h.uc.Create(c.Request.Context(), usecase.CreateAppointmentCommand{
		CustomerID:   customerID,
		PetID:        petID,
		ServiceID:    serviceID,
		MembershipID: membershipID,
		GroomerID:    groomerID,
		ScheduledAt:  req.ScheduledAt,
		UseReward:    req.UseReward,
		Notes:        req.Notes,
	})
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromAppointment(appt))
}

func (h *AppointmentHandler) Get(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	appt, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromAppointment(appt))
}

func (h *AppointmentHandler) List(c *gin.Context) {
	f := domain.AppointmentFilter{Pagination: pagination(c)}
	f.PerPage = queryInt(c, "per_page", 50)

	if date := c.Query("date"); date != "" {
		if d, err := time.Parse("2006-01-02", date); err == nil {
			from := d
			to := d.AddDate(0, 0, 1)
			f.From, f.To = &from, &to
		}
	}
	if from := c.Query("from"); from != "" {
		if d, err := time.Parse("2006-01-02", from); err == nil {
			f.From = &d
		}
	}
	if to := c.Query("to"); to != "" {
		if d, err := time.Parse("2006-01-02", to); err == nil {
			end := d.AddDate(0, 0, 1)
			f.To = &end
		}
	}
	if statuses := c.Query("status"); statuses != "" {
		f.Statuses = strings.Split(statuses, ",")
	}
	if gid := c.Query("groomer_id"); gid != "" {
		if id, err := uuid.Parse(gid); err == nil {
			f.GroomerID = &id
		}
	}

	items, total, err := h.uc.List(c.Request.Context(), f)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondList(c, dto.FromAppointments(items), total, f.Page, f.PerPage)
}

func (h *AppointmentHandler) Reschedule(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.RescheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	groomerID, err := parseUUIDPtr(req.GroomerID)
	if err != nil {
		respondErr(c, err)
		return
	}
	appt, err := h.uc.Reschedule(c.Request.Context(), id, req.ScheduledAt, groomerID, req.Notes)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromAppointment(appt))
}

func (h *AppointmentHandler) ChangeStatus(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.StatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	appt, err := h.uc.ChangeStatus(c.Request.Context(), id, req.Status, req.CancelReason)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromAppointment(appt))
}

// RewardStatus — GET /customers/:id/grooming-reward (progress punch card)
func (h *AppointmentHandler) RewardStatus(c *gin.Context) {
	customerID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	rs, err := h.uc.GetRewardStatus(c.Request.Context(), customerID)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, rs)
}

// ListReminders — GET /reminders?hours=48 (pengingat admin hubungi client)
func (h *AppointmentHandler) ListReminders(c *gin.Context) {
	items, err := h.uc.ListReminders(c.Request.Context(), queryInt(c, "hours", 48))
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromAppointments(items))
}

// MarkContacted — PATCH /appointments/:id/contacted
func (h *AppointmentHandler) MarkContacted(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	if err := h.uc.MarkContacted(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "contacted"})
}
