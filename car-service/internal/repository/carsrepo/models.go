package carsrepo

import (
	"time"

	"github.com/google/uuid"
)

type Car struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	Brand                string
	Model                string
	Year                 int
	Mileage              int
	LastOilChangeMileage int
	CreatedAt            time.Time
}
