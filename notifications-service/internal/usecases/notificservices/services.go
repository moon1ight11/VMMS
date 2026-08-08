package notificservices

import (
	"context"
	"fmt"
	"notifications-service/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (s *Notificservice) CarRegistered(ctx context.Context, event *domain.CarNotificationEvent) error {
	notification := &domain.CarNotification{
		ID:        uuid.New().String(),
		UserID:    event.Car.UserID,
		UserEmail: event.UserEmail,
		CarID:     event.Car.ID,
		Type:      domain.EventTypeCarAdded,
		Title:     "Car Registered",
		Content: fmt.Sprintf("Your %s (%d) has been successfully registered in the system!",
			event.Car.Model, event.Car.Year),
		CreatedAt: time.Now(),
	}

	if err := s.notificRepo.SaveNotification(ctx, notification); err != nil {
		return fmt.Errorf("usecase.Notification.CarRegistered: %w", err)
	}

	s.logger.Info("Notification saved", "notificID", notification.ID, "type", notification.Type)
	return nil
}

func (s *Notificservice) OilChange(ctx context.Context, event *domain.CarNotificationEvent) error {
	nextServiceDate := time.Now().AddDate(0, 6, 0)

	notification := &domain.CarNotification{
		ID:        uuid.New().String(),
		UserID:    event.Car.UserID,
		UserEmail: event.UserEmail,
		CarID:     event.Car.ID,
		Type:      domain.EventTypeOilChanged,
		Title:     "Oil Change Completed",
		Content: fmt.Sprintf(
			"Oil change has been performed on your %s (%d). Next service recommended at %d mileage or around %s.",
			event.Car.Model, event.Car.Year, event.Car.Mileage+7000, nextServiceDate.Format("2006-01-02")),
		CreatedAt: time.Now(),
	}

	if err := s.notificRepo.SaveNotification(ctx, notification); err != nil {
		return fmt.Errorf("usecase.Notification.OilChange: %w", err)
	}

	s.logger.Info("Notification saved", "notificID", notification.ID, "type", notification.Type)
	return nil
}
