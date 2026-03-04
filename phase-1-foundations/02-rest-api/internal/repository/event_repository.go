package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hyunseung1119/backend-phase1/internal/model"
)

// EventRepository handles event persistence.
// Uses raw SQL with pgx — similar pattern to sqlc generated code.
type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, req model.CreateEventRequest) (model.Event, error) {
	var event model.Event

	err := r.db.QueryRow(ctx,
		`INSERT INTO events (title, venue, event_date, open_date, total_seats, status)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, title, venue, event_date, open_date, total_seats, status, created_at, updated_at`,
		req.Title, req.Venue, req.EventDate, req.OpenDate, req.TotalSeats, model.EventStatusUpcoming,
	).Scan(
		&event.ID, &event.Title, &event.Venue, &event.EventDate,
		&event.OpenDate, &event.TotalSeats, &event.Status,
		&event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		return model.Event{}, fmt.Errorf("insert event: %w", err)
	}

	return event, nil
}

func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Event, error) {
	var event model.Event

	err := r.db.QueryRow(ctx,
		`SELECT id, title, venue, event_date, open_date, total_seats, status, created_at, updated_at
		 FROM events WHERE id = $1`,
		id,
	).Scan(
		&event.ID, &event.Title, &event.Venue, &event.EventDate,
		&event.OpenDate, &event.TotalSeats, &event.Status,
		&event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Event{}, nil
		}
		return model.Event{}, fmt.Errorf("get event by id: %w", err)
	}

	return event, nil
}

func (r *EventRepository) List(ctx context.Context, limit, offset int) ([]model.Event, int, error) {
	// 총 개수 조회
	var totalCount int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("count events: %w", err)
	}

	// 목록 조회
	rows, err := r.db.Query(ctx,
		`SELECT id, title, venue, event_date, open_date, total_seats, status, created_at, updated_at
		 FROM events
		 ORDER BY event_date ASC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var events []model.Event
	for rows.Next() {
		var e model.Event
		if err := rows.Scan(
			&e.ID, &e.Title, &e.Venue, &e.EventDate,
			&e.OpenDate, &e.TotalSeats, &e.Status,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, e)
	}

	return events, totalCount, nil
}

func (r *EventRepository) Update(ctx context.Context, id uuid.UUID, req model.UpdateEventRequest) (model.Event, error) {
	var event model.Event

	// 동적 업데이트: 필드가 nil이 아닌 것만 업데이트
	// COALESCE 패턴으로 안전하게 처리
	err := r.db.QueryRow(ctx,
		`UPDATE events SET
			title = COALESCE($2, title),
			venue = COALESCE($3, venue),
			event_date = COALESCE($4, event_date),
			open_date = COALESCE($5, open_date),
			total_seats = COALESCE($6, total_seats),
			status = COALESCE($7, status),
			updated_at = now()
		 WHERE id = $1
		 RETURNING id, title, venue, event_date, open_date, total_seats, status, created_at, updated_at`,
		id, req.Title, req.Venue, req.EventDate, req.OpenDate, req.TotalSeats, req.Status,
	).Scan(
		&event.ID, &event.Title, &event.Venue, &event.EventDate,
		&event.OpenDate, &event.TotalSeats, &event.Status,
		&event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Event{}, nil
		}
		return model.Event{}, fmt.Errorf("update event: %w", err)
	}

	return event, nil
}

func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("event not found")
	}
	return nil
}

// ListUpcoming returns events where open_date is in the future.
func (r *EventRepository) ListUpcoming(ctx context.Context, limit int) ([]model.Event, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, title, venue, event_date, open_date, total_seats, status, created_at, updated_at
		 FROM events
		 WHERE event_date > $1
		 ORDER BY event_date ASC
		 LIMIT $2`,
		time.Now(), limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list upcoming events: %w", err)
	}
	defer rows.Close()

	var events []model.Event
	for rows.Next() {
		var e model.Event
		if err := rows.Scan(
			&e.ID, &e.Title, &e.Venue, &e.EventDate,
			&e.OpenDate, &e.TotalSeats, &e.Status,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, e)
	}

	return events, nil
}
