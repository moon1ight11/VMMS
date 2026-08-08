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
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("repo.Notification.New: %w", err)
	}

	return &NotificationRepo{
		basePath: basePath,
		logger:   logger,
	}, nil
}
