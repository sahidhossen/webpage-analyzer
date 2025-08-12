package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/sahidhossen/web-analyzer/internal/models"
)

// Store interface with method signature
type HistoryRepository interface {
	SaveHistory(ctx context.Context, history *models.SearchHistory) error
	UpdateHistory(ctx context.Context, history *models.SearchHistory) error
	GetHistoryByUrl(ctx context.Context, url string) (*models.SearchHistory, error)
	GetAllHistory(ctx context.Context) ([]*models.SearchHistory, error)
}

// SQLiteStore is an implementation of the Store interface using SQLite.
type Storage struct {
	db     *sql.DB
	logger *slog.Logger
}

// NewRepository creates a new SQLiteStore instance.
func NewHistoryRepository(db *sql.DB, logger *slog.Logger) HistoryRepository {
	return &Storage{
		db:     db,
		logger: logger,
	}
}

// SaveAnalysisResult stores the result in the database.
func (s *Storage) SaveHistory(ctx context.Context, history *models.SearchHistory) error {
	jsonData, err := json.Marshal(history.Result)
	if err != nil {
		return err
	}

	query := "INSERT INTO history (url, results_json) VALUES (?, ?)"
	_, err = s.db.ExecContext(ctx, query, history.URL, jsonData)
	if err != nil {
		return fmt.Errorf("failed to insert history: %w", err)
	}
	return nil
}

// Get history by url
func (s *Storage) GetHistoryByUrl(ctx context.Context, url string) (*models.SearchHistory, error) {
	query := `SELECT id, url, results_json, created_at FROM history WHERE url = ?`
	history := &models.SearchHistory{}
	err := s.db.QueryRowContext(ctx, query, url).Scan(&history.ID, &history.URL, &history.Result, &history.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}
	return history, nil
}

// Get history by url
func (s *Storage) UpdateHistory(ctx context.Context, history *models.SearchHistory) error {
	jsonData, err := json.Marshal(history.Result)
	if err != nil {
		return err
	}

	history.CreatedAt = time.Now()
	query := `UPDATE history SET result = ?, created_at = ? WHERE id = ?`
	result, err := s.db.ExecContext(ctx, query, jsonData, history.CreatedAt, history.ID)
	if err != nil {
		return fmt.Errorf("failed to update history: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("history with ID %v not found for update", history.ID)
	}
	s.logger.Debug("History updated", "URL", history.URL)
	return nil
}

// Get all history with date order
func (s *Storage) GetAllHistory(ctx context.Context) ([]*models.SearchHistory, error) {
	var history []*models.SearchHistory

	query := "SELECT id, url, results_json, created_at FROM history ORDER BY created_at DESC"
	rows, err := s.db.QueryContext(ctx, query)
	if err == sql.ErrNoRows {
		return history, nil
	}
	defer rows.Close()

	for rows.Next() {
		h := &models.SearchHistory{}
		var resultsJSON []byte
		if err := rows.Scan(&h.ID, &h.URL, &resultsJSON, &h.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan history row: %w", err)
		}
		if err := json.Unmarshal(resultsJSON, &h.Result); err != nil {
			return nil, err
		}
		history = append(history, h)
	}

	return history, nil
}
