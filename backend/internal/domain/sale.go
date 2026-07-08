package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Sale struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	InvoiceNo      string
	CustomerID     *uuid.UUID
	PetID          *uuid.UUID
	Subtotal       int64
	Discount       int64 // diskon manual dari kasir
	MemberDiscount int64 // diskon otomatis dari benefit membership aktif
	MembershipID   *uuid.UUID
	Total          int64
	PaidAmount     int64
	ChangeAmount   int64
	PaymentMethod  string // 'cash' | 'qris' | 'transfer'
	Notes          string
	ClientRef      string // idempotency key dari client (transaksi offline) — kosong = tidak dipakai
	CreatedBy      uuid.UUID
	CreatedAt      time.Time

	CustomerName string // joined
	PetName      string // joined
	CashierName  string // joined
	Items        []SaleItem
}

const (
	SaleItemProduct = "product"
	SaleItemService = "service"
)

type SaleItem struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	SaleID    uuid.UUID
	ItemType  string     // 'product' | 'service'
	ProductID *uuid.UUID // terisi jika item_type = product
	ServiceID *uuid.UUID // terisi jika item_type = service
	ItemName  string     // snapshot nama produk/layanan saat transaksi
	UnitPrice int64      // snapshot harga saat transaksi
	Quantity  int
	Subtotal  int64
}

type SaleFilter struct {
	Search     string // invoice no / nama customer
	CustomerID *uuid.UUID
	DateFrom   *time.Time
	DateTo     *time.Time
	Pagination
}

type SaleRepository interface {
	// Create menyimpan sale beserta items-nya (panggil di dalam transaksi).
	Create(ctx context.Context, s *Sale) error
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Sale, error)
	// FindByClientRef untuk idempotency transaksi offline (ErrNotFound jika belum ada).
	FindByClientRef(ctx context.Context, tenantID uuid.UUID, clientRef string) (*Sale, error)
	List(ctx context.Context, tenantID uuid.UUID, f SaleFilter) ([]Sale, int64, error)
	// CountToday menghitung transaksi hari ini (untuk nomor invoice berurutan).
	CountToday(ctx context.Context, tenantID uuid.UUID) (int64, error)
}
