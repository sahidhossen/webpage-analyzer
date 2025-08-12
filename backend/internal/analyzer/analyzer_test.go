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

func TestAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name         string
		html         string
		wantTitle    string
		wantVer      string
		wantH1       int
		wantHasLogin bool
	}{
		{
			name: "HTML5 with headings and login form",
			html: `<!DOCTYPE html>
				<html>
					<head><title>Test Page</title></head>
					<body>
						<h1>Main Heading</h1>
						<form>
							<input type="text" name="username" />
							<input type="password" name="password" />
						</form>
						<a href="/internal">Internal</a>
						<a href="https://external.com">External</a>
					</body>
				</html>`,
			wantTitle:    "Test Page",
			wantVer:      "HTML5",
			wantH1:       1,
			wantHasLogin: true,
		},
		{
			name: "XHTML without login form",
			html: `<?xml version="1.0"?>
				<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" 
				"http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
				<html xmlns="http://www.w3.org/1999/xhtml">
					<head><title>XHTML Test</title></head>
					<body>
						<h2>Sub Heading</h2>
						<a href="/internal">Internal</a>
					</body>
				</html>`,
			wantTitle:    "XHTML Test",
			wantVer:      "XHTML",
			wantH1:       0,
			wantHasLogin: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start local HTTP server serving the test HTML
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(tt.html))
			}))
			defer srv.Close()

			cfg := &config.Config{
				FetchTimeoutSeconds: 5,
			}
			logger := slog.New(slog.NewTextHandler(utils.TestWriter{T: t}, nil))
			an := NewAnalyzer(logger, cfg)

			res, err := an.Analyze(context.Background(), srv.URL)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantTitle, strings.TrimSpace(res.PageTitle))
			assert.Equal(t, tt.wantVer, res.HTMLVersion)
			assert.Equal(t, tt.wantH1, res.Headings["h1"])
			assert.Equal(t, tt.wantHasLogin, res.HasLoginForm)
		})
	}
}
