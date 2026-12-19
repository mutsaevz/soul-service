package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/mutsaevz/soul-service/internal/config"
	"github.com/mutsaevz/soul-service/internal/infrastructure/database"
	loggerpkg "github.com/mutsaevz/soul-service/internal/infrastructure/logger"
	redisinfra "github.com/mutsaevz/soul-service/internal/infrastructure/redis"
	transporthttp "github.com/mutsaevz/soul-service/internal/transport/http"
)

func main() {
	_ = godotenv.Load()
	logger := loggerpkg.New()

	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration failed", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := database.Open(ctx, cfg.Database.URL)
	if err != nil {
		logger.Error("postgres connection failed", "error", err)
		os.Exit(1)
	}

	redisClient, err := redisinfra.Open(ctx, cfg.Redis.URL)
	if err != nil {
		logger.Error("redis connection failed", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	router := transporthttp.NewRouter(db, redisClient)
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("Soul API starting", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped", "error", err)
			cancel()
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-shutdown:
	case <-ctx.Done():
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}
