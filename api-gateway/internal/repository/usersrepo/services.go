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

// создание пользователя
func (db *UserRepo) CreateUser(ctx context.Context, email, passwordHash, name string) (uuid.UUID, error) {
	// создаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "SQlRepo.CreateUser")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.name", name),
		attribute.String("user.email", email),
	)

	// генерируем id
	id := uuid.New()

	// моделируем запрос
	query := `
        		INSERT INTO users (id, email, password, name) 
       			VALUES (?, ?, ?, ?)
    		`

	// выполянем запрос
	_, err := db.DB.ExecContext(ctx, query, id, email, passwordHash, name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("error in CreateUser: %w", err)
	}

	// возвращаем айди
	return id, nil
}

// получение пользователя по email
func (db *UserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	// создаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "SQlRepo.GetUserByEmail")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.email", email))

	var user User
	// моделируем запрос
	query := `
        	SELECT id, email, name, password, created_at 
      	 	FROM users 
        	WHERE email = ?
   			`
	// выполняем запрос
	err := db.DB.QueryRowContext(ctx, query, email).Scan(&user.Id, &user.Email, &user.Name, &user.PassHash, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetUserByEmail: %w", err)
	}

	// возвращаем пользователя
	return &domain.User{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.PassHash,
		CreatedAt: user.CreatedAt,
	}, nil
}

// получение пользователя по id
func (db *UserRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	// создаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "SQlRepo.GetUserByID")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.id", id.String()))

	var user User
	// моделируем запрос
	query := `
				SELECT id, email, name, created_at, password
				FROM users
				WHERE id = ?
				`

	// выполняем запрос
	err := db.DB.QueryRowContext(ctx, query, id).Scan(&user.Id, &user.Email, &user.Name, &user.CreatedAt, &user.PassHash)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetUserById: %w", err)
	}

	// возвращаем пользователя
	return &domain.User{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.PassHash,
		CreatedAt: user.CreatedAt,
	}, nil
}
