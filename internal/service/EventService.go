package service

import (
	"context"
	"errors"
	"event-processing-platform/internal/domain"
	"fmt"

	"github.com/google/uuid"
)

var ErrEventNotFound = errors.New("event not found")

type EventRepo interface {
	ExistsByID(ctx context.Context, event_id uuid.UUID) (bool, error)
	Save(ctx context.Context, req domain.Event) (int, bool, error)
	GetByID(ctx context.Context, id int) (domain.EventRepoRec, error)
	List(ctx context.Context, filter domain.EventsFilter) (domain.EventsListResult, error)
}

type EventService struct {
	repo EventRepo
}

func NewEventService(repo EventRepo) EventService {
	return EventService{
		repo: repo,
	}
}

var (
	ErrValidation     = errors.New("validation failed")
	ErrEventDuplicate = errors.New("event already exists")
)

func (es EventService) CreateEvent(ctx context.Context, req domain.EventRequest) (int, bool, error) {
	// 1. Базовая валидация полей структуры
	if err := req.Validate(); err != nil {
		return 0, false, fmt.Errorf("%w: %w", ErrValidation, err)
	}

	// 2. Бизнес-валидация (требует обращения к БД)
	// exists, err := es.repo.ExistsByID(ctx, req.EventID)
	// if err != nil {
	// 	return 0, false, fmt.Errorf("failed to check event existence: %w", err)
	// }
	// if exists {
	// 	return 0, false, ErrEventDuplicate
	// }

	// 3. Создание и сохранение
	event := domain.NewEventFromRequest(req)
	var id int
	var new bool
	id, new, err := es.repo.Save(ctx, event)
	if err != nil {
		return 0, false, fmt.Errorf("failed to save event: %w", err)
	}

	return id, new, nil
}

func (es EventService) GetByID(ctx context.Context, id int) (domain.EventRepoRec, error) {
	return es.repo.GetByID(ctx, id)
}

func (es EventService) List(ctx context.Context, filter domain.EventsFilter) (domain.EventsListResult, error) {
	return es.repo.List(ctx, filter)
}
