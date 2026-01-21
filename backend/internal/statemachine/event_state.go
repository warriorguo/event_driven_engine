package statemachine

import (
	"fmt"

	"github.com/example/event_driven_engine/backend/internal/domain"
)

// EventStateMachine handles event state transitions
type EventStateMachine struct {
	validTransitions map[domain.EventStatus][]domain.EventStatus
}

// NewEventStateMachine creates a new state machine with valid transitions
func NewEventStateMachine() *EventStateMachine {
	return &EventStateMachine{
		validTransitions: map[domain.EventStatus][]domain.EventStatus{
			domain.EventStatusNew: {
				domain.EventStatusClassified,
			},
			domain.EventStatusClassified: {
				domain.EventStatusProcessing,
				domain.EventStatusNew, // re-classify
			},
			domain.EventStatusProcessing: {
				domain.EventStatusWaiting,
				domain.EventStatusProcessed,
				domain.EventStatusReopened,
			},
			domain.EventStatusWaiting: {
				domain.EventStatusProcessing,
				domain.EventStatusProcessed,
			},
			domain.EventStatusProcessed: {
				domain.EventStatusReopened,
			},
			domain.EventStatusReopened: {
				domain.EventStatusClassified,
				domain.EventStatusProcessing,
			},
		},
	}
}

// CanTransition checks if a transition from one status to another is valid
func (sm *EventStateMachine) CanTransition(from, to domain.EventStatus) bool {
	validTargets, exists := sm.validTransitions[from]
	if !exists {
		return false
	}
	for _, target := range validTargets {
		if target == to {
			return true
		}
	}
	return false
}

// Transition attempts to transition an event to a new status
func (sm *EventStateMachine) Transition(event *domain.Event, to domain.EventStatus) error {
	if !sm.CanTransition(event.Status, to) {
		return fmt.Errorf("invalid transition from %s to %s", event.Status, to)
	}
	event.Status = to
	return nil
}

// GetValidTransitions returns all valid target states from a given state
func (sm *EventStateMachine) GetValidTransitions(from domain.EventStatus) []domain.EventStatus {
	return sm.validTransitions[from]
}
