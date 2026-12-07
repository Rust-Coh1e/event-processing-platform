package http

import (
	"context"
	"encoding/json"
	"errors"
	"event-processing-platform/internal/domain"
	"event-processing-platform/internal/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

type EventService interface {
	CreateEvent(ctx context.Context, req domain.EventRequest) (int, bool, error)
	GetByID(ctx context.Context, id int) (domain.EventRepoRec, error)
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
	filter := r.URL.Query()

}

func (event *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "Bad request: need id", http.StatusBadRequest)
		return
	}
	idI, err := strconv.Atoi(id)
	if err != nil {
		errStr := fmt.Sprintf("Error convertint int:%w", err)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}
	res, err := event.service.GetByID(r.Context(), idI)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Not found", http.StatusNotFound)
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
