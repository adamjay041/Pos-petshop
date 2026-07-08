// Package dto berisi request/response structs untuk JSON binding.
package dto

import "time"

type LoginRequest struct {
	Tenant   string `json:"tenant" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required,oneof=owner cashier groomer"`
}

type UpdateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=owner cashier groomer"`
	IsActive *bool  `json:"is_active" binding:"required"`
}

type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=6"`
}

type CustomerRequest struct {
	Name         string `json:"name" binding:"required"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Address      string `json:"address"`
	NotifConsent bool   `json:"notif_consent"`
}

type PetRequest struct {
	Name      string     `json:"name" binding:"required"`
	Species   string     `json:"species" binding:"required"`
	Breed     string     `json:"breed"`
	Gender    string     `json:"gender"`
	Color     string     `json:"color"`
	BirthDate *time.Time `json:"birth_date"`
	WeightKg  *float64   `json:"weight_kg"`
	Notes     string     `json:"notes"`
}

type ServiceRequest struct {
	Name            string `json:"name" binding:"required"`
	Description     string `json:"description"`
	Price           int64  `json:"price"`
	DurationMinutes int    `json:"duration_minutes" binding:"required,min=1"`
	IsActive        *bool  `json:"is_active"`
}

type ProductRequest struct {
	Name      string `json:"name" binding:"required"`
	SKU       string `json:"sku"`
	Category  string `json:"category"`
	Price     int64  `json:"price"`
	CostPrice int64  `json:"cost_price"`
	Stock     int    `json:"stock"`
	MinStock  int    `json:"min_stock"`
	Unit      string `json:"unit"`
	IsActive  *bool  `json:"is_active"`
}

type StockMovementRequest struct {
	Type     string `json:"type" binding:"required"`     // purchase|sale|adjustment|damaged|return
	Quantity int    `json:"quantity" binding:"required"` // positif = masuk, negatif = keluar
	Notes    string `json:"notes"`
}

type PromoRequest struct {
	Name              string    `json:"name" binding:"required"`
	Description       string    `json:"description"`
	Type              string    `json:"type" binding:"required"`
	Value             int64     `json:"value" binding:"required"`
	AppliesTo         string    `json:"applies_to"`
	CategoryFilter    string    `json:"category_filter"`
	MinPurchaseAmount int64     `json:"min_purchase_amount"`
	MaxDiscount       *int64    `json:"max_discount"`
	StartDate         time.Time `json:"start_date" binding:"required"`
	EndDate           time.Time `json:"end_date" binding:"required"`
	IsActive          *bool     `json:"is_active"`
	IsStackable       bool      `json:"is_stackable"`
	ProductIDs        []string  `json:"product_ids"`
}

type MembershipTypeRequest struct {
	Name            string  `json:"name" binding:"required"`
	Description     string  `json:"description"`
	ServiceID       *string `json:"service_id"` // opsional — kosong berarti tanpa paket sesi grooming
	TotalSessions   int     `json:"total_sessions"`
	Price           int64   `json:"price"`
	ValidityDays    int     `json:"validity_days" binding:"required,min=1"`
	DiscountPercent int     `json:"discount_percent" binding:"min=0,max=100"`
	FreePickup      bool    `json:"free_pickup"`
	IsActive        *bool   `json:"is_active"`
}

type SellMembershipRequest struct {
	MembershipTypeID string `json:"membership_type_id" binding:"required,uuid"`
}

type AppointmentRequest struct {
	CustomerID   string    `json:"customer_id" binding:"required,uuid"`
	PetID        string    `json:"pet_id" binding:"required,uuid"`
	ServiceID    string    `json:"service_id" binding:"required,uuid"`
	MembershipID *string   `json:"membership_id"`
	GroomerID    *string   `json:"groomer_id"`
	ScheduledAt  time.Time `json:"scheduled_at" binding:"required"`
	UseReward    bool      `json:"use_reward"`
	Notes        string    `json:"notes"`
}

type RescheduleRequest struct {
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	GroomerID   *string   `json:"groomer_id"`
	Notes       string    `json:"notes"`
}

type StatusRequest struct {
	Status       string `json:"status" binding:"required"`
	CancelReason string `json:"cancel_reason"`
}

type CheckoutItemRequest struct {
	Type      string `json:"type" binding:"omitempty,oneof=product service"` // default: product
	ProductID string `json:"product_id" binding:"omitempty,uuid"`
	ServiceID string `json:"service_id" binding:"omitempty,uuid"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CheckoutRequest struct {
	CustomerID    *string               `json:"customer_id"`
	PetID         *string               `json:"pet_id"`
	Items         []CheckoutItemRequest `json:"items" binding:"required,min=1,dive"`
	Discount      int64                 `json:"discount"`
	PaymentMethod string                `json:"payment_method" binding:"required"`
	PaidAmount    int64                 `json:"paid_amount" binding:"required"`
	Notes         string                `json:"notes"`
	ClientRef     string                `json:"client_ref" binding:"omitempty,max=64"` // idempotency key transaksi offline
}

type GroomingRewardRequest struct {
	Enabled   bool `json:"enabled"`
	Threshold int  `json:"threshold" binding:"required,min=1,max=100"`
}
