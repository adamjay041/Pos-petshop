package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func FromUser(u *domain.User) UserResponse {
	return UserResponse{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, IsActive: u.IsActive, CreatedAt: u.CreatedAt}
}

func FromUsers(us []domain.User) []UserResponse {
	out := make([]UserResponse, 0, len(us))
	for i := range us {
		out = append(out, FromUser(&us[i]))
	}
	return out
}

type CustomerResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Phone        string    `json:"phone"`
	Email        string    `json:"email"`
	Address      string    `json:"address"`
	NotifConsent bool      `json:"notif_consent"`
	PetCount     int       `json:"pet_count"`
	CreatedAt    time.Time `json:"created_at"`
}

func FromCustomer(c *domain.Customer) CustomerResponse {
	return CustomerResponse{ID: c.ID, Name: c.Name, Phone: c.Phone, Email: c.Email,
		Address: c.Address, NotifConsent: c.NotifConsent, PetCount: c.PetCount, CreatedAt: c.CreatedAt}
}

func FromCustomers(cs []domain.Customer) []CustomerResponse {
	out := make([]CustomerResponse, 0, len(cs))
	for i := range cs {
		out = append(out, FromCustomer(&cs[i]))
	}
	return out
}

type PetResponse struct {
	ID         uuid.UUID  `json:"id"`
	CustomerID uuid.UUID  `json:"customer_id"`
	Name       string     `json:"name"`
	Species    string     `json:"species"`
	Breed      string     `json:"breed"`
	Gender     string     `json:"gender"`
	Color      string     `json:"color"`
	BirthDate  *time.Time `json:"birth_date"`
	WeightKg   *float64   `json:"weight_kg"`
	Notes      string     `json:"notes"`
	MemberCode string     `json:"member_code"`
}

func FromPet(p *domain.Pet) PetResponse {
	return PetResponse{ID: p.ID, CustomerID: p.CustomerID, Name: p.Name, Species: p.Species,
		Breed: p.Breed, Gender: p.Gender, Color: p.Color, BirthDate: p.BirthDate, WeightKg: p.WeightKg,
		Notes: p.Notes, MemberCode: p.MemberCode}
}

func FromPets(ps []domain.Pet) []PetResponse {
	out := make([]PetResponse, 0, len(ps))
	for i := range ps {
		out = append(out, FromPet(&ps[i]))
	}
	return out
}

type ServiceResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Price           int64     `json:"price"`
	DurationMinutes int       `json:"duration_minutes"`
	IsActive        bool      `json:"is_active"`
}

func FromService(s *domain.Service) ServiceResponse {
	return ServiceResponse{ID: s.ID, Name: s.Name, Description: s.Description,
		Price: s.Price, DurationMinutes: s.DurationMinutes, IsActive: s.IsActive}
}

func FromServices(ss []domain.Service) []ServiceResponse {
	out := make([]ServiceResponse, 0, len(ss))
	for i := range ss {
		out = append(out, FromService(&ss[i]))
	}
	return out
}

type ProductResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	SKU       string    `json:"sku"`
	Category  string    `json:"category"`
	Price     int64     `json:"price"`
	CostPrice int64     `json:"cost_price"`
	Stock     int       `json:"stock"`
	MinStock  int       `json:"min_stock"`
	Unit      string    `json:"unit"`
	IsActive  bool      `json:"is_active"`
	LowStock  bool      `json:"low_stock"`
}

func FromProduct(p *domain.Product) ProductResponse {
	return ProductResponse{ID: p.ID, Name: p.Name, SKU: p.SKU, Category: p.Category, Price: p.Price,
		CostPrice: p.CostPrice, Stock: p.Stock, MinStock: p.MinStock, Unit: p.Unit, IsActive: p.IsActive,
		LowStock: p.Stock <= p.MinStock}
}

func FromProducts(ps []domain.Product) []ProductResponse {
	out := make([]ProductResponse, 0, len(ps))
	for i := range ps {
		out = append(out, FromProduct(&ps[i]))
	}
	return out
}

type StockMovementResponse struct {
	ID            uuid.UUID `json:"id"`
	ProductID     uuid.UUID `json:"product_id"`
	ProductName   string    `json:"product_name"`
	Type          string    `json:"type"`
	Quantity      int       `json:"quantity"`
	Notes         string    `json:"notes"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

func FromMovements(ms []domain.StockMovement) []StockMovementResponse {
	out := make([]StockMovementResponse, 0, len(ms))
	for i := range ms {
		m := &ms[i]
		out = append(out, StockMovementResponse{ID: m.ID, ProductID: m.ProductID, ProductName: m.ProductName,
			Type: m.Type, Quantity: m.Quantity, Notes: m.Notes, CreatedByName: m.CreatedByName, CreatedAt: m.CreatedAt})
	}
	return out
}

type PromoResponse struct {
	ID                uuid.UUID   `json:"id"`
	Name              string      `json:"name"`
	Description       string      `json:"description"`
	Type              string      `json:"type"`
	Value             int64       `json:"value"`
	AppliesTo         string      `json:"applies_to"`
	CategoryFilter    string      `json:"category_filter"`
	MinPurchaseAmount int64       `json:"min_purchase_amount"`
	MaxDiscount       *int64      `json:"max_discount"`
	StartDate         time.Time   `json:"start_date"`
	EndDate           time.Time   `json:"end_date"`
	IsActive          bool        `json:"is_active"`
	IsStackable       bool        `json:"is_stackable"`
	ProductIDs        []uuid.UUID `json:"product_ids"`
}

func FromPromo(p *domain.Promo) PromoResponse {
	return PromoResponse{ID: p.ID, Name: p.Name, Description: p.Description, Type: p.Type, Value: p.Value,
		AppliesTo: p.AppliesTo, CategoryFilter: p.CategoryFilter, MinPurchaseAmount: p.MinPurchaseAmount,
		MaxDiscount: p.MaxDiscount, StartDate: p.StartDate, EndDate: p.EndDate,
		IsActive: p.IsActive, IsStackable: p.IsStackable, ProductIDs: p.ProductIDs}
}

func FromPromos(ps []domain.Promo) []PromoResponse {
	out := make([]PromoResponse, 0, len(ps))
	for i := range ps {
		out = append(out, FromPromo(&ps[i]))
	}
	return out
}

type MembershipTypeResponse struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	ServiceID       *uuid.UUID `json:"service_id"`
	ServiceName     string     `json:"service_name"`
	TotalSessions   int        `json:"total_sessions"`
	Price           int64      `json:"price"`
	NormalPrice     int64      `json:"normal_price"` // total_sessions × harga service
	Savings         int64      `json:"savings"`
	ValidityDays    int        `json:"validity_days"`
	DiscountPercent int        `json:"discount_percent"`
	FreePickup      bool       `json:"free_pickup"`
	IsActive        bool       `json:"is_active"`
}

func FromMembershipType(t *domain.MembershipType) MembershipTypeResponse {
	var normal, savings int64
	if t.ServiceID != nil {
		normal = int64(t.TotalSessions) * t.ServicePrice
		savings = normal - t.Price
	}
	return MembershipTypeResponse{ID: t.ID, Name: t.Name, Description: t.Description,
		ServiceID: t.ServiceID, ServiceName: t.ServiceName, TotalSessions: t.TotalSessions,
		Price: t.Price, NormalPrice: normal, Savings: savings,
		ValidityDays: t.ValidityDays, DiscountPercent: t.DiscountPercent, FreePickup: t.FreePickup,
		IsActive: t.IsActive}
}

func FromMembershipTypes(ts []domain.MembershipType) []MembershipTypeResponse {
	out := make([]MembershipTypeResponse, 0, len(ts))
	for i := range ts {
		out = append(out, FromMembershipType(&ts[i]))
	}
	return out
}

type CustomerMembershipResponse struct {
	ID                uuid.UUID  `json:"id"`
	CustomerID        uuid.UUID  `json:"customer_id"`
	CustomerName      string     `json:"customer_name"`
	TypeName          string     `json:"type_name"`
	ServiceID         *uuid.UUID `json:"service_id"`
	ServiceName       string     `json:"service_name"`
	TotalSessions     int        `json:"total_sessions"`
	RemainingSessions int        `json:"remaining_sessions"`
	UsedSessions      int        `json:"used_sessions"`
	PricePaid         int64      `json:"price_paid"`
	PurchasedAt       time.Time  `json:"purchased_at"`
	ExpiresAt         time.Time  `json:"expires_at"`
	DaysRemaining     int        `json:"days_remaining"`
	DiscountPercent   int        `json:"discount_percent"`
	FreePickup        bool       `json:"free_pickup"`
	Status            string     `json:"status"`
}

func FromCustomerMembership(m *domain.CustomerMembership) CustomerMembershipResponse {
	days := int(time.Until(m.ExpiresAt).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return CustomerMembershipResponse{ID: m.ID, CustomerID: m.CustomerID, CustomerName: m.CustomerName,
		TypeName: m.TypeName, ServiceID: m.ServiceID, ServiceName: m.ServiceName,
		TotalSessions: m.TotalSessions, RemainingSessions: m.RemainingSessions,
		UsedSessions: m.TotalSessions - m.RemainingSessions, PricePaid: m.PricePaid,
		PurchasedAt: m.PurchasedAt, ExpiresAt: m.ExpiresAt, DaysRemaining: days,
		DiscountPercent: m.DiscountPercent, FreePickup: m.FreePickup, Status: m.Status}
}

func FromCustomerMemberships(ms []domain.CustomerMembership) []CustomerMembershipResponse {
	out := make([]CustomerMembershipResponse, 0, len(ms))
	for i := range ms {
		out = append(out, FromCustomerMembership(&ms[i]))
	}
	return out
}

type AppointmentResponse struct {
	ID              uuid.UUID  `json:"id"`
	CustomerID      uuid.UUID  `json:"customer_id"`
	CustomerName    string     `json:"customer_name"`
	CustomerPhone   string     `json:"customer_phone"`
	PetID           uuid.UUID  `json:"pet_id"`
	PetName         string     `json:"pet_name"`
	PetSpecies      string     `json:"pet_species"`
	ServiceID       uuid.UUID  `json:"service_id"`
	ServiceName     string     `json:"service_name"`
	MembershipID    *uuid.UUID `json:"membership_id"`
	GroomerID       *uuid.UUID `json:"groomer_id"`
	GroomerName     string     `json:"groomer_name"`
	ScheduledAt     time.Time  `json:"scheduled_at"`
	EndTime         time.Time  `json:"end_time"`
	DurationMinutes int        `json:"duration_minutes"`
	Status          string     `json:"status"`
	PriceSnapshot   int64      `json:"price_snapshot"`
	IsReward        bool       `json:"is_reward"`
	IsMembership    bool       `json:"is_membership"`
	Notes           string     `json:"notes"`
	CancelReason    string     `json:"cancel_reason"`
	ContactedAt     *time.Time `json:"contacted_at"`
}

func FromAppointment(a *domain.Appointment) AppointmentResponse {
	return AppointmentResponse{ID: a.ID, CustomerID: a.CustomerID, CustomerName: a.CustomerName,
		CustomerPhone: a.CustomerPhone, PetID: a.PetID, PetName: a.PetName, PetSpecies: a.PetSpecies,
		ServiceID: a.ServiceID, ServiceName: a.ServiceName, MembershipID: a.MembershipID,
		GroomerID: a.GroomerID, GroomerName: a.GroomerName, ScheduledAt: a.ScheduledAt,
		EndTime: a.ScheduledAt.Add(time.Duration(a.DurationMinutes) * time.Minute),
		DurationMinutes: a.DurationMinutes, Status: a.Status, PriceSnapshot: a.PriceSnapshot,
		IsReward: a.IsReward, IsMembership: a.MembershipID != nil, Notes: a.Notes,
		CancelReason: a.CancelReason, ContactedAt: a.ContactedAt}
}

func FromAppointments(as []domain.Appointment) []AppointmentResponse {
	out := make([]AppointmentResponse, 0, len(as))
	for i := range as {
		out = append(out, FromAppointment(&as[i]))
	}
	return out
}

type SaleItemResponse struct {
	ID        uuid.UUID  `json:"id"`
	ItemType  string     `json:"item_type"` // 'product' | 'service'
	ProductID *uuid.UUID `json:"product_id"`
	ServiceID *uuid.UUID `json:"service_id"`
	ItemName  string     `json:"item_name"`
	UnitPrice int64      `json:"unit_price"`
	Quantity  int        `json:"quantity"`
	Subtotal  int64      `json:"subtotal"`
}

type SaleResponse struct {
	ID             uuid.UUID          `json:"id"`
	InvoiceNo      string             `json:"invoice_no"`
	CustomerID     *uuid.UUID         `json:"customer_id"`
	CustomerName   string             `json:"customer_name"`
	PetID          *uuid.UUID         `json:"pet_id"`
	PetName        string             `json:"pet_name"`
	Subtotal       int64              `json:"subtotal"`
	Discount       int64              `json:"discount"`
	MemberDiscount int64              `json:"member_discount"`
	Total          int64              `json:"total"`
	PaidAmount     int64              `json:"paid_amount"`
	ChangeAmount   int64              `json:"change_amount"`
	PaymentMethod  string             `json:"payment_method"`
	Notes          string             `json:"notes"`
	CashierName    string             `json:"cashier_name"`
	CreatedAt      time.Time          `json:"created_at"`
	Items          []SaleItemResponse `json:"items"`
}

func FromSale(s *domain.Sale) SaleResponse {
	items := make([]SaleItemResponse, 0, len(s.Items))
	for i := range s.Items {
		it := &s.Items[i]
		items = append(items, SaleItemResponse{ID: it.ID, ItemType: it.ItemType, ProductID: it.ProductID,
			ServiceID: it.ServiceID, ItemName: it.ItemName,
			UnitPrice: it.UnitPrice, Quantity: it.Quantity, Subtotal: it.Subtotal})
	}
	return SaleResponse{ID: s.ID, InvoiceNo: s.InvoiceNo, CustomerID: s.CustomerID, CustomerName: s.CustomerName,
		PetID: s.PetID, PetName: s.PetName, Subtotal: s.Subtotal, Discount: s.Discount,
		MemberDiscount: s.MemberDiscount, Total: s.Total,
		PaidAmount: s.PaidAmount, ChangeAmount: s.ChangeAmount, PaymentMethod: s.PaymentMethod,
		Notes: s.Notes, CashierName: s.CashierName, CreatedAt: s.CreatedAt, Items: items}
}

func FromSales(ss []domain.Sale) []SaleResponse {
	out := make([]SaleResponse, 0, len(ss))
	for i := range ss {
		out = append(out, FromSale(&ss[i]))
	}
	return out
}

// MemberScanResponse — hasil scan barcode kartu member kucing di kasir,
// termasuk benefit membership aktif (diskon transaksi, free antar jemput, sisa sesi).
type MemberScanResponse struct {
	Pet         PetResponse                  `json:"pet"`
	Customer    CustomerResponse             `json:"customer"`
	Memberships []CustomerMembershipResponse `json:"memberships"`
}
