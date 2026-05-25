package notificationsrepo

import (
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
