package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/delivery/dto"
	"github.com/petshot/pos-backend/internal/domain"
	"github.com/petshot/pos-backend/internal/usecase"
)

type AuthHandler struct {
	uc *usecase.AuthUsecase
}

func NewAuthHandler(uc *usecase.AuthUsecase) *AuthHandler { return &AuthHandler{uc} }

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	pair, user, err := h.uc.Login(c.Request.Context(), req.Tenant, req.Email, req.Password)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"user":          dto.FromUser(user),
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	pair, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if err := h.uc.Logout(c.Request.Context(), domain.UserFromCtx(c.Request.Context())); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, err := h.uc.Me(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromUser(user))
}

func (h *AuthHandler) ListGroomers(c *gin.Context) {
	users, err := h.uc.ListGroomers(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromUsers(users))
}

// --- Manajemen karyawan (owner-only, dijaga RequireRole di router) ---

func (h *AuthHandler) ListUsers(c *gin.Context) {
	users, err := h.uc.ListUsers(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromUsers(users))
}

func (h *AuthHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	user, err := h.uc.CreateUser(c.Request.Context(), req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusCreated, dto.FromUser(user))
}

func (h *AuthHandler) UpdateUser(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	user, err := h.uc.UpdateUser(c.Request.Context(), id, req.Name, req.Role, *req.IsActive)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, dto.FromUser(user))
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	id, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondBindErr(c, err)
		return
	}
	if err := h.uc.ResetPassword(c.Request.Context(), id, req.Password); err != nil {
		respondErr(c, err)
		return
	}
	respondData(c, nethttp.StatusOK, gin.H{"message": "password direset"})
}
