package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/petshot/pos-backend/internal/domain"
)

type SaleRepo struct{ pool *pgxpool.Pool }

func NewSaleRepo(pool *pgxpool.Pool) *SaleRepo { return &SaleRepo{pool} }

func (r *SaleRepo) Create(ctx context.Context, s *domain.Sale) error {
	var clientRef *string
	if s.ClientRef != "" {
		clientRef = &s.ClientRef
	}
	_, err := q(ctx, r.pool).Exec(ctx,
		`INSERT INTO sales (id, tenant_id, invoice_no, customer_id, pet_id, subtotal, discount, member_discount,
		                    membership_id, total, paid_amount, change_amount, payment_method, notes, client_ref, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		s.ID, s.TenantID, s.InvoiceNo, s.CustomerID, s.PetID, s.Subtotal, s.Discount, s.MemberDiscount,
		s.MembershipID, s.Total, s.PaidAmount, s.ChangeAmount, s.PaymentMethod, s.Notes, clientRef, s.CreatedBy)
	if err != nil {
		return mapPgErr(err) // unique violation (client_ref / invoice_no) → ErrConflict
	}
	for i := range s.Items {
		it := &s.Items[i]
		_, err := q(ctx, r.pool).Exec(ctx,
			`INSERT INTO sale_items (id, tenant_id, sale_id, item_type, product_id, service_id, product_name, unit_price, quantity, subtotal)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			it.ID, it.TenantID, it.SaleID, it.ItemType, it.ProductID, it.ServiceID, it.ItemName, it.UnitPrice, it.Quantity, it.Subtotal)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *SaleRepo) CountToday(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var n int64
	err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*) FROM sales WHERE tenant_id=$1 AND created_at >= date_trunc('day', NOW())`,
		tenantID).Scan(&n)
	return n, err
}

const saleCols = `s.id, s.tenant_id, s.invoice_no, s.customer_id, s.pet_id, s.subtotal, s.discount,
	s.member_discount, s.membership_id, s.total,
	s.paid_amount, s.change_amount, s.payment_method, COALESCE(s.notes,''), COALESCE(s.client_ref,''), s.created_by, s.created_at,
	COALESCE(c.name,''), COALESCE(p.name,''), COALESCE(u.name,'')`

const saleJoins = ` FROM sales s
	LEFT JOIN customers c ON c.id = s.customer_id
	LEFT JOIN pets p ON p.id = s.pet_id
	LEFT JOIN users u ON u.id = s.created_by`

func scanSale(row interface{ Scan(...any) error }) (*domain.Sale, error) {
	var s domain.Sale
	err := row.Scan(&s.ID, &s.TenantID, &s.InvoiceNo, &s.CustomerID, &s.PetID, &s.Subtotal, &s.Discount,
		&s.MemberDiscount, &s.MembershipID, &s.Total,
		&s.PaidAmount, &s.ChangeAmount, &s.PaymentMethod, &s.Notes, &s.ClientRef, &s.CreatedBy, &s.CreatedAt,
		&s.CustomerName, &s.PetName, &s.CashierName)
	if err != nil {
		return nil, mapPgErr(err)
	}
	return &s, nil
}

func (r *SaleRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Sale, error) {
	s, err := scanSale(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+saleCols+saleJoins+` WHERE s.tenant_id=$1 AND s.id=$2`, tenantID, id))
	if err != nil {
		return nil, err
	}
	rows, err := q(ctx, r.pool).Query(ctx,
		`SELECT id, tenant_id, sale_id, item_type, product_id, service_id, product_name, unit_price, quantity, subtotal
		 FROM sale_items WHERE sale_id=$1 ORDER BY item_type, product_name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.SaleItem
		if err := rows.Scan(&it.ID, &it.TenantID, &it.SaleID, &it.ItemType, &it.ProductID, &it.ServiceID,
			&it.ItemName, &it.UnitPrice, &it.Quantity, &it.Subtotal); err != nil {
			return nil, err
		}
		s.Items = append(s.Items, it)
	}
	return s, rows.Err()
}

func (r *SaleRepo) FindByClientRef(ctx context.Context, tenantID uuid.UUID, clientRef string) (*domain.Sale, error) {
	s, err := scanSale(q(ctx, r.pool).QueryRow(ctx,
		`SELECT `+saleCols+saleJoins+` WHERE s.tenant_id=$1 AND s.client_ref=$2`, tenantID, clientRef))
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, tenantID, s.ID) // muat ulang beserta items
}

func (r *SaleRepo) List(ctx context.Context, tenantID uuid.UUID, f domain.SaleFilter) ([]domain.Sale, int64, error) {
	where := ` WHERE s.tenant_id=$1`
	args := []any{tenantID}
	if f.Search != "" {
		args = append(args, "%"+f.Search+"%")
		where += ` AND (s.invoice_no ILIKE $` + itoa(len(args)) + ` OR c.name ILIKE $` + itoa(len(args)) + `)`
	}
	if f.CustomerID != nil {
		args = append(args, *f.CustomerID)
		where += ` AND s.customer_id=$` + itoa(len(args))
	}
	if f.DateFrom != nil {
		args = append(args, *f.DateFrom)
		where += ` AND s.created_at >= $` + itoa(len(args))
	}
	if f.DateTo != nil {
		args = append(args, *f.DateTo)
		where += ` AND s.created_at < $` + itoa(len(args))
	}

	var total int64
	if err := q(ctx, r.pool).QueryRow(ctx,
		`SELECT COUNT(*)`+saleJoins+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sql := `SELECT ` + saleCols + saleJoins + where +
		` ORDER BY s.created_at DESC LIMIT ` + itoa(f.PerPage) + ` OFFSET ` + itoa(f.Offset())
	rows, err := q(ctx, r.pool).Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Sale
	for rows.Next() {
		s, err := scanSale(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *s)
	}
	return out, total, rows.Err()
}
