package notificrepo

import (
	"fmt"
	"notifications-service/pkg/logger"
	"os"
	"sync"
)

type NotificationRepo struct {
	basePath string
	mu       sync.Mutex
	logger   logger.Logger
}

func NewNotificationRepo(basePath string, logger logger.Logger) (*NotificationRepo, error) {
	// для уведомлений создаем директорию
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &NotificationRepo{
		basePath: basePath,
		logger:   logger,
	}, nil
}
