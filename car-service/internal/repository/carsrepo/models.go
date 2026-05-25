package carsrepo

import (
	"time"

	"github.com/google/uuid"
)

// модель авто в БД
type Car struct {
	Id                   uuid.UUID
	UserId               uuid.UUID
	Brand                string
	Model                string
	Year                 int
	Mileage              int
	LastOilChangeMileage int
	CreatedAt            time.Time
}
