package userusecases

import (
	"api-gateway/internal/domain"
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"golang.org/x/crypto/bcrypt"
)

func (u *UserUsecase) Register(ctx context.Context, email, password, name string) (*domain.AuthPayload, error) {
	ctx, span := u.tracer.Start(ctx, "usecase.User.Register")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.email", email),
		attribute.String("user.name", name),
	)

	if err := u.validateEmail(email); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	if err := u.validatePassword(password); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	if err := u.validateName(name); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	existingUser, err := u.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}
	if existingUser != nil {
		err := fmt.Errorf("email already exists")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	userID, err := u.userRepo.CreateUser(ctx, email, string(hashedPass), name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	token, err := u.jwt.Generate(userID, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Register: %w", err)
	}

	return &domain.AuthPayload{
		Token: token,
		User: &domain.User{
			ID:    userID,
			Email: email,
			Name:  name,
		},
	}, nil
}

func (u *UserUsecase) Login(ctx context.Context, email, password string) (*domain.AuthPayload, error) {
	ctx, span := u.tracer.Start(ctx, "usecase.User.Login")
	defer span.End()

	span.SetAttributes(attribute.String("user.email", email))

	if err := u.validateEmail(email); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Login: %w", err)
	}

	user, err := u.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Login: %w", err)
	}
	if user == nil {
		err := fmt.Errorf("invalid email or password")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Login: %w", err)
	}

	token, err := u.jwt.Generate(user.ID, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.Login: %w", err)
	}

	return &domain.AuthPayload{
		Token: token,
		User: &domain.User{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
		},
	}, nil
}

func (u *UserUsecase) GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	ctx, span := u.tracer.Start(ctx, "usecase.User.GetByID")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", userID.String()))

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.GetByID: %w", err)
	}
	if user == nil {
		err := fmt.Errorf("user not found")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.User.GetByID: %w", err)
	}

	return &domain.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (u *UserUsecase) validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(strings.ToLower(email)) {
		return fmt.Errorf("invalid email format")
	}

	if len(email) > 255 {
		return fmt.Errorf("email too long")
	}

	return nil
}

func (u *UserUsecase) validatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}

	if len(password) > 72 {
		return fmt.Errorf("password too long")
	}

	return nil
}

func (u *UserUsecase) validateName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	if len(name) < 2 {
		return fmt.Errorf("name must be at least 2 characters")
	}

	if len(name) > 100 {
		return fmt.Errorf("name too long")
	}

	return nil
}
