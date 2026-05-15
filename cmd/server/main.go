package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	dbpostgres "github.com/papaloopalous/trpo/internal/adapters/db/postgres"
	"github.com/papaloopalous/trpo/internal/config"
	httpapi "github.com/papaloopalous/trpo/internal/controller/http"
	"github.com/papaloopalous/trpo/internal/usecase"
	pgclient "github.com/papaloopalous/trpo/pkg/client/postgres"
	"github.com/papaloopalous/trpo/pkg/logging"
	appmetrics "github.com/papaloopalous/trpo/pkg/metrics"
)

func main() {
	cfg := config.Load()

	logStore, err := logging.New(logging.Config{
		Path:         cfg.LogPath,
		RewriteEvery: cfg.LogRewriteInterval,
		Level:        slog.LevelInfo,
	})
	if err != nil {
		panic(err)
	}
	defer logStore.Close()

	logger := logStore.Logger()
	ctx := context.Background()

	db, err := pgclient.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	if err := pgclient.RunMigrations(ctx, db, cfg.MigrationsDir); err != nil {
		logger.Error("database migration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	repo := dbpostgres.NewRepository(db)
	metrics := appmetrics.NewRegistry()
	facade := usecase.NewClassroomFacade(repo, repo, usecase.WithMetrics(metrics))
	router := httpapi.NewRouter(httpapi.Dependencies{
		Service:   facade,
		Logger:    logger,
		Metrics:   metrics,
		StaticDir: cfg.StaticDir,
		OpenAPI:   cfg.OpenAPIPath,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("server started", slog.String("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", slog.String("error", err.Error()))
	}
}
