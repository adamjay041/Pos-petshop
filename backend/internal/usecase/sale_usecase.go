package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type CheckoutItem struct {
	Type      string // 'product' | 'service'
	ProductID *uuid.UUID
	ServiceID *uuid.UUID
	Quantity  int
}

type CheckoutCommand struct {
	CustomerID    *uuid.UUID
	PetID         *uuid.UUID
	Items         []CheckoutItem
	Discount      int64
	PaymentMethod string // 'cash' | 'qris' | 'transfer'
	PaidAmount    int64
	Notes         string
	// ClientRef — idempotency key dari client (transaksi offline yang di-retry).
	// Kalau sale dengan ref sama sudah ada, checkout mengembalikan sale itu
	// tanpa mencatat ulang / memotong stok lagi.
	ClientRef string
}

var validPaymentMethods = map[string]bool{"cash": true, "qris": true, "transfer": true}

type SaleUsecase struct {
	saleRepo     domain.SaleRepository
	productRepo  domain.ProductRepository
	serviceRepo  domain.ServiceRepository
	movementRepo domain.StockMovementRepository
	customerRepo domain.CustomerRepository
	petRepo      domain.PetRepository
	memberRepo   domain.CustomerMembershipRepository
	txManager    domain.TxManager
}

func NewSaleUsecase(s domain.SaleRepository, p domain.ProductRepository, svc domain.ServiceRepository,
	m domain.StockMovementRepository, c domain.CustomerRepository, pet domain.PetRepository,
	cm domain.CustomerMembershipRepository, tx domain.TxManager) *SaleUsecase {
	return &SaleUsecase{saleRepo: s, productRepo: p, serviceRepo: svc, movementRepo: m,
		customerRepo: c, petRepo: pet, memberRepo: cm, txManager: tx}
}

// Checkout memproses transaksi kasir: produk + layanan, snapshot harga,
// potong stok (produk saja), dan diskon member otomatis dari membership aktif.
func (u *SaleUsecase) Checkout(ctx context.Context, cmd CheckoutCommand) (*domain.Sale, error) {
	tenantID := domain.TenantFromCtx(ctx)
	userID := domain.UserFromCtx(ctx)

	if len(cmd.Items) == 0 {
		return nil, fmt.Errorf("SaleUsecase.Checkout: keranjang kosong: %w", domain.ErrInvalidInput)
	}
	for _, it := range cmd.Items {
		if it.Quantity <= 0 {
			return nil, fmt.Errorf("SaleUsecase.Checkout: quantity harus > 0: %w", domain.ErrInvalidInput)
		}
		switch it.Type {
		case domain.SaleItemProduct:
			if it.ProductID == nil {
				return nil, fmt.Errorf("SaleUsecase.Checkout: product_id wajib: %w", domain.ErrInvalidInput)
			}
		case domain.SaleItemService:
			if it.ServiceID == nil {
				return nil, fmt.Errorf("SaleUsecase.Checkout: service_id wajib: %w", domain.ErrInvalidInput)
			}
		default:
			return nil, fmt.Errorf("SaleUsecase.Checkout: tipe item tidak valid: %w", domain.ErrInvalidInput)
		}
	}
	if !validPaymentMethods[cmd.PaymentMethod] {
		return nil, fmt.Errorf("SaleUsecase.Checkout: metode pembayaran tidak valid: %w", domain.ErrInvalidInput)
	}
	if cmd.Discount < 0 {
		return nil, fmt.Errorf("SaleUsecase.Checkout: diskon tidak valid: %w", domain.ErrInvalidInput)
	}
	if len(cmd.ClientRef) > 64 {
		return nil, fmt.Errorf("SaleUsecase.Checkout: client_ref terlalu panjang: %w", domain.ErrInvalidInput)
	}

	// Idempotency: request yang sama pernah berhasil → kembalikan hasil lama.
	if cmd.ClientRef != "" {
		if existing, err := u.saleRepo.FindByClientRef(ctx, tenantID, cmd.ClientRef); err == nil {
			return existing, nil
		}
	}

	// Kartu member: scan barcode kartu → pet → otomatis terhubung ke pemiliknya.
	if cmd.PetID != nil {
		pet, err := u.petRepo.FindByID(ctx, tenantID, *cmd.PetID)
		if err != nil {
			return nil, fmt.Errorf("SaleUsecase.Checkout: pet: %w", err)
		}
		if cmd.CustomerID == nil {
			cmd.CustomerID = &pet.CustomerID
		}
	}
	if cmd.CustomerID != nil {
		if _, err := u.customerRepo.FindByID(ctx, tenantID, *cmd.CustomerID); err != nil {
			return nil, fmt.Errorf("SaleUsecase.Checkout: customer: %w", err)
		}
	}

	sale := &domain.Sale{
		ID:            uuid.New(),
		TenantID:      tenantID,
		CustomerID:    cmd.CustomerID,
		PetID:         cmd.PetID,
		Discount:      cmd.Discount,
		PaymentMethod: cmd.PaymentMethod,
		PaidAmount:    cmd.PaidAmount,
		Notes:         cmd.Notes,
		ClientRef:     cmd.ClientRef,
		CreatedBy:     userID,
	}

	err := u.txManager.WithTx(ctx, func(txCtx context.Context) error {
		var subtotal int64
		for _, it := range cmd.Items {
			item := domain.SaleItem{
				ID:       uuid.New(),
				TenantID: tenantID,
				SaleID:   sale.ID,
				ItemType: it.Type,
				Quantity: it.Quantity,
			}
			switch it.Type {
			case domain.SaleItemProduct:
				p, err := u.productRepo.FindByID(txCtx, tenantID, *it.ProductID)
				if err != nil {
					return fmt.Errorf("produk: %w", err)
				}
				if !p.IsActive {
					return fmt.Errorf("produk %s tidak aktif: %w", p.Name, domain.ErrInvalidInput)
				}
				if err := u.productRepo.AdjustStock(txCtx, tenantID, p.ID, -it.Quantity); err != nil {
					return fmt.Errorf("stok %s: %w", p.Name, err)
				}
				if err := u.movementRepo.Create(txCtx, &domain.StockMovement{
					ID:          uuid.New(),
					TenantID:    tenantID,
					ProductID:   p.ID,
					Type:        "sale",
					Quantity:    -it.Quantity,
					Notes:       "Penjualan kasir",
					ReferenceID: &sale.ID,
					CreatedBy:   userID,
				}); err != nil {
					return err
				}
				item.ProductID = &p.ID
				item.ItemName = p.Name  // snapshot
				item.UnitPrice = p.Price // snapshot
			case domain.SaleItemService:
				s, err := u.serviceRepo.FindByID(txCtx, tenantID, *it.ServiceID)
				if err != nil {
					return fmt.Errorf("layanan: %w", err)
				}
				if !s.IsActive {
					return fmt.Errorf("layanan %s tidak aktif: %w", s.Name, domain.ErrInvalidInput)
				}
				item.ServiceID = &s.ID
				item.ItemName = s.Name  // snapshot
				item.UnitPrice = s.Price // snapshot
			}
			item.Subtotal = item.UnitPrice * int64(it.Quantity)
			subtotal += item.Subtotal
			sale.Items = append(sale.Items, item)
		}

		if cmd.Discount > subtotal {
			return fmt.Errorf("diskon melebihi subtotal: %w", domain.ErrInvalidInput)
		}
		sale.Subtotal = subtotal

		// Diskon member otomatis: ambil % terbesar dari membership aktif customer.
		if sale.CustomerID != nil {
			memberships, err := u.memberRepo.ListByCustomer(txCtx, tenantID, *sale.CustomerID, true)
			if err != nil {
				return fmt.Errorf("membership: %w", err)
			}
			best := -1
			for i := range memberships {
				if memberships[i].DiscountPercent > 0 &&
					(best < 0 || memberships[i].DiscountPercent > memberships[best].DiscountPercent) {
					best = i
				}
			}
			if best >= 0 {
				md := subtotal * int64(memberships[best].DiscountPercent) / 100
				if max := subtotal - cmd.Discount; md > max {
					md = max // diskon total tidak boleh melebihi subtotal
				}
				sale.MemberDiscount = md
				sale.MembershipID = &memberships[best].ID
			}
		}

		sale.Total = subtotal - sale.Discount - sale.MemberDiscount
		if cmd.PaidAmount < sale.Total {
			return fmt.Errorf("pembayaran kurang dari total: %w", domain.ErrInvalidInput)
		}
		sale.ChangeAmount = cmd.PaidAmount - sale.Total

		n, err := u.saleRepo.CountToday(txCtx, tenantID)
		if err != nil {
			return err
		}
		sale.InvoiceNo = fmt.Sprintf("INV-%s-%04d", time.Now().Format("20060102"), n+1)

		return u.saleRepo.Create(txCtx, sale)
	})
	if err != nil {
		// Race: dua retry dengan client_ref sama masuk bersamaan — transaksi ini
		// kalah unique index, tapi transaksi kembarannya sudah berhasil tercatat.
		if cmd.ClientRef != "" && errors.Is(err, domain.ErrConflict) {
			if existing, ferr := u.saleRepo.FindByClientRef(ctx, tenantID, cmd.ClientRef); ferr == nil {
				return existing, nil
			}
		}
		return nil, fmt.Errorf("SaleUsecase.Checkout: %w", err)
	}

	created, err := u.saleRepo.FindByID(ctx, tenantID, sale.ID)
	if err != nil {
		return nil, fmt.Errorf("SaleUsecase.Checkout: reload: %w", err)
	}
	return created, nil
}

func (u *SaleUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.Sale, error) {
	s, err := u.saleRepo.FindByID(ctx, domain.TenantFromCtx(ctx), id)
	if err != nil {
		return nil, fmt.Errorf("SaleUsecase.Get: %w", err)
	}
	return s, nil
}

func (u *SaleUsecase) List(ctx context.Context, f domain.SaleFilter) ([]domain.Sale, int64, error) {
	f.Normalize()
	items, total, err := u.saleRepo.List(ctx, domain.TenantFromCtx(ctx), f)
	if err != nil {
		return nil, 0, fmt.Errorf("SaleUsecase.List: %w", err)
	}
	return items, total, nil
}
