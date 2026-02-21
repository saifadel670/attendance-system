package jwt

import (
	"attendance-system/internal/config"
	apperrors "attendance-system/pkg/errors"
	"errors"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID int64, config config.JWTConfig) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp": time.Now().Add(config.ExpireTime).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Secret))
}

func ValidateToken(tokenString string, config config.JWTConfig) (int64, error) {

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New(apperrors.ErrInvalidSigningMethod)
		}
		return []byte(config.Secret), nil
	})

	if err != nil || !token.Valid {
		return 0, errors.New(apperrors.ErrInvalidToken)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New(apperrors.ErrInvalidToken)
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New(apperrors.ErrInvalidToken)
	}

	return int64(userIDFloat), nil
}