package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	Email     string
	Password  string // bcrypt hash
	Role      string // 'owner' | 'cashier' | 'groomer'
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64 // access token TTL in seconds
}

type TokenClaims struct {
	UserID   uuid.UUID
	TenantID uuid.UUID
	Role     string
}

// TokenService is implemented in infrastructure (JWT).
type TokenService interface {
	IssueAccess(claims TokenClaims) (token string, ttlSeconds int64, err error)
	IssueRefresh(claims TokenClaims) (token string, expiresAt time.Time, err error)
	VerifyAccess(token string) (*TokenClaims, error)
	VerifyRefresh(token string) (*TokenClaims, error)
}

type RefreshToken struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type UserRepository interface {
	FindByEmail(ctx context.Context, tenantSlug, email string) (*User, error)
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*User, error)
	List(ctx context.Context, tenantID uuid.UUID, role string) ([]User, error)
	// ListAll mengembalikan semua user termasuk yang nonaktif (untuk manajemen karyawan).
	ListAll(ctx context.Context, tenantID uuid.UUID) ([]User, error)
	Create(ctx context.Context, u *User) error
	// Update mengubah name, role, is_active (bukan email/password).
	Update(ctx context.Context, u *User) error
	UpdatePassword(ctx context.Context, tenantID, id uuid.UUID, passwordHash string) error
	CountByTenant(ctx context.Context, tenantID uuid.UUID) (int, error)
	CountActiveOwners(ctx context.Context, tenantID uuid.UUID) (int, error)
}

// Role constants — RBAC: owner = akses penuh, cashier/groomer = operasional.
const (
	RoleOwner   = "owner"
	RoleCashier = "cashier"
	RoleGroomer = "groomer"
)

func ValidRole(r string) bool {
	return r == RoleOwner || r == RoleCashier || r == RoleGroomer
}

type RefreshTokenRepository interface {
	Store(ctx context.Context, rt *RefreshToken) error
	FindValid(ctx context.Context, userID uuid.UUID, tokenHash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

type Tenant struct {
	ID       uuid.UUID
	Name     string
	Slug     string
	IsActive bool
}

type TenantRepository interface {
	FindBySlug(ctx context.Context, slug string) (*Tenant, error)
}
