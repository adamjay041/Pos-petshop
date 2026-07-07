package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/petshot/pos-backend/internal/domain"
)

type JWTService struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

func NewJWTService(accessSecret, refreshSecret string) *JWTService {
	return &JWTService{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     15 * time.Minute,
		refreshTTL:    7 * 24 * time.Hour,
	}
}

type jwtClaims struct {
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (s *JWTService) issue(c domain.TokenClaims, secret []byte, ttl time.Duration) (string, time.Time, error) {
	exp := time.Now().Add(ttl)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims{
		TenantID: c.TenantID.String(),
		Role:     c.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   c.UserID.String(),
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	signed, err := token.SignedString(secret)
	return signed, exp, err
}

func (s *JWTService) verify(tokenStr string, secret []byte) (*domain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrUnauthorized
	}
	claims, ok := token.Claims.(*jwtClaims)
	if !ok {
		return nil, domain.ErrUnauthorized
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	return &domain.TokenClaims{UserID: userID, TenantID: tenantID, Role: claims.Role}, nil
}

func (s *JWTService) IssueAccess(c domain.TokenClaims) (string, int64, error) {
	token, _, err := s.issue(c, s.accessSecret, s.accessTTL)
	return token, int64(s.accessTTL.Seconds()), err
}

func (s *JWTService) IssueRefresh(c domain.TokenClaims) (string, time.Time, error) {
	return s.issue(c, s.refreshSecret, s.refreshTTL)
}

func (s *JWTService) VerifyAccess(token string) (*domain.TokenClaims, error) {
	return s.verify(token, s.accessSecret)
}

func (s *JWTService) VerifyRefresh(token string) (*domain.TokenClaims, error) {
	return s.verify(token, s.refreshSecret)
}
