package analyzer

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/sahidhossen/web-analyzer/internal/config"
)

func TestCheckLinks(t *testing.T) {
	// Internal link server (returns 200 OK)
	internalSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer internalSrv.Close()

	// External link server (returns 200 OK)
	externalSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer externalSrv.Close()

	// Inaccessible server (returns 500)
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failSrv.Close()

	// Parse baseURL from internalSrv so "internal" links match
	baseURL, err := url.Parse(internalSrv.URL)
	if err != nil {
		t.Fatalf("failed to parse baseURL: %v", err)
	}

	// Create Analyzer with small concurrency
	a := &Analyzer{
		config: &config.Config{
			LinkCheckConcurrency: 3,
		},
	}

	// Prepare links: one internal, one external, one inaccessible
	links := []string{
		internalSrv.URL,
		externalSrv.URL,
		failSrv.URL,
	}

	// Short timeout to make tests faster
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	internalCount, externalCount, inaccessibleCount := a.CheckLinks(ctx, baseURL, links)

	if internalCount != 1 {
		t.Errorf("expected 1 internal, got %d", internalCount)
	}
	if externalCount != 2 {
		t.Errorf("expected 2 external, got %d", externalCount)
	}
	if inaccessibleCount != 1 {
		t.Errorf("expected 1 inaccessible, got %d", inaccessibleCount)
	}
}
