package domain

import "time"

type Car struct {
	Id        string `json:"id"`
	UserId    string `json:"user_id"`
	Model     string `json:"model"`
	Year      int    `json:"year"`
	Mileage   int    `json:"mileage"`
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
	Type         string            `json:"type"`
	CreatedAt    time.Time         `json:"created_at"`
	UserEmail    string            `json:"user_email"`
	Car          Car               `json:"car"`
}

const (
	NotificationTypeCarRegistered = "car_registered"
	NotificationTypeOilChange     = "oil_change"
)
