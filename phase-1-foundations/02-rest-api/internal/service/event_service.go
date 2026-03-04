package service

import (
	"context"
	"log"

	"github.com/google/uuid"

	"github.com/hyunseung1119/backend-phase1/internal/model"
	"github.com/hyunseung1119/backend-phase1/internal/repository"
)

// EventService contains business logic for events.
// Pure logic — no HTTP concerns here.
type EventService struct {
	repo *repository.EventRepository
}

func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) CreateEvent(ctx context.Context, req model.CreateEventRequest) (model.Event, *model.AppError) {
	// 비즈니스 규칙: 오픈 날짜는 이벤트 날짜 이전이어야 함
	if !req.OpenDate.Before(req.EventDate) {
		return model.Event{}, model.ErrBadRequest("open_date must be before event_date")
	}

	event, err := s.repo.Create(ctx, req)
	if err != nil {
		log.Printf("ERROR creating event: %v", err)
		return model.Event{}, model.ErrInternal()
	}

	return event, nil
}

func (s *EventService) GetEvent(ctx context.Context, id uuid.UUID) (model.Event, *model.AppError) {
	event, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("ERROR getting event %s: %v", id, err)
		return model.Event{}, model.ErrInternal()
	}

	// zero UUID = not found
	if event.ID == uuid.Nil {
		return model.Event{}, model.ErrNotFound("event")
	}

	return event, nil
}

func (s *EventService) ListEvents(ctx context.Context, params model.PaginationParams) (model.PaginatedResponse[model.Event], *model.AppError) {
	params.Defaults()

	events, totalCount, err := s.repo.List(ctx, params.Limit, params.Offset())
	if err != nil {
		log.Printf("ERROR listing events: %v", err)
		return model.PaginatedResponse[model.Event]{}, model.ErrInternal()
	}

	if events == nil {
		events = []model.Event{}
	}

	totalPages := totalCount / params.Limit
	if totalCount%params.Limit > 0 {
		totalPages++
	}

	return model.PaginatedResponse[model.Event]{
		Data:       events,
		Page:       params.Page,
		Limit:      params.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}

func (s *EventService) UpdateEvent(ctx context.Context, id uuid.UUID, req model.UpdateEventRequest) (model.Event, *model.AppError) {
	// 존재 여부 먼저 확인
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("ERROR checking event %s: %v", id, err)
		return model.Event{}, model.ErrInternal()
	}
	if existing.ID == uuid.Nil {
		return model.Event{}, model.ErrNotFound("event")
	}

	event, err := s.repo.Update(ctx, id, req)
	if err != nil {
		log.Printf("ERROR updating event %s: %v", id, err)
		return model.Event{}, model.ErrInternal()
	}

	return event, nil
}

func (s *EventService) DeleteEvent(ctx context.Context, id uuid.UUID) *model.AppError {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		log.Printf("ERROR deleting event %s: %v", id, err)
		return model.ErrNotFound("event")
	}
	return nil
}
