package notifichandlers

import (
	"encoding/json"
	"net/http"
	"notifications-service/internal/domain"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (h *Notificationshandlers) NotificHandle(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "handler.Notification.Handle")
	defer span.End()
	r = r.WithContext(ctx)

	if r.Method != http.MethodPost {
		h.logger.Warn("Method not allowed", "method", r.Method)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var event domain.CarNotificationEvent
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&event); err != nil {
		h.logger.Error("Failed to decode request body", "error", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.String("event.type", event.Type),
		attribute.String("user.email", event.UserEmail),
		attribute.String("car.id", event.Car.ID),
	)

	switch event.Type {
	case domain.EventTypeCarAdded:
		if err := h.notificServices.CarRegistered(r.Context(), &event); err != nil {
			h.logger.Error("Failed to process car_added event", "error", err)
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	case domain.EventTypeOilChanged:
		if err := h.notificServices.OilChange(r.Context(), &event); err != nil {
			h.logger.Error("Failed to process oil_changed event", "error", err)
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	default:
		h.logger.Warn("Unknown event type", "type", event.Type)
		http.Error(w, "unknown event type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}
