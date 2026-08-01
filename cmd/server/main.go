package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Adibayuluthfiansyah/auth-service/internal/config"
	"github.com/Adibayuluthfiansyah/auth-service/internal/database"
	"github.com/Adibayuluthfiansyah/auth-service/internal/logger"
	"github.com/Adibayuluthfiansyah/auth-service/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log := logger.New(cfg.App.Env)
	db, err := database.NewPostgres(cfg.DB)
	if err != nil {
		log.Error(
			"failed to init database",
			slog.Any("error", err),
		)
		os.Exit(1)
	}
	log.Info("database connected")
	r := router.New(db, log, cfg)
	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}
	go func() {
		log.Info("start server", slog.String("port", cfg.App.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("error on start server", slog.Any("error", err))
			os.Exit(1)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("server exit")
}
