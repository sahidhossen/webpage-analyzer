package analyzer

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sahidhossen/web-analyzer/internal/config"
	"github.com/sahidhossen/web-analyzer/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestAnalyzer_fetchHTML(t *testing.T) {
	tests := []struct {
		name          string
		handler       http.HandlerFunc
		wantErr       bool
		wantErrSubstr string
		wantContains  string
	}{
		{
			name: "success - valid HTML",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`<html><head><title>OK</title></head><body>Hello</body></html>`))
			},
			wantErr:      false,
			wantContains: "Hello",
		},
		{
			name: "non-200 status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`Forbidden`))
			},
			wantErr:       true,
			wantErrSubstr: "server returned non-200 status: 403 Forbidden",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()

			cfg := &config.Config{FetchTimeoutSeconds: 3}
			logger := slog.New(slog.NewTextHandler(utils.TestWriter{T: t}, nil))
			an := NewAnalyzer(logger, cfg)

			doc, err := an.FetchHTML(context.Background(), srv.URL)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.wantErrSubstr != "" {
					assert.True(t, strings.Contains(err.Error(), tt.wantErrSubstr), "expected error to contain %q", tt.wantErrSubstr)
				}
				assert.Nil(t, doc)
			} else {
				assert.NoError(t, err)
				html, _ := doc.Html()
				assert.Contains(t, html, tt.wantContains)
			}
		})
	}
}
