package resolver

import (
	"api-gateway/internal/delivery/graph/model"
	"api-gateway/internal/delivery/middleware"
	"api-gateway/internal/domain"
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// CarRegister is the resolver for the carRegister field.
func (r *mutationResolver) CarRegister(
	ctx context.Context,
	brand string,
	model string,
	year int,
	mileage int,
	lastOilChangeMileage int,
) (*model.Car, error) {
	ctx, span := r.tracer.Start(ctx, "resolver.Car.Register")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.brand", brand),
		attribute.String("car.model", model),
		attribute.Int("car.year", year),
	)

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to register car", "error", err)
		return nil, fmt.Errorf("resolver.Car.Register: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", userID.String()))

	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to register car", "error", err)
		return nil, fmt.Errorf("resolver.Car.Register: %w", err)
	}

	car, err := r.autoServices.AddCar(ctx, userID, user.Email, brand, model, year, mileage, lastOilChangeMileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to register car", "userID", userID, "error", err)
		return nil, fmt.Errorf("resolver.Car.Register: %w", err)
	}

	return toGraphQLCar(car), nil
}

// OilChange is the resolver for the oilChange field.
func (r *mutationResolver) OilChange(ctx context.Context, carID string, mileage int) (*model.Car, error) {
	ctx, span := r.tracer.Start(ctx, "resolver.Car.OilChange")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.id", carID),
		attribute.Int("new.mileage", mileage),
	)

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to update oil change", "error", err)
		return nil, fmt.Errorf("resolver.Car.OilChange: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", userID.String()))

	email, _ := middleware.GetUserEmailFromContext(ctx)

	car, err := r.autoServices.OilChange(ctx, carID, userID, email, mileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to update oil change", "userID", userID, "carID", carID, "error", err)
		return nil, fmt.Errorf("resolver.Car.OilChange: %w", err)
	}

	return toGraphQLCar(car), nil
}

// MyCars is the resolver for the myCars field.
func (r *queryResolver) MyCars(ctx context.Context) ([]*model.Car, error) {
	ctx, span := r.tracer.Start(ctx, "resolver.Car.MyCars")
	defer span.End()

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get user cars", "error", err)
		return nil, fmt.Errorf("resolver.Car.MyCars: %w", err)
	}

	span.SetAttributes(attribute.String("user.id", userID.String()))

	cars, err := r.autoServices.GetUsersCars(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get user cars", "userID", userID, "error", err)
		return nil, fmt.Errorf("resolver.Car.MyCars: %w", err)
	}

	vehicles := make([]*model.Car, len(cars))
	for i, car := range cars {
		vehicles[i] = toGraphQLCar(car)
	}

	return vehicles, nil
}

// MyCar is the resolver for the myCar field.
func (r *queryResolver) MyCar(ctx context.Context, carID string) (*model.Car, error) {
	ctx, span := r.tracer.Start(ctx, "resolver.Car.MyCar")
	defer span.End()

	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get car", "error", err)
		return nil, fmt.Errorf("resolver.Car.MyCar: %w", err)
	}

	span.SetAttributes(
		attribute.String("user.id", userID.String()),
		attribute.String("car.id", carID),
	)

	car, err := r.autoServices.GetOneCar(ctx, carID, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Failed to get car", "userID", userID, "carID", carID, "error", err)
		return nil, fmt.Errorf("resolver.Car.MyCar: %w", err)
	}

	return toGraphQLCar(car), nil
}

func toGraphQLCar(car *domain.Car) *model.Car {
	return &model.Car{
		ID:                   car.ID.String(),
		UserId:               car.UserID.String(),
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
	}
}
