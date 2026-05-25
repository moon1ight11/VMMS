package jwt

import "github.com/google/uuid"

type JWTInterface interface {
	Generate(userID uuid.UUID, email string) (string, error)
	Verify(tokenString string) (*UserClaims, error)
}
