package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

// HTTPService represents the HTTP server for the API Gateway.
type HTTPService struct {
	srv    *http.Server
	logger *slog.Logger
}

// NewHTTPService creates a new HTTPService.
func NewHTTPService(port string, handlers *echo.Echo, logger *slog.Logger) *HTTPService {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPService{
		srv: &http.Server{
			Addr:        ":" + port,
			Handler:     handlers,
			IdleTimeout: 120 * time.Second,
		},
		logger: logger,
	}
}

// Start begins listening for HTTP requests.
func (s *HTTPService) Start() error {
	s.logger.Info("REST server listening", "port", s.srv.Addr)
	return s.srv.ListenAndServe()
}

// Shutdown gracefully shuts down the HTTP server.
func (s *HTTPService) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down REST server...")
	return s.srv.Shutdown(ctx)
}
