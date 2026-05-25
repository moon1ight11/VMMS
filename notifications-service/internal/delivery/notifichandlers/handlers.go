package notifichandlers

import (
	"context"
	"encoding/json"
	"net/http"
	"notifications-service/internal/domain"
	"time"
)

func (h *Notificationshandlers) NotificHandle(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var event domain.CarNotificationEvent
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&event); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(event)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	switch event.Type {
	case "car_added":
		err = h.notificServices.CarRegistered(ctx, data)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	case "oil_changed":
		err = h.notificServices.OilChange(ctx, data)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}
