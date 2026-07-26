package main

import (
	"log/slog"
	"os"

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
	_, err = database.NewPostgres(cfg.DB)
	if err != nil {
		log.Error(
			"failed to init database",
			slog.Any("error", err),
		)
		os.Exit(1)
	}
	log.Info("database connected")

	r := router.New()
	log.Info("starting http server", slog.String("port", cfg.App.Port))
	if err := r.Run(":" + cfg.App.Port); err != nil {
		log.Error("failed to start server", slog.Any("error", err))
		os.Exit(1)
	}
}
