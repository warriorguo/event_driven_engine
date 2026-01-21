package domain

import (
	"time"

	"github.com/google/uuid"
)

// LogSource represents the source of a log entry
type LogSource string

const (
	LogSourceSystem     LogSource = "SYSTEM"
	LogSourceClassifier LogSource = "CLASSIFIER"
	LogSourceProcessor  LogSource = "PROCESSOR"
	LogSourceUser       LogSource = "USER"
	LogSourceTool       LogSource = "TOOL"
)

// EventLog represents a log entry for an event
type EventLog struct {
	ID        uuid.UUID              `json:"id" db:"id"`
	EventID   uuid.UUID              `json:"event_id" db:"event_id"`
	MessageMD string                 `json:"message_md" db:"message_md"`
	Source    LogSource              `json:"source" db:"source"`
	Metadata  map[string]interface{} `json:"metadata" db:"-"`
	Timestamp time.Time              `json:"timestamp" db:"timestamp"`
}

// NewEventLog creates a new event log entry
func NewEventLog(eventID uuid.UUID, messageMD string, source LogSource, metadata map[string]interface{}) *EventLog {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	return &EventLog{
		ID:        uuid.New(),
		EventID:   eventID,
		MessageMD: messageMD,
		Source:    source,
		Metadata:  metadata,
		Timestamp: time.Now(),
	}
}
