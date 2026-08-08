package domain

import "time"

type Car struct {
	ID                   string `json:"id"`
	UserID               string `json:"user_id"`
	Brand                string `json:"brand"`
	Model                string `json:"model"`
	Year                 int    `json:"year"`
	Mileage              int    `json:"mileage"`
	LastOilChangeMileage int    `json:"lastOilChangeMileage"`
}

type CarNotification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	CarID     string    `json:"car_id"`
	UserEmail string    `json:"user_email"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type CarNotificationEvent struct {
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UserEmail string    `json:"user_email"`
	Car       Car       `json:"car"`
}

const (
	EventTypeCarAdded   = "car_added"
	EventTypeOilChanged = "oil_changed"
)
