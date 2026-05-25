package domain

import (
	"time"

	"github.com/google/uuid"
)

// модель пользователя
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"createdAt"`
}

// модель авто
type Car struct {
	ID                   uuid.UUID `json:"id"`
	UserId               uuid.UUID `json:"user_id"`
	UserEmail            string    `json:"user_email"`
	Brand                string    `json:"brand"`
	Model                string    `json:"model"`
	Year                 int       `json:"year"`
	Mileage              int       `json:"mileage"`
	LastOilChangeMileage int       `json:"lastOilChangeMileage"`
}

// модель для ответа при аутентификации
type AuthPayload struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}
