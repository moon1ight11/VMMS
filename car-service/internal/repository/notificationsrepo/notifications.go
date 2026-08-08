package notificationsrepo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/trace"
)

type NotificationClient struct {
	httpClient *http.Client
	baseURL    string
	tracer     trace.Tracer
}

func NewNotificationClient(baseURL string, tracer trace.Tracer) *NotificationClient {
	return &NotificationClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: baseURL,
		tracer:  tracer,
	}
}

func (c *NotificationClient) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/notifications", nil)
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("notification service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusMethodNotAllowed {
		return nil
	}

	return fmt.Errorf("notification service returned status: %d", resp.StatusCode)
}
