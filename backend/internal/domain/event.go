package domain

import (
	"time"

	"github.com/google/uuid"
)

// EventStatus represents the current state of an event
type EventStatus string

const (
	EventStatusNew        EventStatus = "NEW"
	EventStatusClassified EventStatus = "CLASSIFIED"
	EventStatusProcessing EventStatus = "PROCESSING"
	EventStatusWaiting    EventStatus = "WAITING"
	EventStatusProcessed  EventStatus = "PROCESSED"
	EventStatusReopened   EventStatus = "REOPENED"
)

// Event represents an incoming event to be processed
type Event struct {
	ID                  uuid.UUID        `json:"id" db:"id"`
	Title               string           `json:"title" db:"title"`
	ContentMD           string           `json:"content_md" db:"content_md"`
	Priority            int              `json:"priority" db:"priority"`
	Status              EventStatus      `json:"status" db:"status"`
	CurrentProcessor    *string          `json:"current_processor,omitempty" db:"current_processor"`
	CandidateProcessors []ProcessorScore `json:"candidate_processors" db:"-"`
	CreatedAt           time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at" db:"updated_at"`
}

// ProcessorScore represents a candidate processor with its confidence score
type ProcessorScore struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

// NewEvent creates a new event with default values
func NewEvent(title, contentMD string, priority int) *Event {
	now := time.Now()
	return &Event{
		ID:                  uuid.New(),
		Title:               title,
		ContentMD:           contentMD,
		Priority:            priority,
		Status:              EventStatusNew,
		CandidateProcessors: []ProcessorScore{},
		CreatedAt:           now,
		UpdatedAt:           now,
	}
}

// ValidPriorities returns valid priority range
func ValidPriorities() (min, max int) {
	return 1, 4
}

// IsValidPriority checks if priority is within valid range
func IsValidPriority(p int) bool {
	min, max := ValidPriorities()
	return p >= min && p <= max
}
