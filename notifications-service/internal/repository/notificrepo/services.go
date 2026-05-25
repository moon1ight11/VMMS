package notificrepo

import (
	"context"
	"fmt"
	"notifications-service/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (n *NotificationRepo) SaveNotification(ctx context.Context, notification *domain.CarNotification) error {
	// блокируем доступ к файлу
	n.mu.Lock()
	defer n.mu.Unlock()

	// делаем временную метку сегодняшнего дня
	today := time.Now().Format("2006-01-02")
	filePath := filepath.Join(n.basePath, fmt.Sprintf("notifications_%s.txt", today))

	// создаем файл для записей
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("error in SaveNotification: %w", err)
	}
	defer file.Close()

	n.logger.Info("Saving notification to file", "path", filePath)

	// собираем уведомление
	var content strings.Builder

	content.WriteString(strings.Repeat("=", 80))
	content.WriteString("\n")
	content.WriteString(fmt.Sprintf("📧 Уведомление #%s\n", notification.ID))
	content.WriteString(fmt.Sprintf("⏰ Время: %s\n", notification.CreatedAt.Format("2006-01-02 15:04:05")))
	content.WriteString(fmt.Sprintf("👤 Пользователь: %s (%s)\n", notification.UserID, notification.UserEmail))
	content.WriteString(fmt.Sprintf("🚗 Автомобиль: %s\n", notification.CarID))
	content.WriteString(fmt.Sprintf("📋 Тип: %s\n", notification.Type))
	content.WriteString(fmt.Sprintf("📌 Заголовок: %s\n", notification.Title))
	content.WriteString(fmt.Sprintf("📝 Содержание:\n%s\n", notification.Content))
	content.WriteString(strings.Repeat("-", 80))
	content.WriteString("\n\n")

	// записываем уведомление в файл
	_, err = file.WriteString(content.String())
	if err != nil {
		return fmt.Errorf("error in SaveNotification: %w", err)
	}

	return nil
}
