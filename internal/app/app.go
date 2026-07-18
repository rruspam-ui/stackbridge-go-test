// Package app wires the application's dependencies (DB, repository,
// service, handler, router) and owns the HTTP server lifecycle.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"stackbridge-go-test/internal/config"
	"stackbridge-go-test/internal/migrator"
	postgresrepo "stackbridge-go-test/internal/repository/postgres"
	"stackbridge-go-test/internal/service"
	transporthttp "stackbridge-go-test/internal/transport/http"
	"stackbridge-go-test/internal/transport/http/handler"
)

// App owns the wired dependencies and the HTTP server.
type App struct {
	cfg    *config.Config
	logger *slog.Logger
	server *http.Server
}

// New wires the application: DB connection, repository, service, handler,
// router, and the http.Server (not yet started).
func New(cfg *config.Config, logger *slog.Logger) (*App, error) {
	if err := migrator.Run(cfg.PostgresURL(), cfg.Migrations.Path, logger); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	logger.Info("migrations applied")

	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	repo := postgresrepo.NewSubscriptionRepository(db)
	subscriptionService := service.NewSubscriptionService(repo, logger)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService, logger)
	router := transporthttp.NewRouter(subscriptionHandler, logger)

	server := &http.Server{
		Addr:         ":" + cfg.HTTP.Port,
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	return &App{cfg: cfg, logger: logger, server: server}, nil
}

// Run starts the HTTP server and blocks until ctx is cancelled, then
// performs a graceful shutdown bounded by cfg.HTTP.ShutdownTimeout.
func (a *App) Run(ctx context.Context) error {
	serveErr := make(chan error, 1)
	go func() {
		a.logger.Info("http server listening", "addr", a.server.Addr)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		a.logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := a.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	a.logger.Info("shutdown complete")
	return nil
}
