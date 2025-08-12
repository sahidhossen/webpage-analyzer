package mocks

import (
	"context"
	"net/url"

	"github.com/PuerkitoBio/goquery"
	"github.com/sahidhossen/web-analyzer/internal/models"
)

type MockAnalyzer struct {
	AnalyzeFunc func(ctx context.Context, url string) (*models.AnalysisResult, error)
}

func (m *MockAnalyzer) Analyze(ctx context.Context, url string) (*models.AnalysisResult, error) {
	return m.AnalyzeFunc(ctx, url)
}

// Stubbed to satisfy interface — won't be called in handler tests
func (m *MockAnalyzer) FetchHTML(ctx context.Context, baseUrl string) (*goquery.Document, error) {
	return nil, nil
}
func (m *MockAnalyzer) CheckLinks(ctx context.Context, baseURL *url.URL, links []string) (int, int, int) {
	return 0, 0, 0
}
