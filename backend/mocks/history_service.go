package mocks

import (
	"context"

	"github.com/sahidhossen/web-analyzer/internal/models"
	"github.com/stretchr/testify/mock"
)

// mockHistoryService implements the HistoryService interface
type MockHistoryService struct {
	mock.Mock
}

func (m *MockHistoryService) SaveAnalysis(ctx context.Context, result *models.AnalysisResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockHistoryService) GetAllHistory(ctx context.Context) ([]*models.SearchHistory, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.SearchHistory), args.Error(1)
}
