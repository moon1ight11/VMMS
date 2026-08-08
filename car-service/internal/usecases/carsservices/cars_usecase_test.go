package carsservices

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestAddCar_Validation(t *testing.T) {
	tracer := noop.NewTracerProvider().Tracer("test")
	usecase := NewAutoUsecase(&mockCarsRepo{}, &mockOutboxRepo{}, tracer)
	userID := uuid.New()

	tests := []struct {
		name    string
		brand   string
		model   string
		year    int
		mileage int
		lastOil int
		wantErr bool
	}{
		{"empty brand", "", "Camry", 2020, 50000, 45000, true},
		{"empty model", "Toyota", "", 2020, 50000, 45000, true},
		{"zero year", "Toyota", "Camry", 0, 50000, 45000, true},
		{"negative year", "Toyota", "Camry", -1, 50000, 45000, true},
		{"zero mileage", "Toyota", "Camry", 2020, 0, 45000, true},
		{"negative mileage", "Toyota", "Camry", 2020, -100, 45000, true},
		{"zero lastOilChange", "Toyota", "Camry", 2020, 50000, 0, true},
		{"negative lastOilChange", "Toyota", "Camry", 2020, 50000, -100, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := usecase.AddCar(context.Background(), userID, "test@test.com", tt.brand, tt.model, tt.year, tt.mileage, tt.lastOil)
			if (err != nil) != tt.wantErr {
				t.Errorf("AddCar() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
