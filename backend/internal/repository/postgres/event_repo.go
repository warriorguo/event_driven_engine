package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/example/event_driven_engine/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// eventRow represents the database row structure
type eventRow struct {
	ID                  uuid.UUID `db:"id"`
	Title               string    `db:"title"`
	ContentMD           string    `db:"content_md"`
	Priority            int       `db:"priority"`
	Status              string    `db:"status"`
	CurrentProcessor    *string   `db:"current_processor"`
	CandidateProcessors []byte    `db:"candidate_processors"`
	CreatedAt           time.Time `db:"created_at"`
	UpdatedAt           time.Time `db:"updated_at"`
}

// EventRepository implements repository.EventRepository
type EventRepository struct {
	db *sqlx.DB
}

// NewEventRepository creates a new EventRepository
func NewEventRepository(db *sqlx.DB) *EventRepository {
	return &EventRepository{db: db}
}

// Create inserts a new event
func (r *EventRepository) Create(ctx context.Context, event *domain.Event) error {
	candidatesJSON, err := json.Marshal(event.CandidateProcessors)
	if err != nil {
		return fmt.Errorf("failed to marshal candidates: %w", err)
	}

	query := `
		INSERT INTO events (id, title, content_md, priority, status, current_processor, candidate_processors, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = r.db.ExecContext(ctx, query,
		event.ID,
		event.Title,
		event.ContentMD,
		event.Priority,
		event.Status,
		event.CurrentProcessor,
		candidatesJSON,
		event.CreatedAt,
		event.UpdatedAt,
	)
	return err
}

// GetByID retrieves an event by ID
func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	var row eventRow
	query := `SELECT id, title, content_md, priority, status, current_processor, candidate_processors, created_at, updated_at FROM events WHERE id = $1`
	err := r.db.GetContext(ctx, &row, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return r.rowToEvent(&row)
}

// Update updates an existing event
func (r *EventRepository) Update(ctx context.Context, event *domain.Event) error {
	candidatesJSON, err := json.Marshal(event.CandidateProcessors)
	if err != nil {
		return fmt.Errorf("failed to marshal candidates: %w", err)
	}

	event.UpdatedAt = time.Now()
	query := `
		UPDATE events
		SET title = $2, content_md = $3, priority = $4, status = $5,
		    current_processor = $6, candidate_processors = $7, updated_at = $8
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		event.ID,
		event.Title,
		event.ContentMD,
		event.Priority,
		event.Status,
		event.CurrentProcessor,
		candidatesJSON,
		event.UpdatedAt,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("event not found")
	}
	return nil
}

// Delete removes an event
func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM events WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("event not found")
	}
	return nil
}

// List retrieves events with optional filters
func (r *EventRepository) List(ctx context.Context, filter repository.EventFilter) ([]*domain.Event, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.Processor != nil {
		conditions = append(conditions, fmt.Sprintf("current_processor = $%d", argIndex))
		args = append(args, *filter.Processor)
		argIndex++
	}
	if filter.Priority != nil {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIndex))
		args = append(args, *filter.Priority)
		argIndex++
	}

	query := `SELECT id, title, content_md, priority, status, current_processor, candidate_processors, created_at, updated_at FROM events`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var rows []eventRow
	err := r.db.SelectContext(ctx, &rows, query, args...)
	if err != nil {
		return nil, err
	}

	events := make([]*domain.Event, 0, len(rows))
	for _, row := range rows {
		event, err := r.rowToEvent(&row)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

// Count returns the count of events matching the filter
func (r *EventRepository) Count(ctx context.Context, filter repository.EventFilter) (int, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.Processor != nil {
		conditions = append(conditions, fmt.Sprintf("current_processor = $%d", argIndex))
		args = append(args, *filter.Processor)
		argIndex++
	}
	if filter.Priority != nil {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIndex))
		args = append(args, *filter.Priority)
		argIndex++
	}

	query := `SELECT COUNT(*) FROM events`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var count int
	err := r.db.GetContext(ctx, &count, query, args...)
	return count, err
}

func (r *EventRepository) rowToEvent(row *eventRow) (*domain.Event, error) {
	var candidates []domain.ProcessorScore
	if len(row.CandidateProcessors) > 0 {
		if err := json.Unmarshal(row.CandidateProcessors, &candidates); err != nil {
			return nil, fmt.Errorf("failed to unmarshal candidates: %w", err)
		}
	}

	return &domain.Event{
		ID:                  row.ID,
		Title:               row.Title,
		ContentMD:           row.ContentMD,
		Priority:            row.Priority,
		Status:              domain.EventStatus(row.Status),
		CurrentProcessor:    row.CurrentProcessor,
		CandidateProcessors: candidates,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}, nil
}
