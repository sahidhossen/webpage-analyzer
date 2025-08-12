package service

import (
	"log/slog"

	"github.com/sahidhossen/web-analyzer/internal/repository"
)

type Services struct {
	History HistoryService
}

func NewServices(repos *repository.Repositories, logger *slog.Logger) *Services {
	return &Services{
		History: NewHistoryService(repos.HistoryRepo, logger),
	}
}
