package jwt

import (
	"api-gateway/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWT struct {
	cfg          *config.Config
	secretKey    []byte
	expiresHours int
}

type UserClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

func NewJWTManager(cfg *config.Config) *JWT {
	return &JWT{
		secretKey:    []byte(cfg.JWT.SecretKey),
		expiresHours: cfg.JWT.ExpiresHours,
		cfg:          cfg,
	}
}
