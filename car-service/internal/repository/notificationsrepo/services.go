package notificationsrepo

import (
	"bytes"
	"car-service/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

func (c *NotificationClient) Send(ctx context.Context, msg domain.OutboxMessage) error {
	ctx, span := c.tracer.Start(ctx, "repo.Notification.Send")
	defer span.End()

	propagator := otel.GetTextMapPropagator()
	headers := http.Header{}
	carrier := propagation.HeaderCarrier(headers)
	propagator.Inject(ctx, carrier)

	var event domain.NotificationEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repo.Notification.Send: %w", err)
	}

	reqBody, err := json.Marshal(event)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repo.Notification.Send: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/notifications", bytes.NewBuffer(reqBody))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repo.Notification.Send: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repo.Notification.Send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("notification service returned status: %d", resp.StatusCode)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repo.Notification.Send: %w", err)
	}

	return nil
}
