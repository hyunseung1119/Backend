package model

import (
	"time"

	"github.com/google/uuid"
)

// Event represents a concert/show that can be booked.
type Event struct {
	ID         uuid.UUID  `json:"id"`
	Title      string     `json:"title"`
	Venue      string     `json:"venue"`
	EventDate  time.Time  `json:"event_date"`
	OpenDate   time.Time  `json:"open_date"`
	TotalSeats int        `json:"total_seats"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// EventStatus constants
const (
	EventStatusUpcoming = "upcoming"
	EventStatusOpen     = "open"
	EventStatusSoldout  = "soldout"
	EventStatusClosed   = "closed"
)

// CreateEventRequest is the input for creating an event.
type CreateEventRequest struct {
	Title      string    `json:"title" binding:"required,min=1,max=200"`
	Venue      string    `json:"venue" binding:"required,min=1,max=200"`
	EventDate  time.Time `json:"event_date" binding:"required"`
	OpenDate   time.Time `json:"open_date" binding:"required"`
	TotalSeats int       `json:"total_seats" binding:"required,min=1"`
}

// UpdateEventRequest is the input for updating an event.
type UpdateEventRequest struct {
	Title      *string    `json:"title,omitempty" binding:"omitempty,min=1,max=200"`
	Venue      *string    `json:"venue,omitempty" binding:"omitempty,min=1,max=200"`
	EventDate  *time.Time `json:"event_date,omitempty"`
	OpenDate   *time.Time `json:"open_date,omitempty"`
	TotalSeats *int       `json:"total_seats,omitempty" binding:"omitempty,min=1"`
	Status     *string    `json:"status,omitempty"`
}

// Seat represents a single seat in an event.
type Seat struct {
	ID        uuid.UUID  `json:"id"`
	EventID   uuid.UUID  `json:"event_id"`
	Section   string     `json:"section"`
	RowNum    int        `json:"row_num"`
	SeatNum   int        `json:"seat_num"`
	Grade     string     `json:"grade"`
	Price     int        `json:"price"`
	Status    string     `json:"status"`
	HeldUntil *time.Time `json:"held_until,omitempty"`
}

// SeatStatus constants
const (
	SeatStatusAvailable = "available"
	SeatStatusHeld      = "held"
	SeatStatusReserved  = "reserved"
)

// PaginationParams holds pagination parameters.
type PaginationParams struct {
	Page  int `form:"page" binding:"omitempty,min=1"`
	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

// Defaults sets default values for pagination.
func (p *PaginationParams) Defaults() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.Limit == 0 {
		p.Limit = 20
	}
}

// Offset calculates the SQL offset.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.Limit
}

// PaginatedResponse wraps a list response with pagination info.
type PaginatedResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalCount int `json:"total_count"`
	TotalPages int `json:"total_pages"`
}
