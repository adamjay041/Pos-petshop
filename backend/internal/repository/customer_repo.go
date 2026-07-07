package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type CustomerRepo struct{ pool *pgxpool.Pool }

func NewCustomerRepo(pool *pgxpool.Pool) *CustomerRepo { return &CustomerRepo{pool} }

func (r *CustomerRepo) Create(ctx context.Context, c *domain.Customer) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO customers (id, tenant_id, name, phone, email, address, notif_consent)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		c.ID, c.TenantID, c.Name, c.Phone, c.Email, c.Address, c.NotifConsent)
	return err
}

func (r *CustomerRepo) Update(ctx context.Context, c *domain.Customer) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE customers SET name=$3, phone=$4, email=$5, address=$6, notif_consent=$7, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		c.TenantID, c.ID, c.Name, c.Phone, c.Email, c.Address, c.NotifConsent)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CustomerRepo) SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE customers SET deleted_at=NOW() WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CustomerRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Customer, error) {
	var c domain.Customer
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT id, tenant_id, name, COALESCE(phone,''), COALESCE(email,''), COALESCE(address,''),
		        notif_consent, created_at, updated_at
		 FROM customers WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`, tenantID, id).
		Scan(&c.ID, &c.TenantID, &c.Name, &c.Phone, &c.Email, &c.Address, &c.NotifConsent, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &c, nil
}

func (r *CustomerRepo) List(ctx context.Context, tenantID uuid.UUID, f domain.CustomerFilter) ([]domain.Customer, int64, error) {
	where := ` WHERE c.tenant_id=$1 AND c.deleted_at IS NULL`
	args := []any{tenantID}
	if f.Search != "" {
		where += ` AND (c.name ILIKE $2 OR c.phone ILIKE $2)`
		args = append(args, "%"+f.Search+"%")
	}

	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM customers c`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sql := `SELECT c.id, c.tenant_id, c.name, COALESCE(c.phone,''), COALESCE(c.email,''), COALESCE(c.address,''),
	               c.notif_consent, c.created_at, c.updated_at,
	               (SELECT COUNT(*) FROM pets p WHERE p.customer_id = c.id AND p.deleted_at IS NULL)
	        FROM customers c` + where + ` ORDER BY c.name LIMIT ` +
		itoa(f.PerPage) + ` OFFSET ` + itoa(f.Offset())

	rows, err := q(ctx, r.pool).Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Customer
	for rows.Next() {
		var c domain.Customer
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.Phone, &c.Email, &c.Address,
			&c.NotifConsent, &c.CreatedAt, &c.UpdatedAt, &c.PetCount); err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

// --- Pets ---

type PetRepo struct{ pool *pgxpool.Pool }

func NewPetRepo(pool *pgxpool.Pool) *PetRepo { return &PetRepo{pool} }

const petCols = `id, tenant_id, customer_id, name, species, COALESCE(breed,''), COALESCE(gender,''),
	COALESCE(color,''), birth_date, weight_kg, COALESCE(notes,''), member_code, created_at, updated_at`

func scanPet(row interface{ Scan(...any) error }) (*domain.Pet, error) {
	var p domain.Pet
	err := row.Scan(&p.ID, &p.TenantID, &p.CustomerID, &p.Name, &p.Species, &p.Breed, &p.Gender,
		&p.Color, &p.BirthDate, &p.WeightKg, &p.Notes, &p.MemberCode, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &p, nil
}

func (r *PetRepo) Create(ctx context.Context, p *domain.Pet) error {
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO pets (id, tenant_id, customer_id, name, species, breed, gender, color, birth_date, weight_kg, notes, member_code)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		p.ID, p.TenantID, p.CustomerID, p.Name, p.Species, p.Breed, p.Gender, p.Color, p.BirthDate, p.WeightKg, p.Notes, p.MemberCode)
	return err
}

func (r *PetRepo) Update(ctx context.Context, p *domain.Pet) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE pets SET name=$3, species=$4, breed=$5, gender=$6, color=$7, birth_date=$8, weight_kg=$9, notes=$10, updated_at=NOW()
		 WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`,
		p.TenantID, p.ID, p.Name, p.Species, p.Breed, p.Gender, p.Color, p.BirthDate, p.WeightKg, p.Notes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PetRepo) SoftDelete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := q(ctx, r.pool).Exec(ctx,
		`UPDATE pets SET deleted_at=NOW() WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`, tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PetRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Pet, error) {
	return scanPet(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+petCols+` FROM pets WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL`, tenantID, id))
}

func (r *PetRepo) FindByMemberCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Pet, error) {
	return scanPet(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+petCols+` FROM pets WHERE tenant_id=$1 AND member_code=$2 AND deleted_at IS NULL`, tenantID, code))
}

func (r *PetRepo) ListByCustomer(ctx context.Context, tenantID, customerID uuid.UUID) ([]domain.Pet, error) {
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT `+petCols+` FROM pets WHERE tenant_id=$1 AND customer_id=$2 AND deleted_at IS NULL ORDER BY name`,
		tenantID, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Pet
	for rows.Next() {
		p, err := scanPet(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}
