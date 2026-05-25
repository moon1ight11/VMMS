package usersrepo

import (
	"time"

	"github.com/google/uuid"
)

// модель пользователя в БД
type User struct {
	Id        uuid.UUID
	Name      string
	Email     string
	PassHash  string
	CreatedAt time.Time
}
