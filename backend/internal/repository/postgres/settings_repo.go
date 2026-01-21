package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

// SettingsRepository implements repository.SettingsRepository
type SettingsRepository struct {
	db *sqlx.DB
}

// NewSettingsRepository creates a new SettingsRepository
func NewSettingsRepository(db *sqlx.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

// Get retrieves a setting by key
func (r *SettingsRepository) Get(ctx context.Context, key string) (string, error) {
	var value string
	query := `SELECT value FROM settings WHERE key = $1`
	err := r.db.GetContext(ctx, &value, query, key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return value, nil
}

// Set creates or updates a setting
func (r *SettingsRepository) Set(ctx context.Context, key, value string) error {
	query := `
		INSERT INTO settings (key, value, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (key) DO UPDATE SET value = $2, updated_at = $3
	`
	_, err := r.db.ExecContext(ctx, query, key, value, time.Now())
	return err
}

// GetAll retrieves all settings
func (r *SettingsRepository) GetAll(ctx context.Context) (map[string]string, error) {
	type setting struct {
		Key   string `db:"key"`
		Value string `db:"value"`
	}

	query := `SELECT key, value FROM settings`
	var rows []setting
	err := r.db.SelectContext(ctx, &rows, query)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, row := range rows {
		result[row.Key] = row.Value
	}
	return result, nil
}
