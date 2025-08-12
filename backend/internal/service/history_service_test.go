package service

import (
	"context"
	"errors"
	"testing"

	"log/slog"

	"github.com/sahidhossen/web-analyzer/internal/models"
	"github.com/sahidhossen/web-analyzer/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDefaultHistoryService_SaveAnalysis(t *testing.T) {
	logger := slog.Default()
	ctx := context.Background()

	tests := []struct {
		name          string
		result        *models.AnalysisResult
		mockSetup     func(repo *mocks.MockHistoryRepository)
		wantErr       bool
		wantErrSubstr string
	}{
		{
			name:   "save new history",
			result: &models.AnalysisResult{URL: "http://example.com"},
			mockSetup: func(repo *mocks.MockHistoryRepository) {
				repo.On("GetHistoryByUrl", mock.Anything, "http://example.com").Return(nil, nil).Once()
				repo.On("SaveHistory", mock.Anything, mock.MatchedBy(func(h *models.SearchHistory) bool {
					return h.URL == "http://example.com"
				})).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:   "update existing history",
			result: &models.AnalysisResult{URL: "http://example.com"},
			mockSetup: func(repo *mocks.MockHistoryRepository) {
				existing := &models.SearchHistory{
					URL:    "http://example.com",
					Result: models.AnalysisResult{URL: "http://old.com"},
				}
				repo.On("GetHistoryByUrl", mock.Anything, "http://example.com").Return(existing, nil).Once()
				repo.On("UpdateHistory", mock.Anything, mock.MatchedBy(func(h *models.SearchHistory) bool {
					return h.URL == "http://example.com" && h.Result.URL == "http://example.com"
				})).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:   "error on GetHistoryByUrl",
			result: &models.AnalysisResult{URL: "http://example.com"},
			mockSetup: func(repo *mocks.MockHistoryRepository) {
				repo.On("GetHistoryByUrl", mock.Anything, "http://example.com").
					Return(nil, errors.New("db error")).Once()
			},
			wantErr:       true,
			wantErrSubstr: "occurred error when getting history",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockHistoryRepository{}
			tt.mockSetup(mockRepo)

			svc := NewHistoryService(mockRepo, logger)
			err := svc.SaveAnalysis(ctx, tt.result)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrSubstr)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestDefaultHistoryService_GetAllHistory(t *testing.T) {
	logger := slog.Default()
	ctx := context.Background()

	tests := []struct {
		name           string
		mockSetup      func(repo *mocks.MockHistoryRepository)
		wantHistoryLen int
		wantErr        bool
	}{
		{
			name: "success",
			mockSetup: func(repo *mocks.MockHistoryRepository) {
				repo.On("GetAllHistory", mock.Anything).
					Return([]*models.SearchHistory{
						{URL: "http://example1.com"},
						{URL: "http://example2.com"},
					}, nil).Once()
			},
			wantHistoryLen: 2,
			wantErr:        false,
		},
		{
			name: "error",
			mockSetup: func(repo *mocks.MockHistoryRepository) {
				repo.On("GetAllHistory", mock.Anything).
					Return(nil, errors.New("db failure")).Once()
			},
			wantHistoryLen: 0,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockHistoryRepository{}
			tt.mockSetup(mockRepo)

			svc := NewHistoryService(mockRepo, logger)
			history, err := svc.GetAllHistory(ctx)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, history, tt.wantHistoryLen)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
