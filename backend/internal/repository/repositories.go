package repository

import (
	"database/sql"
	"log/slog"
)

type Repositories struct {
	HistoryRepo HistoryRepository
}

// Create new repositry with all repositories depedecies
func NewRepositories(db *sql.DB, logger *slog.Logger) *Repositories {
	return &Repositories{
		HistoryRepo: NewHistoryRepository(db, logger),
	}
}
