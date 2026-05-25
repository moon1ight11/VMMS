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

// регистрация пользователя
func (u *UserUsecase) Register(ctx context.Context, email, password, name string) (*domain.AuthPayload, error) {
	// задаем начальный спан для юзкейса
	ctx, span := u.tracer.Start(ctx, "Usecase.UserRegister")
	defer span.End()

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.email", email),
		attribute.String("user.name", name),
	)

	// валидируем входные данные
	if err := u.validateEmail(email); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
	}

	if err := u.validatePassword(password); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
	}

	if err := u.validateName(name); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
	}

	// проверяем свободен ли емейл
	existingUser, err := u.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("database error: %w", err)
	}
	if existingUser != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "email already exists")
		return nil, fmt.Errorf("email already exists")
	}

	// хэшируем пароль
	hashedpass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
	}

	// создаем пользователя
	userID, err := u.userRepo.CreateUser(ctx, email, string(hashedpass), name)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
	}

	// создаем токен
	token, err := u.jwt.Generate(userID, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in RegisterUsecase: %w", err)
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

// логин
func (u *UserUsecase) Login(ctx context.Context, email, password string) (*domain.AuthPayload, error) {
	// задаем начальный спан для юзкейса
	ctx, span := u.tracer.Start(ctx, "Usecase.UserLogin")
	defer span.End()

	// устанавливаем кастомные аттрибуты
	span.SetAttributes(attribute.String("user.email", email))

	// валидируем имейл
	if err := u.validateEmail(email); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in LoginUsecase: %w", err)
	}

	// получаем пользлователя по имейл
	user, err := u.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in LoginUsecase: %w", err)
	}
	if user == nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid email or password")
		return nil, fmt.Errorf("invalid email or password")
	}

	// проверяем пароли
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in LoginUsecase: %w", err)
	}

	// создаем токен
	token, err := u.jwt.Generate(user.ID, email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in LoginUsecase: %w", err)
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

// получение пользователя по id
func (u *UserUsecase) GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	// задаем начальный спан для юзкейса
	ctx, span := u.tracer.Start(ctx, "Usecase.GetUserByID")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.id", userID.String()))

	// получение пользователя по айди
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetUserByIdUsecase: %w", err)
	}
	if user == nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "user not found")
		return nil, fmt.Errorf("user not found")
	}

	return &domain.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

// *** \\ - хэлперы

// валидация имейла
func (u *UserUsecase) validateEmail(email string) error {
	// нормализуем строку имейла
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// проверяем похожесть на емайл
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(strings.ToLower(email)) {
		return fmt.Errorf("invalid email format")
	}

	// длинные емайлы не пускаем
	if len(email) > 255 {
		return fmt.Errorf("email too long (>255)")
	}

	return nil
}

// валидация пароля
func (u *UserUsecase) validatePassword(password string) error {
	// нельзя пустой
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	// нельзя короткий
	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters long")
	}

	// нельзя слишком длинный
	if len(password) > 72 {
		return fmt.Errorf("password too long (max 72)")
	}

	return nil
}

// валидация имени
func (u *UserUsecase) validateName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	if len(name) < 2 {
		return fmt.Errorf("name must be at least 2 characters long")
	}

	if len(name) > 100 {
		return fmt.Errorf("name too long (max 100 characters)")
	}

	return nil
}
