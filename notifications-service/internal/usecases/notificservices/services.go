package notificservices

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"notifications-service/internal/domain"
	"time"
)

func (s *Notificservice) CarRegistered(ctx context.Context, data []byte) error {
	// получаем событие
	var event domain.CarNotificationEvent
	err := json.Unmarshal(data, &event)
	if err != nil {
		return fmt.Errorf("error in CarRegisteredUseCase: %w", err)
	}

	// для события создаем уведомление
	notification := &domain.CarNotification{
		ID:        uuid.New().String(),
		UserID:    event.Car.UserId,
		UserEmail: event.UserEmail,
		CarID:     event.Car.Id,
		Type:      domain.NotificationTypeCarRegistered,
		Title:     "✅ Автомобиль зарегистрирован",
		Content: fmt.Sprintf("Ваш автомобиль %s %d года успешно зарегистрирован в системе!",
			event.Car.Model, event.Car.Year),
		CreatedAt: time.Now(),
	}

	// cохраняем
	err = s.notificRepo.SaveNotification(ctx, notification)
	if err != nil {
		return fmt.Errorf("error in CarRegisteredUseCase: %w", err)
	}

	// отчитываемся о успешной отправке
	s.logger.Info("Notification saved successful", "notificId", notification.ID)

	return nil
}

func (s *Notificservice) OilChange(ctx context.Context, data []byte) error {
	// получаем событие
	var event domain.CarNotificationEvent
	err := json.Unmarshal(data, &event)
	if err != nil {
		return fmt.Errorf("error in OilChangeUseCase: %w", err)
	}

	// следующая замена масла
	nextServiceDate := time.Now().AddDate(0, 6, 0)

	// для события создаем уведомление
	notification := &domain.CarNotification{
		ID:        uuid.New().String(),
		UserID:    event.Car.UserId,
		UserEmail: event.UserEmail,
		CarID:     event.Car.Id,
		Type:      domain.NotificationTypeOilChange,
		Title:     "🛢️ Замена масла выполнена",
		Content: fmt.Sprintf(
			"На вашем автомобиле %s %d года произведена замена масла. Рекомендуем записаться в сервис на пробеге %d (либо примерно %s)",
			event.Car.Model, event.Car.Year, event.Car.Mileage+7000, nextServiceDate.Format("2006-01-02")),
		CreatedAt: time.Now(),
	}

	// cохраняем в файл
	err = s.notificRepo.SaveNotification(ctx, notification)
	if err != nil {
		return fmt.Errorf("error in OilChangeUseCase: %w", err)
	}

	// отчитываемся о успешной отправке
	s.logger.Info("Notification saved successful", "notificId", notification.ID)

	return nil
}
