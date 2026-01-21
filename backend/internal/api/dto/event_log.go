package dto

import (
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/google/uuid"
)

// EventLogResponse represents the response for an event log
type EventLogResponse struct {
	ID        uuid.UUID              `json:"id"`
	EventID   uuid.UUID              `json:"event_id"`
	MessageMD string                 `json:"message_md"`
	Source    domain.LogSource       `json:"source"`
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
}

// ToEventLogResponse converts a domain event log to a response
func ToEventLogResponse(log *domain.EventLog) *EventLogResponse {
	return &EventLogResponse{
		ID:        log.ID,
		EventID:   log.EventID,
		MessageMD: log.MessageMD,
		Source:    log.Source,
		Metadata:  log.Metadata,
		Timestamp: log.Timestamp,
	}
}

// ToEventLogListResponse converts a slice of domain event logs to responses
func ToEventLogListResponse(logs []*domain.EventLog) []*EventLogResponse {
	responses := make([]*EventLogResponse, len(logs))
	for i, log := range logs {
		responses[i] = ToEventLogResponse(log)
	}
	return responses
}
