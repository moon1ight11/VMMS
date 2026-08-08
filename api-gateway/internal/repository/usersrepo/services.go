package usersrepo

import (
	"api-gateway/internal/domain"
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (r *UserRepo) CreateUser(ctx context.Context, email, passwordHash, name string) (uuid.UUID, error) {
	ctx, span := r.tracer.Start(ctx, "repo.User.Create")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.name", name),
		attribute.String("user.email", email),
	)

	id := uuid.New()

	query := `
		INSERT INTO users (id, email, password, name) 
		VALUES (?, ?, ?, ?)
	`

	_, err := r.DB.ExecContext(ctx, query, id, email, passwordHash, name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("repo.User.Create: %w", err)
	}

	return id, nil
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	ctx, span := r.tracer.Start(ctx, "repo.User.GetByEmail")
	defer span.End()

	span.SetAttributes(attribute.String("user.email", email))

	var user User

	query := `
		SELECT id, email, name, password, created_at 
		FROM users 
		WHERE email = ?
	`

	err := r.DB.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.Name, &user.PassHash, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.User.GetByEmail: %w", err)
	}

	return &domain.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.PassHash,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	ctx, span := r.tracer.Start(ctx, "repo.User.GetByID")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", id.String()))

	var user User

	query := `
		SELECT id, email, name, created_at, password
		FROM users
		WHERE id = ?
	`

	err := r.DB.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt, &user.PassHash)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.User.GetByID: %w", err)
	}

	return &domain.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.PassHash,
		CreatedAt: user.CreatedAt,
	}, nil
}
