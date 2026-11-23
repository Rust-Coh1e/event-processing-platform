package service

import (
	"context"
	"encoding/json"
	"errors"
	"event-processing-platform/internal/config"
	"event-processing-platform/internal/domain"
	"event-processing-platform/internal/repository/postgres"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateEventIdempotency(t *testing.T) {

	// TODO: подключиться к тестовой БД
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		t.Fatal("Error in env file")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.TestDB)
	if err != nil {
		t.Fatalf("failed to create db pool %v", err)
	}
	// Гарантируем закрытие соединений при выходе из main
	t.Cleanup(func() {
		pool.Close()
	})

	pingCtx, close := context.WithTimeout(ctx, time.Second*10)
	defer close()

	if err := pool.Ping(pingCtx); err != nil {
		t.Fatalf("failed to ping db %v", err)
	}
	schema, err := os.ReadFile("../../init-db/init.sql")
	if err != nil {
		t.Fatalf("read database schema: %v", err)
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		t.Fatalf("apply database schema: %v", err)
	}
	// TODO: создать EventRepo
	eventRepo := postgres.NewEventRepo(pool)
	// TODO: создать EventService

	eventService := NewEventService(eventRepo)

	// TODO: подготовить один EventRequest

	eventReq := domain.EventRequest{
		EventID:    uuid.New(),
		DeviceID:   "test-sensor-1",
		EventType:  "crack",
		OccurredAt: time.Now(),
		Payload: json.RawMessage(`{
        "temperature": 95.5,
        "threshold": 90,
        "status": "critical"
    	}`),
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			ctx,
			"DELETE FROM events WHERE event_id = $1",
			eventReq.EventID,
		)

		if err != nil {
			t.Errorf("cleanup event: %v", err)
		}
	})

	// Первый вызов CreateEvent
	firstID, created, err := eventService.CreateEvent(ctx, eventReq)
	if err != nil {
		t.Fatalf("first CreateEvent: %v", err)
	}
	if !created {
		t.Fatal("first CreateEvent: expected a new event")
	}

	// Второй вызов CreateEvent
	secondID, created, err := eventService.CreateEvent(ctx, eventReq)
	if errors.Is(err, errors.New("ErrEventConflict")) {
		t.Fatalf("expected err got nil")
	}
	if created {
		t.Fatalf("third CreateEvent: got id=%d, created=%t; want id=%d, created=false", secondID, created, firstID)
	}

	// Третий вызов с изменённым payload
	modifiedReq := eventReq
	modifiedReq.Payload = json.RawMessage(`{"temperature":120}`)

	thirdID, created, err := eventService.CreateEvent(ctx, modifiedReq)

	if errors.Is(err, errors.New("ErrEventConflict")) {
		t.Fatalf("expected err got nil")
	}
	if created {
		t.Fatalf("third CreateEvent: got id=%d, created=%t; want id=%d, created=false", thirdID, created, firstID)
	}
}
