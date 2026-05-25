package resolver

import (
	"api-gateway/internal/delivery/graph/model"
	"api-gateway/internal/delivery/middleware"
	"context"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// Register is the resolver for the register field.
func (r *mutationResolver) Register(ctx context.Context, email string, password string, name string) (*model.AuthPayload, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.UserRegister")
	defer span.End()

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.name", name),
		attribute.String("user.email", email),
	)

	// создаем пользователя и возвращаем id
	result, err := r.userService.Register(ctx, email, password, name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in RegisterResolver", "error", err, "user_email", email)
		return nil, fmt.Errorf("error in RegisterResolver: %w", err)
	}

	span.SetAttributes(
		attribute.String("user.id", result.User.ID.String()),
	)

	// Устанавливаем cookie
	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    result.Token,
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   r.cfg.JWT.TokenMaxAge,
		})
	}
	r.logger.Info("User registered successful", "user_email", email)

	// возвращаем залогиненного пользователя
	return &model.AuthPayload{
		Token: result.Token,
		User: &model.User{
			ID:        result.User.ID.String(),
			Name:      result.User.Name,
			Email:     result.User.Email,
			CreatedAt: result.User.CreatedAt.String(),
		},
	}, nil
}

// Login is the resolver for the login field.
func (r *mutationResolver) Login(ctx context.Context, email string, password string) (*model.AuthPayload, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.UserLogin")
	defer span.End()

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.email", email),
	)

	// передаем в сервисы
	result, err := r.userService.Login(ctx, email, password)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in LoginResolver", "error", err, "user_email", email)
		return nil, fmt.Errorf("error in LoginResolver: %w", err)
	}

	span.SetAttributes(
		attribute.String("user.id", result.User.ID.String()),
	)

	// устанавливаем токен в куку
	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    result.Token,
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   r.cfg.JWT.TokenMaxAge,
		})
	}
	r.logger.Info("User login successful", "user_email", email)

	// возвращаем залогиненного пользователя
	return &model.AuthPayload{
		Token: result.Token,
		User: &model.User{
			ID:        result.User.ID.String(),
			Name:      result.User.Name,
			Email:     result.User.Email,
			CreatedAt: result.User.CreatedAt.String(),
		},
	}, nil
}

// Logout is the resolver for the logout field.
func (r *mutationResolver) Logout(ctx context.Context) (bool, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.UserLogout")
	defer span.End()

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in LogoutResolver", "error", err, "user_id", userID)
		return false, fmt.Errorf("error in LogoutResolver: %w", err)
	}

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.id", userID.String()),
	)

	// удаляем токен из куки
	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    "",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   -1,
		})
	}
	r.logger.Info("User logout successful", "user_id", userID)

	return true, nil
}

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*model.User, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.UserMe")
	defer span.End()

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MeResolver", "error", err)
		return nil, fmt.Errorf("error in MeResolver: %w", err)
	}

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.id", userID.String()),
	)

	// получаем пользователя из сервиса
	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MeResolver", "error", err, "user_id", userID)
		return nil, fmt.Errorf("error in MeResolver: %w", err)
	}

	// возвращаем инфу пользоавтеля
	return &model.User{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
	}, nil
}
