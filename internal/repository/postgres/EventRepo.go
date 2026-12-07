package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"event-processing-platform/internal/domain"
	"fmt"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepo struct {
	pool *pgxpool.Pool
}

func NewEventRepo(pl *pgxpool.Pool) EventRepo {
	return EventRepo{
		pool: pl,
	}
}

func (ER EventRepo) ExistsByID(ctx context.Context, event_id uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM events WHERE event_id = $1)`

	var exists bool

	err := ER.pool.QueryRow(ctx, query, event_id).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil

}

var JSONRawComparer = cmp.Comparer(func(x, y json.RawMessage) bool {
	if len(x) == 0 && len(y) == 0 {
		return true
	}
	var vx, vy any
	if err := json.Unmarshal(x, &vx); err != nil {
		return false
	}
	if err := json.Unmarshal(y, &vy); err != nil {
		return false
	}
	return cmp.Equal(vx, vy)
})

func EqualEvents(a, b domain.Event) bool {
	return cmp.Equal(a, b, JSONRawComparer)
}

func (ER EventRepo) Save(ctx context.Context, req domain.Event) (int, bool, error) {
	query := `INSERT INTO events (event_id, device_id, event_type, occurred_at, payload)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (event_id) DO NOTHING
				RETURNING id`
	var id int
	// var created bool

	err := ER.pool.QueryRow(
		ctx,
		query,
		req.EventID,
		req.DeviceID,
		req.EventType,
		req.OccurredAt,
		req.Payload,
		// req.CreatedAt,
	).Scan(&id)

	switch {
	case err == nil:
		// Новое событие
		return id, true, nil

	case errors.Is(err, pgx.ErrNoRows):
		query := `
			SELECT id, event_id, device_id, event_type, occurred_at, payload
			FROM events
			WHERE event_id = $1
		`

		var event domain.Event
		err = ER.pool.QueryRow(ctx, query, req.EventID).Scan(
			&id,
			&event.EventID,
			&event.DeviceID,
			&event.EventType,
			&event.OccurredAt,
			&event.Payload,
		)
		if err != nil {
			return 0, false, fmt.Errorf("get existing event: %w", err)
		}

		// сравнял поля для проверки
		req.CreatedAt = event.CreatedAt

		if diff := cmp.Diff(event, req, JSONRawComparer); diff != "" {
			return 0, false, fmt.Errorf("ErrEventConflict")
		}
		return id, false, nil

	default:
		// Настоящая ошибка PostgreSQL
		return 0, false, err
	}
}

func (ER EventRepo) GetByID(ctx context.Context, id int) (domain.EventRepoRec, error) {
	var res domain.EventRepoRec
	query := `SELECT id, event_id, device_id, event_type, occurred_at, payload, created_at FROM events
			  WHERE id = $1 `
	err := ER.pool.QueryRow(ctx, query, id).Scan(
		&res.ID,
		&res.EventID,
		&res.DeviceID,
		&res.EventType,
		&res.OccurredAt,
		&res.Payload,
		&res.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.EventRepoRec{},
				fmt.Errorf("get event by id %d: %w", id, domain.ErrEventNotFound)
		}
		return res, err // При подобном ответе проверить ErrNoRows
	}
	return res, err
}

func (ER EventRepo) List(ctx context.Context, filter domain.EventsFilter) (domain.EventsListResult, error) {

	tx, err := ER.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})

	if err != nil {
		return domain.EventsListResult{}, fmt.Errorf("Failed to start tx: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
    SELECT id, event_id, device_id, event_type,
           occurred_at, payload, created_at
    FROM events
    WHERE ($1::text IS NULL OR device_id = $1)
      AND ($2::text IS NULL OR event_type = $2)
      AND ($3::timestamptz IS NULL OR occurred_at >= $3)
      AND ($4::timestamptz IS NULL OR occurred_at < $4)
    ORDER BY occurred_at DESC, id DESC
    LIMIT $5 OFFSET $6
	`

	rows, err := tx.Query(
		ctx,
		query,
		filter.DeviceID,
		filter.EventType,
		filter.From,
		filter.To,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return domain.EventsListResult{}, err
	}
	defer rows.Close()

	res := domain.NewEventsListResult()
	for rows.Next() {
		var event domain.EventRepoRec
		if err := rows.Scan(&event.ID, &event.EventID, &event.DeviceID, &event.EventType, &event.OccurredAt, &event.Payload, &event.CreatedAt); err != nil {
			return *res, err
		}
		res.Events = append(res.Events, event)
		// res.Total++
	}

	rows.Close()

	queryTotal := `SELECT COUNT(*)
	FROM events
	WHERE ($1::text IS NULL OR device_id = $1)
	AND ($2::text IS NULL OR event_type = $2)
	AND ($3::timestamptz IS NULL OR occurred_at >= $3)
	AND ($4::timestamptz IS NULL OR occurred_at < $4)`

	err = tx.QueryRow(
		ctx,
		queryTotal,
		filter.DeviceID,
		filter.EventType,
		filter.From,
		filter.To,
	).Scan(&res.Total)

	if err != nil {
		return domain.EventsListResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.EventsListResult{}, fmt.Errorf("Err when commit: %w", err)
	}

	res.Limit = filter.Limit
	res.Offset = filter.Offset

	return *res, nil
}
