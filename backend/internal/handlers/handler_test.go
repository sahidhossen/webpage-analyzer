package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"log/slog"

	"github.com/sahidhossen/web-analyzer/internal/models"
	"github.com/sahidhossen/web-analyzer/internal/service"
	"github.com/sahidhossen/web-analyzer/mocks"
)

func TestHandler_AnalyzeHandler(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		mockAnalyze    func(ctx context.Context, url string) (*models.AnalysisResult, error)
		mockSave       func(mh *mocks.MockHistoryService, expectSave bool)
		wantStatusCode int
		wantContains   string
	}{
		{
			name:        "success",
			requestBody: `{"url": "http://example.com"}`,
			mockAnalyze: func(ctx context.Context, url string) (*models.AnalysisResult, error) {
				return &models.AnalysisResult{URL: "http://example.com"}, nil
			},
			mockSave: func(mh *mocks.MockHistoryService, expectSave bool) {
				if expectSave {
					mh.On("SaveAnalysis", mock.Anything, mock.AnythingOfType("*models.AnalysisResult")).Return(nil)
				}
			},
			wantStatusCode: http.StatusOK,
			wantContains:   `"success":true`,
		},
		{
			name:        "invalid body",
			requestBody: `invalid json`,
			mockAnalyze: func(ctx context.Context, url string) (*models.AnalysisResult, error) {
				return nil, nil
			},
			mockSave:       func(mh *mocks.MockHistoryService, expectSave bool) {},
			wantStatusCode: http.StatusBadRequest,
			wantContains:   `"success":false`,
		},
		{
			name:        "missing url",
			requestBody: `{"url": ""}`,
			mockAnalyze: func(ctx context.Context, url string) (*models.AnalysisResult, error) {
				return nil, nil
			},
			mockSave:       func(mh *mocks.MockHistoryService, expectSave bool) {},
			wantStatusCode: http.StatusBadRequest,
			wantContains:   `"success":false`,
		},
		{
			name:        "analyze error",
			requestBody: `{"url": "http://bad.com"}`,
			mockAnalyze: func(ctx context.Context, url string) (*models.AnalysisResult, error) {
				return nil, errors.New("boom")
			},
			mockSave:       func(mh *mocks.MockHistoryService, expectSave bool) {},
			wantStatusCode: http.StatusInternalServerError,
			wantContains:   `"success":false`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(tt.requestBody))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			mh := &mocks.MockHistoryService{}
			svc := service.Services{
				History: mh,
			}

			// Determine if SaveAnalysis should be expected:
			expectSave := false
			res, err := tt.mockAnalyze(context.Background(), "http://example.com")
			if err == nil && res != nil {
				expectSave = true
			}

			tt.mockSave(mh, expectSave)

			h := &Handler{
				analyzer: &mocks.MockAnalyzer{AnalyzeFunc: tt.mockAnalyze},
				service:  svc,
				logger:   slog.Default(),
			}

			err = h.AnalyzeHandler(c)
			assert.NoError(t, err)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantContains)

			mh.AssertExpectations(t)
		})
	}
}

func TestHandler_GetHistoryHandler(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(mh *mocks.MockHistoryService)
		wantStatusCode int
		wantBodyPart   string
	}{
		{
			name: "success",
			mockSetup: func(mh *mocks.MockHistoryService) {
				history := []*models.SearchHistory{
					{ID: 1, URL: "http://example.com", Result: models.AnalysisResult{URL: "http://example.com"}},
					{ID: 2, URL: "http://test.com", Result: models.AnalysisResult{URL: "http://example.com"}},
				}
				mh.On("GetAllHistory", mock.Anything).
					Return(history, nil)
			},
			wantStatusCode: http.StatusOK,
			wantBodyPart:   `"success":true`,
		},
		{
			name: "error fetching history",
			mockSetup: func(mh *mocks.MockHistoryService) {
				history := []*models.SearchHistory{}
				mh.On("GetAllHistory", mock.Anything).
					Return(history, errors.New("db fail"))
			},
			wantStatusCode: http.StatusInternalServerError,
			wantBodyPart:   `"success":false`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/analyze/history", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			mh := &mocks.MockHistoryService{}
			tt.mockSetup(mh)

			h := &Handler{
				analyzer: nil,
				service:  service.Services{History: mh},
				logger:   slog.Default(),
			}

			err := h.GetHistoryHandler(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatusCode, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBodyPart)

			mh.AssertExpectations(t)
		})
	}
}
