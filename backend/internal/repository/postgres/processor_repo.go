package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/jmoiron/sqlx"
)

// processorRow represents the database row structure
type processorRow struct {
	Name      string    `db:"name"`
	SpecMD    string    `db:"spec_md"`
	Tools     []byte    `db:"tools"`
	Enabled   bool      `db:"enabled"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// ProcessorRepository implements repository.ProcessorRepository
type ProcessorRepository struct {
	db *sqlx.DB
}

// NewProcessorRepository creates a new ProcessorRepository
func NewProcessorRepository(db *sqlx.DB) *ProcessorRepository {
	return &ProcessorRepository{db: db}
}

// Create inserts a new processor
func (r *ProcessorRepository) Create(ctx context.Context, processor *domain.Processor) error {
	toolsJSON, err := json.Marshal(processor.Tools)
	if err != nil {
		return fmt.Errorf("failed to marshal tools: %w", err)
	}

	query := `
		INSERT INTO processors (name, spec_md, tools, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = r.db.ExecContext(ctx, query,
		processor.Name,
		processor.SpecMD,
		toolsJSON,
		processor.Enabled,
		processor.CreatedAt,
		processor.UpdatedAt,
	)
	return err
}

// GetByName retrieves a processor by name
func (r *ProcessorRepository) GetByName(ctx context.Context, name string) (*domain.Processor, error) {
	var row processorRow
	query := `SELECT name, spec_md, tools, enabled, created_at, updated_at FROM processors WHERE name = $1`
	err := r.db.GetContext(ctx, &row, query, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return r.rowToProcessor(&row)
}

// Update updates an existing processor
func (r *ProcessorRepository) Update(ctx context.Context, processor *domain.Processor) error {
	toolsJSON, err := json.Marshal(processor.Tools)
	if err != nil {
		return fmt.Errorf("failed to marshal tools: %w", err)
	}

	processor.UpdatedAt = time.Now()
	query := `
		UPDATE processors
		SET spec_md = $2, tools = $3, enabled = $4, updated_at = $5
		WHERE name = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		processor.Name,
		processor.SpecMD,
		toolsJSON,
		processor.Enabled,
		processor.UpdatedAt,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("processor not found")
	}
	return nil
}

// Delete removes a processor
func (r *ProcessorRepository) Delete(ctx context.Context, name string) error {
	query := `DELETE FROM processors WHERE name = $1`
	result, err := r.db.ExecContext(ctx, query, name)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("processor not found")
	}
	return nil
}

// List retrieves all processors
func (r *ProcessorRepository) List(ctx context.Context, enabledOnly bool) ([]*domain.Processor, error) {
	query := `SELECT name, spec_md, tools, enabled, created_at, updated_at FROM processors`
	if enabledOnly {
		query += " WHERE enabled = true"
	}
	query += " ORDER BY name"

	var rows []processorRow
	err := r.db.SelectContext(ctx, &rows, query)
	if err != nil {
		return nil, err
	}

	processors := make([]*domain.Processor, 0, len(rows))
	for _, row := range rows {
		processor, err := r.rowToProcessor(&row)
		if err != nil {
			return nil, err
		}
		processors = append(processors, processor)
	}
	return processors, nil
}

func (r *ProcessorRepository) rowToProcessor(row *processorRow) (*domain.Processor, error) {
	var tools []domain.Tool
	if len(row.Tools) > 0 {
		if err := json.Unmarshal(row.Tools, &tools); err != nil {
			return nil, fmt.Errorf("failed to unmarshal tools: %w", err)
		}
	}

	return &domain.Processor{
		Name:      row.Name,
		SpecMD:    row.SpecMD,
		Tools:     tools,
		Enabled:   row.Enabled,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}
