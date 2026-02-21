package middleware

import (
	"attendance-system/internal/config"
	"attendance-system/internal/infrastructure/jwt"
	"attendance-system/pkg/errors"
	"attendance-system/pkg/response"
	"strings"

	"github.com/labstack/echo/v4"
)

func JWTMiddleware(config config.JWTConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Extract Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return response.Unauthorized(c, "Authentication required", errors.ErrMissingAuthHeader)
			}

			// Validate Bearer prefix
			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
				return response.Unauthorized(c, "Authentication failed", errors.ErrInvalidAuthFormat)
			}

			userID, err := jwt.ValidateToken(tokenParts[1], config)
			if err != nil {
				return response.Unauthorized(c, "Authentication failed", errors.ErrInvalidUserIDFormat)
			}

			c.Set("user_id", userID)

			return next(c)
		}
	}
}
