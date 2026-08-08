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

func (r *NotificationRepo) SaveNotification(ctx context.Context, notification *domain.CarNotification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	filePath := filepath.Join(r.basePath, fmt.Sprintf("notifications_%s.txt", today))

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("repo.Notification.Save: %w", err)
	}
	defer file.Close()

	r.logger.Info("Saving notification to file", "path", filePath)

	var content strings.Builder

	content.WriteString(strings.Repeat("=", 80))
	content.WriteString("\n")
	content.WriteString(fmt.Sprintf("Notification #%s\n", notification.ID))
	content.WriteString(fmt.Sprintf("Time: %s\n", notification.CreatedAt.Format("2006-01-02 15:04:05")))
	content.WriteString(fmt.Sprintf("User: %s (%s)\n", notification.UserID, notification.UserEmail))
	content.WriteString(fmt.Sprintf("Car: %s\n", notification.CarID))
	content.WriteString(fmt.Sprintf("Type: %s\n", notification.Type))
	content.WriteString(fmt.Sprintf("Title: %s\n", notification.Title))
	content.WriteString(fmt.Sprintf("Content:\n%s\n", notification.Content))
	content.WriteString(strings.Repeat("-", 80))
	content.WriteString("\n\n")

	_, err = file.WriteString(content.String())
	if err != nil {
		return fmt.Errorf("repo.Notification.Save: %w", err)
	}

	return nil
}
