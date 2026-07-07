package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type AppointmentRepo struct{ pool *pgxpool.Pool }

func NewAppointmentRepo(pool *pgxpool.Pool) *AppointmentRepo { return &AppointmentRepo{pool} }

const apptCols = `a.id, a.tenant_id, a.customer_id, a.pet_id, a.service_id, a.membership_id, a.groomer_id,
	a.scheduled_at, a.duration_minutes, a.status, a.price_snapshot, a.is_reward, COALESCE(a.notes,''),
	COALESCE(a.cancel_reason,''), a.contacted_at, a.contacted_by, a.created_by, a.created_at, a.updated_at,
	c.name, COALESCE(c.phone,''), p.name, p.species, s.name, COALESCE(g.name,'')`

const apptJoin = ` FROM appointments a
	JOIN customers c ON c.id = a.customer_id
	JOIN pets p ON p.id = a.pet_id
	JOIN services s ON s.id = a.service_id
	LEFT JOIN users g ON g.id = a.groomer_id`

func scanAppointment(row interface{ Scan(...any) error }) (*domain.Appointment, error) {
	var a domain.Appointment
	err := row.Scan(&a.ID, &a.TenantID, &a.CustomerID, &a.PetID, &a.ServiceID, &a.MembershipID, &a.GroomerID,
		&a.ScheduledAt, &a.DurationMinutes, &a.Status, &a.PriceSnapshot, &a.IsReward, &a.Notes,
		&a.CancelReason, &a.ContactedAt, &a.ContactedBy, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
		&a.CustomerName, &a.CustomerPhone, &a.PetName, &a.PetSpecies, &a.ServiceName, &a.GroomerName)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &a, nil
}

func (r *AppointmentRepo) Create(ctx context.Context, a *domain.Appointment) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO appointments (id, tenant_id, customer_id, pet_id, service_id, membership_id, groomer_id,
		   scheduled_at, duration_minutes, status, price_snapshot, is_reward, notes, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		a.ID, a.TenantID, a.CustomerID, a.PetID, a.ServiceID, a.MembershipID, a.GroomerID,
		a.ScheduledAt, a.DurationMinutes, a.Status, a.PriceSnapshot, a.IsReward, a.Notes, a.CreatedBy)
	return err
}

func (r *AppointmentRepo) Update(ctx context.Context, a *domain.Appointment) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE appointments SET scheduled_at=$3, groomer_id=$4, notes=$5, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`,
		a.TenantID, a.ID, a.ScheduledAt, a.GroomerID, a.Notes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AppointmentRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Appointment, error) {
	return scanAppointment(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+apptCols+apptJoin+` WHERE a.tenant_id=$1 AND a.id=$2`, tenantID, id))
}

func (r *AppointmentRepo) List(ctx context.Context, tenantID uuid.UUID, f domain.AppointmentFilter) ([]domain.Appointment, int64, error) {
	where := ` WHERE a.tenant_id=$1`
	args := []any{tenantID}
	i := 2
	if f.From != nil {
		where += ` AND a.scheduled_at >= $` + itoa(i)
		args = append(args, *f.From)
		i++
	}
	if f.To != nil {
		where += ` AND a.scheduled_at < $` + itoa(i)
		args = append(args, *f.To)
		i++
	}
	if len(f.Statuses) > 0 {
		where += ` AND a.status = ANY($` + itoa(i) + `)`
		args = append(args, f.Statuses)
		i++
	}
	if f.GroomerID != nil {
		where += ` AND (a.groomer_id = $` + itoa(i) + ` OR a.groomer_id IS NULL)`
		args = append(args, *f.GroomerID)
		i++
	}

	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*)`+apptJoin+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+apptCols+apptJoin+where+` ORDER BY a.scheduled_at LIMIT `+itoa(f.PerPage)+` OFFSET `+itoa(f.Offset()),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Appointment
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *a)
	}
	return out, total, rows.Err()
}

func (r *AppointmentRepo) UpdateStatus(ctx context.Context, tenantID, id uuid.UUID, status, cancelReason string, cancelledBy *uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE appointments SET status=$3, cancel_reason=$4, cancelled_by=$5, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`,
		tenantID, id, status, nilIfEmpty(cancelReason), cancelledBy)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AppointmentRepo) MarkContacted(ctx context.Context, tenantID, id, userID uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE appointments SET contacted_at=NOW(), contacted_by=$3, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2`, tenantID, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// CountRewardProgress: paidDone = grooming selesai yang berbayar (bukan reward, bukan membership);
// rewardsBooked = booking reward yang tidak di-cancel (mencegah double-claim).
func (r *AppointmentRepo) CountRewardProgress(ctx context.Context, tenantID, customerID uuid.UUID) (int, int, error) {
	var paidDone, rewardsBooked int
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT
		   COUNT(*) FILTER (WHERE status = 'done' AND is_reward = false AND membership_id IS NULL),
		   COUNT(*) FILTER (WHERE is_reward = true AND status != 'cancelled')
		 FROM appointments WHERE tenant_id=$1 AND customer_id=$2`,
		tenantID, customerID).Scan(&paidDone, &rewardsBooked)
	return paidDone, rewardsBooked, err
}

func (r *AppointmentRepo) ListForReminder(ctx context.Context, tenantID uuid.UUID, from, to time.Time) ([]domain.Appointment, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+apptCols+apptJoin+`
		 WHERE a.tenant_id=$1 AND a.scheduled_at BETWEEN $2 AND $3
		   AND a.status IN ('pending','confirmed')
		 ORDER BY a.scheduled_at`, tenantID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Appointment
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *AppointmentRepo) ListDueReminderAllTenants(ctx context.Context, from, to time.Time) ([]domain.Appointment, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+apptCols+apptJoin+`
		 WHERE a.scheduled_at BETWEEN $1 AND $2
		   AND a.status IN ('pending','confirmed')
		   AND c.notif_consent = true
		 ORDER BY a.scheduled_at`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Appointment
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}
