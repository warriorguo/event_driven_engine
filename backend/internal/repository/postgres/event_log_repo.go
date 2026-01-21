package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// eventLogRow represents the database row structure
type eventLogRow struct {
	ID        uuid.UUID `db:"id"`
	EventID   uuid.UUID `db:"event_id"`
	MessageMD string    `db:"message_md"`
	Source    string    `db:"source"`
	Metadata  []byte    `db:"metadata"`
	Timestamp time.Time `db:"timestamp"`
}

// EventLogRepository implements repository.EventLogRepository
type EventLogRepository struct {
	db *sqlx.DB
}

// NewEventLogRepository creates a new EventLogRepository
func NewEventLogRepository(db *sqlx.DB) *EventLogRepository {
	return &EventLogRepository{db: db}
}

// Create inserts a new event log
func (r *EventLogRepository) Create(ctx context.Context, log *domain.EventLog) error {
	metadataJSON, err := json.Marshal(log.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO event_logs (id, event_id, message_md, source, metadata, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = r.db.ExecContext(ctx, query,
		log.ID,
		log.EventID,
		log.MessageMD,
		log.Source,
		metadataJSON,
		log.Timestamp,
	)
	return err
}

// GetByEventID retrieves all logs for an event
func (r *EventLogRepository) GetByEventID(ctx context.Context, eventID uuid.UUID) ([]*domain.EventLog, error) {
	query := `SELECT id, event_id, message_md, source, metadata, timestamp FROM event_logs WHERE event_id = $1 ORDER BY timestamp ASC`

	var rows []eventLogRow
	err := r.db.SelectContext(ctx, &rows, query, eventID)
	if err != nil {
		return nil, err
	}

	logs := make([]*domain.EventLog, 0, len(rows))
	for _, row := range rows {
		log, err := r.rowToEventLog(&row)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *EventLogRepository) rowToEventLog(row *eventLogRow) (*domain.EventLog, error) {
	var metadata map[string]interface{}
	if len(row.Metadata) > 0 {
		if err := json.Unmarshal(row.Metadata, &metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &domain.EventLog{
		ID:        row.ID,
		EventID:   row.EventID,
		MessageMD: row.MessageMD,
		Source:    domain.LogSource(row.Source),
		Metadata:  metadata,
		Timestamp: row.Timestamp,
	}, nil
}
