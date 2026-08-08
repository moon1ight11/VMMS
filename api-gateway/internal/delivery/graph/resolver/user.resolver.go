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
	ctx, span := r.tracer.Start(ctx, "resolver.User.Register")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.name", name),
		attribute.String("user.email", email),
	)

	result, err := r.userService.Register(ctx, email, password, name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to register user", "email", email, "error", err)
		return nil, fmt.Errorf("resolver.User.Register: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", result.User.ID.String()))

	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    result.Token,
			HttpOnly: true,
			Secure:   r.cfg.JWT.SecureCookie,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   r.cfg.JWT.TokenMaxAge,
		})
	}
	r.logger.Info("User registered", "email", email)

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
	ctx, span := r.tracer.Start(ctx, "resolver.User.Login")
	defer span.End()

	span.SetAttributes(attribute.String("user.email", email))

	result, err := r.userService.Login(ctx, email, password)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to login", "email", email, "error", err)
		return nil, fmt.Errorf("resolver.User.Login: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", result.User.ID.String()))

	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    result.Token,
			HttpOnly: true,
			Secure:   r.cfg.JWT.SecureCookie,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   r.cfg.JWT.TokenMaxAge,
		})
	}
	r.logger.Info("User logged in", "email", email)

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
	ctx, span := r.tracer.Start(ctx, "resolver.User.Logout")
	defer span.End()

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to logout", "error", err)
		return false, fmt.Errorf("resolver.User.Logout: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", userID.String()))

	if w, ok := middleware.GetResponseWriter(ctx); ok {
		http.SetCookie(w, &http.Cookie{
			Name:     r.cfg.JWT.TokenName,
			Value:    "",
			HttpOnly: true,
			Secure:   r.cfg.JWT.SecureCookie,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   -1,
		})
	}
	r.logger.Info("User logged out", "userID", userID)

	return true, nil
}

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*model.User, error) {
	ctx, span := r.tracer.Start(ctx, "resolver.User.Me")
	defer span.End()

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get current user", "error", err)
		return nil, fmt.Errorf("resolver.User.Me: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", userID.String()))

	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get user by ID", "userID", userID, "error", err)
		return nil, fmt.Errorf("resolver.User.Me: %w", err)
	}

	return &model.User{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
	}, nil
}
