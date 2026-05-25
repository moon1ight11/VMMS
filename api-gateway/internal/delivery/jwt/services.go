package jwt

import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"time"
)

// генерируем токен
func (m *JWT) Generate(userID uuid.UUID, email string) (string, error) {
	// устанавливаем клеймы
	claims := UserClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.expiresHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    m.cfg.ServiceName,
		},
	}

	// моделируем токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// возвращаем подписанный токен
	return token.SignedString(m.secretKey)
}

// парсинг и верификация токена
func (m *JWT) Verify(tokenString string) (*UserClaims, error) {
	// парсим токен
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		return m.secretKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("error in Verify: %w", err)
	}

	// разбираем токен на клеймы
	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("error in Verify: token not valid")
	}

	// проверяем, не просроченный ли токен
	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, fmt.Errorf("error in Verify: token is expired")
	}

	// возвращаем клеймы
	return claims, nil
}
