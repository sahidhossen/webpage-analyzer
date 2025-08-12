package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sahidhossen/web-analyzer/internal/analyzer"
	"github.com/sahidhossen/web-analyzer/internal/service"
	"github.com/sahidhossen/web-analyzer/internal/utils"
)

// Handler holds dependencies for API endpoints.
type Handler struct {
	analyzer analyzer.AnalyzerInterface
	service  service.Services
	logger   *slog.Logger
}

// NewHandler creates and returns a new Handler instance.
func NewHandler(a analyzer.AnalyzerInterface, s service.Services, logger *slog.Logger) *Handler {
	return &Handler{
		analyzer: a,
		service:  s,
		logger:   logger,
	}
}

// AnalyzeHandler handles the POST /analyze endpoint.
func (h *Handler) AnalyzeHandler(c echo.Context) error {
	var req struct {
		URL string `json:"url"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.RespondError(c, http.StatusBadRequest, "Invalid request body", err.Error())
	}

	if req.URL == "" {
		return utils.RespondError(c, http.StatusBadRequest, "Missing required paramer: url ", "The 'url' query parameter must be provided")
	}

	start := time.Now()
	result, err := h.analyzer.Analyze(c.Request().Context(), req.URL)

	duration := time.Since(start)
	if err != nil {
		h.logger.Error("analyze failed", "url", req.URL, "err", err, "duration_ms", duration.Milliseconds())
		return utils.RespondError(c, http.StatusInternalServerError, "Failed to analyze the page", err.Error())
	}

	h.logger.Info("analyze complete", "url", req.URL, "duration_ms", duration.Milliseconds())

	if err := h.service.History.SaveAnalysis(c.Request().Context(), result); err != nil {
		c.Logger().Errorf("failed to save analysis result: %v", err)
	}

	return utils.RespondSuccess(c, "Page analyzed successfully", result)
}

// GetHistoryHandler handles the GET /api/history endpoint.
func (h *Handler) GetHistoryHandler(c echo.Context) error {
	history, err := h.service.History.GetAllHistory(c.Request().Context())
	if err != nil {
		return utils.RespondError(c, http.StatusInternalServerError, "Failed to retrieve history", err.Error())
	}
	return utils.RespondSuccess(c, "List of history", history)
}

// Health check handler
func (h *Handler) HealthCheck(c echo.Context) error {
	return c.String(http.StatusOK, "ok")
}
