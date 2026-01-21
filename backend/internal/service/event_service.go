package service

import (
	"context"
	"fmt"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/example/event_driven_engine/backend/internal/repository"
	"github.com/example/event_driven_engine/backend/internal/statemachine"
	"github.com/google/uuid"
)

// EventService handles event business logic
type EventService struct {
	eventRepo    repository.EventRepository
	logRepo      repository.EventLogRepository
	stateMachine *statemachine.EventStateMachine
}

// NewEventService creates a new EventService
func NewEventService(
	eventRepo repository.EventRepository,
	logRepo repository.EventLogRepository,
) *EventService {
	return &EventService{
		eventRepo:    eventRepo,
		logRepo:      logRepo,
		stateMachine: statemachine.NewEventStateMachine(),
	}
}

// Create creates a new event
func (s *EventService) Create(ctx context.Context, title, contentMD string, priority int) (*domain.Event, error) {
	if !domain.IsValidPriority(priority) {
		min, max := domain.ValidPriorities()
		return nil, fmt.Errorf("priority must be between %d and %d", min, max)
	}

	event := domain.NewEvent(title, contentMD, priority)
	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	// Log event creation
	log := domain.NewEventLog(event.ID, "Event created", domain.LogSourceSystem, nil)
	if err := s.logRepo.Create(ctx, log); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("failed to create event log: %v\n", err)
	}

	return event, nil
}

// GetByID retrieves an event by ID
func (s *EventService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return s.eventRepo.GetByID(ctx, id)
}

// Update updates an event
func (s *EventService) Update(ctx context.Context, id uuid.UUID, title, contentMD *string, priority *int) (*domain.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	if event == nil {
		return nil, fmt.Errorf("event not found")
	}

	if title != nil {
		event.Title = *title
	}
	if contentMD != nil {
		event.ContentMD = *contentMD
	}
	if priority != nil {
		if !domain.IsValidPriority(*priority) {
			min, max := domain.ValidPriorities()
			return nil, fmt.Errorf("priority must be between %d and %d", min, max)
		}
		event.Priority = *priority
	}

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to update event: %w", err)
	}

	return event, nil
}

// Delete deletes an event
func (s *EventService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.eventRepo.Delete(ctx, id)
}

// List lists events with optional filters
func (s *EventService) List(ctx context.Context, filter repository.EventFilter) ([]*domain.Event, int, error) {
	events, err := s.eventRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}

	count, err := s.eventRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	return events, count, nil
}

// GetLogs retrieves logs for an event
func (s *EventService) GetLogs(ctx context.Context, eventID uuid.UUID) ([]*domain.EventLog, error) {
	return s.logRepo.GetByEventID(ctx, eventID)
}

// Transition transitions an event to a new status
func (s *EventService) Transition(ctx context.Context, event *domain.Event, to domain.EventStatus, logMessage string) error {
	if err := s.stateMachine.Transition(event, to); err != nil {
		return err
	}

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	if logMessage != "" {
		log := domain.NewEventLog(event.ID, logMessage, domain.LogSourceSystem, map[string]interface{}{
			"new_status": to,
		})
		if err := s.logRepo.Create(ctx, log); err != nil {
			fmt.Printf("failed to create event log: %v\n", err)
		}
	}

	return nil
}

// SetCandidateProcessors sets the candidate processors for an event
func (s *EventService) SetCandidateProcessors(ctx context.Context, event *domain.Event, candidates []domain.ProcessorScore) error {
	event.CandidateProcessors = candidates
	return s.eventRepo.Update(ctx, event)
}

// SetCurrentProcessor sets the current processor for an event
func (s *EventService) SetCurrentProcessor(ctx context.Context, event *domain.Event, processorName string) error {
	event.CurrentProcessor = &processorName
	return s.eventRepo.Update(ctx, event)
}

// AddLog adds a log entry for an event
func (s *EventService) AddLog(ctx context.Context, eventID uuid.UUID, message string, source domain.LogSource, metadata map[string]interface{}) error {
	log := domain.NewEventLog(eventID, message, source, metadata)
	return s.logRepo.Create(ctx, log)
}

// CanTransition checks if a transition is valid
func (s *EventService) CanTransition(from, to domain.EventStatus) bool {
	return s.stateMachine.CanTransition(from, to)
}
