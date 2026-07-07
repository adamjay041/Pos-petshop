package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/petshot/pos-backend/internal/domain"
)

type AuthUsecase struct {
	userRepo    domain.UserRepository
	refreshRepo domain.RefreshTokenRepository
	tokenSvc    domain.TokenService
}

func NewAuthUsecase(u domain.UserRepository, r domain.RefreshTokenRepository, t domain.TokenService) *AuthUsecase {
	return &AuthUsecase{userRepo: u, refreshRepo: r, tokenSvc: t}
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (u *AuthUsecase) Login(ctx context.Context, tenantSlug, email, password string) (*domain.TokenPair, *domain.User, error) {
	user, err := u.userRepo.FindByEmail(ctx, tenantSlug, email)
	if err != nil {
		return nil, nil, fmt.Errorf("AuthUsecase.Login: %w", domain.ErrUnauthorized)
	}
	if !user.IsActive {
		return nil, nil, fmt.Errorf("AuthUsecase.Login: inactive user: %w", domain.ErrUnauthorized)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, nil, fmt.Errorf("AuthUsecase.Login: %w", domain.ErrUnauthorized)
	}

	pair, err := u.issuePair(ctx, user)
	if err != nil {
		return nil, nil, fmt.Errorf("AuthUsecase.Login: %w", err)
	}
	return pair, user, nil
}

func (u *AuthUsecase) issuePair(ctx context.Context, user *domain.User) (*domain.TokenPair, error) {
	claims := domain.TokenClaims{UserID: user.ID, TenantID: user.TenantID, Role: user.Role}
	access, ttl, err := u.tokenSvc.IssueAccess(claims)
	if err != nil {
		return nil, fmt.Errorf("issue access: %w", err)
	}
	refresh, expiresAt, err := u.tokenSvc.IssueRefresh(claims)
	if err != nil {
		return nil, fmt.Errorf("issue refresh: %w", err)
	}
	if err := u.refreshRepo.Store(ctx, &domain.RefreshToken{
		ID:        uuid.New(),
		TenantID:  user.TenantID,
		UserID:    user.ID,
		TokenHash: hashToken(refresh),
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, fmt.Errorf("store refresh: %w", err)
	}
	return &domain.TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: ttl}, nil
}

func (u *AuthUsecase) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
	claims, err := u.tokenSvc.VerifyRefresh(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.Refresh: %w", domain.ErrUnauthorized)
	}
	stored, err := u.refreshRepo.FindValid(ctx, claims.UserID, hashToken(refreshToken))
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.Refresh: %w", domain.ErrUnauthorized)
	}
	// Rotate: revoke old token, issue new pair
	if err := u.refreshRepo.Revoke(ctx, stored.ID); err != nil {
		return nil, fmt.Errorf("AuthUsecase.Refresh: revoke: %w", err)
	}
	user, err := u.userRepo.FindByID(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.Refresh: %w", domain.ErrUnauthorized)
	}
	if !user.IsActive {
		return nil, fmt.Errorf("AuthUsecase.Refresh: inactive user: %w", domain.ErrUnauthorized)
	}
	pair, err := u.issuePair(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.Refresh: %w", err)
	}
	return pair, nil
}

func (u *AuthUsecase) Logout(ctx context.Context, userID uuid.UUID) error {
	if err := u.refreshRepo.RevokeAllForUser(ctx, userID); err != nil {
		return fmt.Errorf("AuthUsecase.Logout: %w", err)
	}
	return nil
}

func (u *AuthUsecase) Me(ctx context.Context) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, domain.TenantFromCtx(ctx), domain.UserFromCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.Me: %w", err)
	}
	return user, nil
}

func (u *AuthUsecase) ListGroomers(ctx context.Context) ([]domain.User, error) {
	users, err := u.userRepo.List(ctx, domain.TenantFromCtx(ctx), "groomer")
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.ListGroomers: %w", err)
	}
	return users, nil
}

// --- Manajemen karyawan (RBAC: hanya owner, dijaga RequireRole di router) ---

// ListUsers mengembalikan semua karyawan tenant, termasuk yang nonaktif.
func (u *AuthUsecase) ListUsers(ctx context.Context) ([]domain.User, error) {
	users, err := u.userRepo.ListAll(ctx, domain.TenantFromCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.ListUsers: %w", err)
	}
	return users, nil
}

func (u *AuthUsecase) CreateUser(ctx context.Context, name, email, password, role string) (*domain.User, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(email) == "" {
		return nil, fmt.Errorf("AuthUsecase.CreateUser: nama & email wajib diisi: %w", domain.ErrInvalidInput)
	}
	if len(password) < 6 {
		return nil, fmt.Errorf("AuthUsecase.CreateUser: password minimal 6 karakter: %w", domain.ErrInvalidInput)
	}
	if !domain.ValidRole(role) {
		return nil, fmt.Errorf("AuthUsecase.CreateUser: role tidak valid: %w", domain.ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.CreateUser: hash: %w", err)
	}
	user := &domain.User{
		ID:       uuid.New(),
		TenantID: domain.TenantFromCtx(ctx),
		Name:     strings.TrimSpace(name),
		Email:    strings.ToLower(strings.TrimSpace(email)),
		Password: string(hash),
		Role:     role,
		IsActive: true,
	}
	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("AuthUsecase.CreateUser: email sudah terdaftar: %w", err)
	}
	return user, nil
}

// UpdateUser mengubah nama, role, dan status aktif karyawan.
// Guard: tidak bisa menurunkan role / menonaktifkan diri sendiri, dan owner aktif terakhir tidak bisa dihilangkan.
func (u *AuthUsecase) UpdateUser(ctx context.Context, id uuid.UUID, name, role string, isActive bool) (*domain.User, error) {
	tenantID := domain.TenantFromCtx(ctx)
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("AuthUsecase.UpdateUser: nama wajib diisi: %w", domain.ErrInvalidInput)
	}
	if !domain.ValidRole(role) {
		return nil, fmt.Errorf("AuthUsecase.UpdateUser: role tidak valid: %w", domain.ErrInvalidInput)
	}
	existing, err := u.userRepo.FindByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("AuthUsecase.UpdateUser: %w", err)
	}
	self := domain.UserFromCtx(ctx) == id
	if self && (role != existing.Role || !isActive) {
		return nil, fmt.Errorf("AuthUsecase.UpdateUser: tidak bisa mengubah role / menonaktifkan akun sendiri: %w", domain.ErrInvalidInput)
	}
	losingOwner := existing.Role == domain.RoleOwner && existing.IsActive && (role != domain.RoleOwner || !isActive)
	if losingOwner {
		n, err := u.userRepo.CountActiveOwners(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("AuthUsecase.UpdateUser: %w", err)
		}
		if n <= 1 {
			return nil, fmt.Errorf("AuthUsecase.UpdateUser: minimal harus ada 1 owner aktif: %w", domain.ErrInvalidInput)
		}
	}
	existing.Name = strings.TrimSpace(name)
	existing.Role = role
	wasActive := existing.IsActive
	existing.IsActive = isActive
	if err := u.userRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("AuthUsecase.UpdateUser: %w", err)
	}
	// Dinonaktifkan → putus semua sesi (refresh token); access token kedaluwarsa maks 15 menit.
	if wasActive && !isActive {
		if err := u.refreshRepo.RevokeAllForUser(ctx, id); err != nil {
			return nil, fmt.Errorf("AuthUsecase.UpdateUser: revoke sessions: %w", err)
		}
	}
	return existing, nil
}

// ResetPassword mengganti password karyawan dan memutus semua sesinya.
func (u *AuthUsecase) ResetPassword(ctx context.Context, id uuid.UUID, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("AuthUsecase.ResetPassword: password minimal 6 karakter: %w", domain.ErrInvalidInput)
	}
	tenantID := domain.TenantFromCtx(ctx)
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("AuthUsecase.ResetPassword: hash: %w", err)
	}
	if err := u.userRepo.UpdatePassword(ctx, tenantID, id, string(hash)); err != nil {
		return fmt.Errorf("AuthUsecase.ResetPassword: %w", err)
	}
	if err := u.refreshRepo.RevokeAllForUser(ctx, id); err != nil {
		return fmt.Errorf("AuthUsecase.ResetPassword: revoke sessions: %w", err)
	}
	return nil
}

// SeedAdmin creates the default owner account on first run (empty users table).
func (u *AuthUsecase) SeedAdmin(ctx context.Context, tenantID uuid.UUID, name, email, password string) error {
	count, err := u.userRepo.CountByTenant(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("AuthUsecase.SeedAdmin: count: %w", err)
	}
	if count > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("AuthUsecase.SeedAdmin: hash: %w", err)
	}
	if err := u.userRepo.Create(ctx, &domain.User{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     name,
		Email:    email,
		Password: string(hash),
		Role:     "owner",
		IsActive: true,
	}); err != nil {
		return fmt.Errorf("AuthUsecase.SeedAdmin: create: %w", err)
	}
	return nil
}
