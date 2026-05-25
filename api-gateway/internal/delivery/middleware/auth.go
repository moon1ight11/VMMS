package middleware

import (
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/jwt"
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

type contextKey string

const (
	UserIDKey         contextKey = "user_id"
	UserEmailKey      contextKey = "user_email"
	ResponseWriterKey contextKey = "rw"
)

// мидлвар для проверки токена
func AuthMiddleware(jwtService jwt.JWTInterface, cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenString string

			// получаем токен из куки
			cookie, err := r.Cookie(cfg.JWT.TokenName)
			if err == nil && cookie != nil {
				tokenString = cookie.Value
			}

			// верифицируем токен, если нашелся
			if tokenString != "" {
				claims, err := jwtService.Verify(tokenString)
				if err == nil && claims != nil {

					// устанавливаем в контекст данные с ключами
					ctx := r.Context()
					ctx = context.WithValue(ctx, UserIDKey, claims.UserID.String())
					ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// хэлпер для извлечения id из контекста
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// проверка для защищенных резолверов
func RequireAuth(ctx context.Context) (uuid.UUID, error) {
	userID, ok := GetUserIDFromContext(ctx)
	if !ok || userID == "" {
		return uuid.Nil, fmt.Errorf("error in RequireAuth: not userId in context")
	}

	id, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("error in RequireAuth: wrong type of userId")
	}
	return id, nil
}
