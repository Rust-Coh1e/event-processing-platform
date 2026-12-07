package http

import (
	"context"
	"encoding/json"
	"errors"
	"event-processing-platform/internal/domain"
	"event-processing-platform/internal/service"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type EventService interface {
	CreateEvent(ctx context.Context, req domain.EventRequest) (int, bool, error)
	GetByID(ctx context.Context, id int) (domain.EventRepoRec, error)
	List(ctx context.Context, filter domain.EventsFilter) (domain.EventsListResult, error)
}

type EventHandler struct {
	service EventService
}

func NewEventHandler(service EventService) EventHandler {
	return EventHandler{
		service: service,
	}
}

// var (
// 	ErrValidation     = errors.New("validation failed")
// 	ErrEventDuplicate = errors.New("event already exists")
// )

func (event *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	req, err := domain.DecodeAndValidate[domain.EventRequest](w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, new, err := event.service.CreateEvent(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, service.ErrEventDuplicate):
			http.Error(w, "Already exist: "+err.Error(), http.StatusConflict)
		default:
			http.Error(w, "DB problems", http.StatusServiceUnavailable)
		}
		return
	}

	data, err := json.Marshal(map[string]int{"id": id})
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if new {
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(200)
	}
	_, _ = w.Write(data)
}

func (event *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := domain.EventsFilter{
		Limit:  30,
		Offset: 0,
	}

	if deviceID := query.Get("device_id"); deviceID != "" {
		filter.DeviceID = &deviceID
	}

	if eventType := query.Get("event_type"); eventType != "" {
		filter.EventType = &eventType
	}

	if from := query.Get("from"); from != "" {
		fromTime, err := time.Parse(time.RFC3339, from)
		if err != nil {
			http.Error(w, "Bad time format, use RFC3339< example 2026-12-07T13:08:00Z", http.StatusBadRequest)
			return
		}

		filter.From = &fromTime
	}

	if to := query.Get("to"); to != "" {
		toTime, err := time.Parse(time.RFC3339, to)
		if err != nil {
			http.Error(w, "Bad time format, use RFC3339< example 2026-12-07T13:08:00Z", http.StatusBadRequest)
			return
		}

		filter.To = &toTime
	}

	if limit := query.Get("limit"); limit != "" {
		limitInt, err := strconv.Atoi(limit)
		if err != nil {
			http.Error(w, "Limit must be int number", http.StatusBadRequest)
			return
		}
		if limitInt < 1 || limitInt > 100 {
			http.Error(w, "limit must be in range (0;100)", http.StatusBadRequest)
			return
		}

		filter.Limit = limitInt
	}

	if offset := query.Get("offset"); offset != "" {
		offsetInt, err := strconv.Atoi(offset)
		if err != nil {
			http.Error(w, "Offset must be int number", http.StatusBadRequest)
			return
		}
		if offsetInt < 0 {
			http.Error(w, "limit must be positive", http.StatusBadRequest)
			return
		}

		filter.Offset = offsetInt
	}
	// 	{
	// "items": [
	// 	{
	// 	"id": 42,
	// 	"event_id": "fbc6b03d-13ad-4e92-b8a5-a0a8dbde1641",
	// 	"device_id": "sensor-001",
	// 	"event_type": "temperature_exceeded",
	// 	"occurred_at": "2026-11-16T10:00:00Z",
	// 	"payload": {"temperature": 95.5},
	// 	"created_at": "2026-11-16T10:00:01Z"
	// 	}
	// ],
	// "limit": 10,
	// "offset": 0,
	// "total": 1
	// }

	// Now we have full filter and validated params in it

	results, err := event.service.List(r.Context(), filter)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(results); err != nil {
		slog.Error("failed to encode events", "error", err)
	}
}

func (event *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "Bad request: need id", http.StatusBadRequest)
		return
	}
	idI, err := strconv.Atoi(id)
	if err != nil {
		errStr := fmt.Sprintf("Error convertint int:%v", err)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}
	if idI <= 0 {
		http.Error(w, "ID mustbe positive", http.StatusBadRequest)
		return
	}
	res, err := event.service.GetByID(r.Context(), idI)
	if err != nil {
		if errors.Is(err, domain.ErrEventNotFound) {
			http.Error(w, "event not found", http.StatusNotFound)
			return
		}
		errStr := fmt.Sprintf("DB err: %v", err)
		http.Error(w, errStr, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json;")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, "Ошибка кодирования", http.StatusInternalServerError)
		return
	}

}
