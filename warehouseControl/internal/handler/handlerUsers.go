package handler

import (
	"net/http"

	appErrors "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/errors"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/service"
	"github.com/golang-jwt/jwt/v5"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) Login(c *ginext.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Warn().Err(err).Msg("Login: failed to decode login request")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}

	if req.Email == "" || req.Role == "" {
		zlog.Logger.Warn().Str("email", req.Email).Str("role", req.Role).Msg("Login: missing required fields")
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": "email and role required"})
		return
	}

	user, err := h.userService.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		zlog.Logger.Warn().Str("email", req.Email).Msg("Login: user not found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": appErrors.ErrUnauthorized})
		return
	}

	if string(user.Role) != req.Role {
		zlog.Logger.Warn().Str("email", req.Email).Str("provided", req.Role).Str("stored", string(user.Role)).Msg("Login: role mismatch")
		c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "invalid role"})
		return
	}

	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"role":    user.Role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Login: failed to sign token")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	c.JSON(http.StatusOK, tokenResponse{
		Token: tokenStr,
		ID:    user.ID.String(),
		Name:  user.Name,
		Email: user.Email,
		Role:  string(user.Role),
	})
}

func (h *Handler) GetCurrentUser(c *ginext.Context) {
	ctx := c.Request.Context()
	userID := service.GetUserIDFromContext(ctx)
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		zlog.Logger.Warn().Str("id", userID.String()).Msg("GetCurrentUser: user not found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": appErrors.ErrUnauthorized})
		return
	}

	resp := userResponse{
		ID:    user.ID.String(),
		Email: user.Email,
		Name:  user.Name,
		Role:  string(user.Role),
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListUsers(c *ginext.Context) {
	ctx := c.Request.Context()
	role :=  service.GetRoleFromContext(ctx)
	if err := service.RequirePermission(role, "list_users"); err != nil {
		zlog.Logger.Warn().Str("action", "list_users").Str("role", string(role)).Msg("ListUsers: permission denied")
		c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": appErrors.ErrForbidden})
		return
	}

	users, err := h.userService.ListUsers(ctx, 100, 0)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("ListUsers: failed to list users")
		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{"error": appErrors.ErrInternal})
		return
	}

	var resp []userResponse
	for _, u := range users {
		resp = append(resp, userResponse{
			ID:    u.ID.String(),
			Email: u.Email,
			Name:  u.Name,
			Role:  string(u.Role),
		})
	}

	c.JSON(http.StatusOK, resp)
}
