package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/service"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func JWTAuth(jwtSecret string) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			zlog.Logger.Warn().Msg("missing authorization header")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "missing authorization header"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			zlog.Logger.Warn().Msg("invalid authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "invalid authorization header"})
			return
		}

		tokenStr := parts[1]
		token, err := jwt.ParseWithClaims(tokenStr, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(jwtSecret), nil
		})

		if err != nil {
			zlog.Logger.Warn().Err(err).Msg("failed to parse token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			zlog.Logger.Warn().Msg("invalid token claims")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "invalid token claims"})
			return
		}

		userIDStr, ok := claims["user_id"].(string)
		if !ok {
			zlog.Logger.Warn().Msg("user_id not found in token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "user_id not found in token"})
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			zlog.Logger.Warn().Err(err).Msg("invalid user_id format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "invalid user_id"})
			return
		}

		roleStr, ok := claims["role"].(string)
		if !ok {
			zlog.Logger.Warn().Msg("role not found in token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "role not found in token"})
			return
		}

		emailStr, ok := claims["email"].(string)
		if !ok {
			zlog.Logger.Warn().Msg("email not found in token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "email not found in token"})
			return
		}

		authCtx := &service.AuthContext{
			UserID: userID,
			Role:   models.Role(roleStr),
			Email:  emailStr,
		}
		ctx := service.SetUserContext(c.Request.Context(), authCtx)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func CORS() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
