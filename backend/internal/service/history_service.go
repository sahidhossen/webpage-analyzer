package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sahidhossen/web-analyzer/internal/models"
	"github.com/sahidhossen/web-analyzer/internal/repository"
)

type HistoryService interface {
	SaveAnalysis(ctx context.Context, result *models.AnalysisResult) error
	GetAllHistory(ctx context.Context) ([]*models.SearchHistory, error)
}

type DefaultHistoryService struct {
	historyRepo repository.HistoryRepository
	logger      *slog.Logger
}

func NewHistoryService(repo repository.HistoryRepository, logger *slog.Logger) HistoryService {
	return &DefaultHistoryService{
		historyRepo: repo,
		logger:      logger,
	}
}

// Save or update Analysis.
func (s *DefaultHistoryService) SaveAnalysis(ctx context.Context, result *models.AnalysisResult) error {
	history, err := s.historyRepo.GetHistoryByUrl(ctx, result.URL)
	if err != nil {
		return fmt.Errorf("occurred error when getting history: %w", err)
	}
	if history != nil {
		history.Result = *result
		return s.historyRepo.UpdateHistory(ctx, history)
	} else {
		return s.historyRepo.SaveHistory(ctx, &models.SearchHistory{
			Result: *result,
			URL:    result.URL,
		})
	}
}

// GetHistory retrieves all search history.
func (s *DefaultHistoryService) GetAllHistory(ctx context.Context) ([]*models.SearchHistory, error) {
	return s.historyRepo.GetAllHistory(ctx)
}
