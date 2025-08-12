package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sahidhossen/web-analyzer/internal/analyzer"
	"github.com/sahidhossen/web-analyzer/internal/config"
	"github.com/sahidhossen/web-analyzer/internal/db"
	"github.com/sahidhossen/web-analyzer/internal/handlers"
	"github.com/sahidhossen/web-analyzer/internal/repository"
	"github.com/sahidhossen/web-analyzer/internal/server"
	"github.com/sahidhossen/web-analyzer/internal/service"
)

func main() {
	// Setup structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Initialize Database Connection
	// Create directory for database file if it doesn't exist
	dbDir := "./data"
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		logger.Error("Failed to create database directory", "path", dbDir, "error", err)
		os.Exit(1)
	}

	database, err := db.NewConnection(cfg.DBPath, logger)
	if err != nil {
		logger.Error("Failed to establish database connection", "error", err)
		os.Exit(1)
	}
	defer func() {
		// Ensure the DB connection is closed
		if cerr := database.Close(); cerr != nil {
			logger.Error("Failed to close database connection", "error", cerr)
		}
	}()

	// Apply Database Schema. We can think about migration command
	if err := db.ApplySchema(database, logger); err != nil {
		logger.Error("Failed to apply database schema", "error", err)
		os.Exit(1)
	}

	// echo setup
	e := echo.New()

	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		LogMethod:   true,
		HandleError: true, // forwards error to the global error handler, so it can decide appropriate status code
		LogValuesFunc: func(_ echo.Context, v middleware.RequestLoggerValues) error {
			if v.Status == 500 {
				logger.Error("analyzer-api server error", "error", v.Error)
			} else {
				logger.Info("analyzer-api receives REQUEST", "method", v.Method, "uri", v.URI, "status", v.Status)
			}
			return nil
		},
	}))

	e.Use(middleware.CORS())
	e.Use(middleware.Recover())

	repos := repository.NewRepositories(database, logger)
	services := service.NewServices(repos, logger)

	analyzer := analyzer.NewAnalyzer(logger, cfg)
	//Create new handler
	handlers := handlers.NewHandler(analyzer, *services, logger)
	// setup routing
	routes := e.Group("/api/v1")
	//All routes
	routes.POST("/analyze", handlers.AnalyzeHandler)
	routes.GET("/analyze/history", handlers.GetHistoryHandler)
	e.GET("/health", handlers.HealthCheck)

	http.Handle("/api/", e)

	//Create and start HTTP server
	httpserver := server.NewHTTPService(cfg.Port, e, logger)
	// Graceful shutdown channel
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start HTTP server in a goroutine
	go func() {
		if err := httpserver.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server failed to listen and serve", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for OS signal for graceful shutdown
	sig := <-quit
	logger.Info("Shutting down server...", "signal", sig)

	// Graceful shutdown with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := httpserver.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("server gracefully stopped.")

}
