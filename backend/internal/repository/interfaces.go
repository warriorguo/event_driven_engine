package repository

import (
	"context"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/google/uuid"
)

// EventFilter defines filters for querying events
type EventFilter struct {
	Status    *domain.EventStatus
	Processor *string
	Priority  *int
	Limit     int
	Offset    int
}

// EventRepository defines the interface for event persistence
type EventRepository interface {
	Create(ctx context.Context, event *domain.Event) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	Update(ctx context.Context, event *domain.Event) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter EventFilter) ([]*domain.Event, error)
	Count(ctx context.Context, filter EventFilter) (int, error)
}

// ProcessorRepository defines the interface for processor persistence
type ProcessorRepository interface {
	Create(ctx context.Context, processor *domain.Processor) error
	GetByName(ctx context.Context, name string) (*domain.Processor, error)
	Update(ctx context.Context, processor *domain.Processor) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context, enabledOnly bool) ([]*domain.Processor, error)
}

// EventLogRepository defines the interface for event log persistence
type EventLogRepository interface {
	Create(ctx context.Context, log *domain.EventLog) error
	GetByEventID(ctx context.Context, eventID uuid.UUID) ([]*domain.EventLog, error)
}

// SettingsRepository defines the interface for settings persistence
type SettingsRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	GetAll(ctx context.Context) (map[string]string, error)
}
