package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type AppointmentUsecase struct {
	apptRepo     domain.AppointmentRepository
	customerRepo domain.CustomerRepository
	petRepo      domain.PetRepository
	serviceRepo  domain.ServiceRepository
	memberRepo   domain.CustomerMembershipRepository
	userRepo     domain.UserRepository
	outboxRepo   domain.OutboxRepository
	settings     *SettingsUsecase
	txManager    domain.TxManager
}

func NewAppointmentUsecase(
	a domain.AppointmentRepository, c domain.CustomerRepository, p domain.PetRepository,
	s domain.ServiceRepository, m domain.CustomerMembershipRepository, u domain.UserRepository,
	o domain.OutboxRepository, st *SettingsUsecase, tx domain.TxManager,
) *AppointmentUsecase {
	return &AppointmentUsecase{
		apptRepo: a, customerRepo: c, petRepo: p, serviceRepo: s,
		memberRepo: m, userRepo: u, outboxRepo: o, settings: st, txManager: tx,
	}
}

type CreateAppointmentCommand struct {
	CustomerID   uuid.UUID
	PetID        uuid.UUID
	ServiceID    uuid.UUID
	MembershipID *uuid.UUID
	GroomerID    *uuid.UUID
	ScheduledAt  time.Time
	UseReward    bool // pakai gratis punch-card 10x grooming
	Notes        string
}

// RewardStatus — progress punch card "N x grooming gratis 1".
type RewardStatus struct {
	Enabled      bool `json:"enabled"`
	Threshold    int  `json:"threshold"`
	PaidDone     int  `json:"paid_done"`      // total grooming berbayar selesai
	RewardsUsed  int  `json:"rewards_used"`   // reward yang sudah dibooking/dipakai
	Progress     int  `json:"progress"`       // menuju reward berikutnya (0..threshold)
	Eligible     bool `json:"eligible"`       // boleh booking gratis sekarang?
}

func (u *AppointmentUsecase) GetRewardStatus(ctx context.Context, customerID uuid.UUID) (*RewardStatus, error) {
	cfg, err := u.settings.GetGroomingReward(ctx)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.GetRewardStatus: %w", err)
	}
	paidDone, rewardsBooked, err := u.apptRepo.CountRewardProgress(ctx, domain.TenantFromCtx(ctx), customerID)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.GetRewardStatus: %w", err)
	}
	earned := 0
	if cfg.Threshold > 0 {
		earned = paidDone / cfg.Threshold
	}
	available := earned - rewardsBooked
	progress := 0
	if cfg.Threshold > 0 {
		progress = paidDone % cfg.Threshold
	}
	return &RewardStatus{
		Enabled:     cfg.Enabled,
		Threshold:   cfg.Threshold,
		PaidDone:    paidDone,
		RewardsUsed: rewardsBooked,
		Progress:    progress,
		Eligible:    cfg.Enabled && available > 0,
	}, nil
}

func (u *AppointmentUsecase) Create(ctx context.Context, cmd CreateAppointmentCommand) (*domain.Appointment, error) {
	tenantID := domain.TenantFromCtx(ctx)

	if cmd.ScheduledAt.Before(time.Now()) {
		return nil, fmt.Errorf("AppointmentUsecase.Create: tidak bisa booking di masa lalu: %w", domain.ErrInvalidInput)
	}
	customer, err := u.customerRepo.FindByID(ctx, tenantID, cmd.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Create: customer: %w", err)
	}
	pet, err := u.petRepo.FindByID(ctx, tenantID, cmd.PetID)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Create: pet: %w", err)
	}
	if pet.CustomerID != cmd.CustomerID {
		return nil, fmt.Errorf("AppointmentUsecase.Create: pet bukan milik customer: %w", domain.ErrInvalidInput)
	}
	svc, err := u.serviceRepo.FindByID(ctx, tenantID, cmd.ServiceID)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Create: service: %w", err)
	}
	if cmd.GroomerID != nil {
		groomer, err := u.userRepo.FindByID(ctx, tenantID, *cmd.GroomerID)
		if err != nil || !groomer.IsActive {
			return nil, fmt.Errorf("AppointmentUsecase.Create: groomer: %w", domain.ErrInvalidInput)
		}
	}

	price := svc.Price
	isReward := false

	if cmd.UseReward && cmd.MembershipID != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Create: pilih salah satu reward atau membership: %w", domain.ErrInvalidInput)
	}

	if cmd.UseReward {
		rs, err := u.GetRewardStatus(ctx, cmd.CustomerID)
		if err != nil {
			return nil, err
		}
		if !rs.Eligible {
			return nil, fmt.Errorf("AppointmentUsecase.Create: belum berhak grooming gratis: %w", domain.ErrInvalidInput)
		}
		price = 0
		isReward = true
	}

	if cmd.MembershipID != nil {
		m, err := u.memberRepo.FindByID(ctx, tenantID, *cmd.MembershipID)
		if err != nil {
			return nil, fmt.Errorf("AppointmentUsecase.Create: membership: %w", err)
		}
		if m.CustomerID != cmd.CustomerID || m.Status != domain.MembershipActive ||
			m.RemainingSessions <= 0 || m.ExpiresAt.Before(time.Now()) ||
			m.ServiceID == nil || *m.ServiceID != cmd.ServiceID {
			return nil, fmt.Errorf("AppointmentUsecase.Create: membership tidak valid untuk service ini: %w", domain.ErrInvalidInput)
		}
		price = 0
	}

	appt := &domain.Appointment{
		ID:              uuid.New(),
		TenantID:        tenantID,
		CustomerID:      cmd.CustomerID,
		PetID:           cmd.PetID,
		ServiceID:       cmd.ServiceID,
		MembershipID:    cmd.MembershipID,
		GroomerID:       cmd.GroomerID,
		ScheduledAt:     cmd.ScheduledAt,
		DurationMinutes: svc.DurationMinutes,
		Status:          domain.AppointmentPending,
		PriceSnapshot:   price,
		IsReward:        isReward,
		Notes:           cmd.Notes,
		CreatedBy:       domain.UserFromCtx(ctx),
	}

	err = u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := u.apptRepo.Create(txCtx, appt); err != nil {
			return err
		}
		// Konfirmasi WA via outbox (jika customer setuju dihubungi)
		if customer.NotifConsent && customer.Phone != "" {
			return u.outboxRepo.Insert(txCtx, &domain.OutboxMessage{
				ID:        uuid.New(),
				TenantID:  tenantID,
				Recipient: customer.Phone,
				Template:  "appointment_confirmation",
				Payload: map[string]any{
					"appointment_id": appt.ID.String(),
					"customer_name":  customer.Name,
					"pet_name":       pet.Name,
					"service_name":   svc.Name,
					"scheduled_at":   cmd.ScheduledAt.Format(time.RFC3339),
				},
				Status: "pending",
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Create: %w", err)
	}

	created, err := u.apptRepo.FindByID(ctx, tenantID, appt.ID)
	if err != nil {
		return appt, nil
	}
	return created, nil
}

func (u *AppointmentUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.Appointment, error) {
	a, err := u.apptRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Get: %w", err)
	}
	return a, nil
}

func (u *AppointmentUsecase) List(ctx context.Context, f domain.AppointmentFilter) ([]domain.Appointment, int64, error) {
	f.Normalize()
	// Groomer hanya melihat appointment miliknya (atau yang belum di-assign)
	if domain.RoleFromCtx(ctx) == "groomer" {
		uid := domain.UserFromCtx(ctx)
		f.GroomerID = &uid
	}
	items, total, err := u.apptRepo.List(ctx, domain.TenantFromCtx(ctx), f)
	if err != nil {
		return nil, 0, fmt.Errorf("AppointmentUsecase.List: %w", err)
	}
	return items, total, nil
}

// Reschedule updates schedule/groomer/notes of a non-final appointment.
func (u *AppointmentUsecase) Reschedule(ctx context.Context, id uuid.UUID, scheduledAt time.Time, groomerID *uuid.UUID, notes string) (*domain.Appointment, error) {
	tenantID := domain.TenantFromCtx(ctx)
	a, err := u.apptRepo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Reschedule: %w", err)
	}
	if a.Status == domain.AppointmentDone || a.Status == domain.AppointmentCancelled {
		return nil, fmt.Errorf("AppointmentUsecase.Reschedule: appointment sudah final: %w", domain.ErrInvalidInput)
	}
	if scheduledAt.Before(time.Now()) {
		return nil, fmt.Errorf("AppointmentUsecase.Reschedule: waktu di masa lalu: %w", domain.ErrInvalidInput)
	}
	a.ScheduledAt = scheduledAt
	a.GroomerID = groomerID
	a.Notes = notes
	if err := u.apptRepo.Update(ctx, a); err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.Reschedule: %w", err)
	}
	return u.apptRepo.FindByID(ctx, tenantID, id)
}

var allowedTransitions = map[string][]string{
	domain.AppointmentPending:    {domain.AppointmentConfirmed, domain.AppointmentInProgress, domain.AppointmentCancelled},
	domain.AppointmentConfirmed:  {domain.AppointmentInProgress, domain.AppointmentDone, domain.AppointmentCancelled},
	domain.AppointmentInProgress: {domain.AppointmentDone, domain.AppointmentCancelled},
}

func transitionAllowed(from, to string) bool {
	for _, t := range allowedTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func (u *AppointmentUsecase) ChangeStatus(ctx context.Context, id uuid.UUID, newStatus, cancelReason string) (*domain.Appointment, error) {
	tenantID := domain.TenantFromCtx(ctx)
	a, err := u.apptRepo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.ChangeStatus: %w", err)
	}
	if !transitionAllowed(a.Status, newStatus) {
		return nil, fmt.Errorf("AppointmentUsecase.ChangeStatus: transisi %s → %s tidak diizinkan: %w", a.Status, newStatus, domain.ErrInvalidInput)
	}

	userID := domain.UserFromCtx(ctx)
	err = u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		var cancelledBy *uuid.UUID
		if newStatus == domain.AppointmentCancelled {
			cancelledBy = &userID
		}
		if err := u.apptRepo.UpdateStatus(txCtx, tenantID, id, newStatus, cancelReason, cancelledBy); err != nil {
			return err
		}
		// Kuota membership berkurang HANYA saat done
		if newStatus == domain.AppointmentDone && a.MembershipID != nil {
			return u.memberRepo.ConsumeSession(txCtx, tenantID, *a.MembershipID)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.ChangeStatus: %w", err)
	}
	return u.apptRepo.FindByID(ctx, tenantID, id)
}

// --- Pengingat admin: daftar appointment yang harus dikomunikasikan ke client ---

func (u *AppointmentUsecase) ListReminders(ctx context.Context, hoursAhead int) ([]domain.Appointment, error) {
	if hoursAhead <= 0 || hoursAhead > 168 {
		hoursAhead = 48
	}
	now := time.Now()
	items, err := u.apptRepo.ListForReminder(ctx, domain.TenantFromCtx(ctx), now, now.Add(time.Duration(hoursAhead)*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("AppointmentUsecase.ListReminders: %w", err)
	}
	return items, nil
}

func (u *AppointmentUsecase) MarkContacted(ctx context.Context, id uuid.UUID) error {
	if err := u.apptRepo.MarkContacted(ctx, domain.TenantFromCtx(ctx), id, domain.UserFromCtx(ctx)); err != nil {
		return fmt.Errorf("AppointmentUsecase.MarkContacted: %w", err)
	}
	return nil
}

// EnqueueDueReminders dipanggil worker: insert outbox WA reminder H-1 (idempotent).
func (u *AppointmentUsecase) EnqueueDueReminders(ctx context.Context) (int, error) {
	now := time.Now()
	appts, err := u.apptRepo.ListDueReminderAllTenants(ctx, now.Add(23*time.Hour), now.Add(25*time.Hour))
	if err != nil {
		return 0, fmt.Errorf("AppointmentUsecase.EnqueueDueReminders: %w", err)
	}
	count := 0
	for _, a := range appts {
		exists, err := u.outboxRepo.ExistsForAppointmentReminder(ctx, a.TenantID, a.ID)
		if err != nil || exists {
			continue
		}
		if a.CustomerPhone == "" {
			continue
		}
		err = u.outboxRepo.Insert(ctx, &domain.OutboxMessage{
			ID:        uuid.New(),
			TenantID:  a.TenantID,
			Recipient: a.CustomerPhone,
			Template:  "appointment_reminder",
			Payload: map[string]any{
				"appointment_id": a.ID.String(),
				"customer_name":  a.CustomerName,
				"pet_name":       a.PetName,
				"service_name":   a.ServiceName,
				"scheduled_at":   a.ScheduledAt.Format(time.RFC3339),
			},
			Status: "pending",
		})
		if err == nil {
			count++
		}
	}
	return count, nil
}
