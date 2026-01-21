package dto

import (
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/google/uuid"
)

// CreateEventRequest represents the request to create an event
type CreateEventRequest struct {
	Title     string `json:"title" binding:"required,min=1,max=255"`
	ContentMD string `json:"content_md" binding:"required"`
	Priority  int    `json:"priority" binding:"required,min=1,max=4"`
}

// UpdateEventRequest represents the request to update an event
type UpdateEventRequest struct {
	Title     *string `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	ContentMD *string `json:"content_md,omitempty"`
	Priority  *int    `json:"priority,omitempty" binding:"omitempty,min=1,max=4"`
}

// EventResponse represents the response for an event
type EventResponse struct {
	ID                  uuid.UUID               `json:"id"`
	Title               string                  `json:"title"`
	ContentMD           string                  `json:"content_md"`
	Priority            int                     `json:"priority"`
	Status              domain.EventStatus      `json:"status"`
	CurrentProcessor    *string                 `json:"current_processor,omitempty"`
	CandidateProcessors []domain.ProcessorScore `json:"candidate_processors"`
	CreatedAt           time.Time               `json:"created_at"`
	UpdatedAt           time.Time               `json:"updated_at"`
}

// EventListResponse represents a paginated list of events
type EventListResponse struct {
	Events []*EventResponse `json:"events"`
	Total  int              `json:"total"`
}

// ConfirmProcessorRequest represents the request to confirm a processor
type ConfirmProcessorRequest struct {
	ProcessorName string `json:"processor_name" binding:"required"`
}

// AssignProcessorRequest represents the request to manually assign a processor
type AssignProcessorRequest struct {
	ProcessorName string `json:"processor_name" binding:"required"`
}

// ToEventResponse converts a domain event to a response
func ToEventResponse(event *domain.Event) *EventResponse {
	return &EventResponse{
		ID:                  event.ID,
		Title:               event.Title,
		ContentMD:           event.ContentMD,
		Priority:            event.Priority,
		Status:              event.Status,
		CurrentProcessor:    event.CurrentProcessor,
		CandidateProcessors: event.CandidateProcessors,
		CreatedAt:           event.CreatedAt,
		UpdatedAt:           event.UpdatedAt,
	}
}

// ToEventListResponse converts a slice of domain events to a list response
func ToEventListResponse(events []*domain.Event, total int) *EventListResponse {
	responses := make([]*EventResponse, len(events))
	for i, event := range events {
		responses[i] = ToEventResponse(event)
	}
	return &EventListResponse{
		Events: responses,
		Total:  total,
	}
}
