package router

import (
	"log/slog"

	"github.com/Adibayuluthfiansyah/auth-service/internal/config"
	"github.com/Adibayuluthfiansyah/auth-service/internal/handler"
	"github.com/Adibayuluthfiansyah/auth-service/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, log *slog.Logger, cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Recovery(log),
	)
	health := handler.NewHealthHandler(db, cfg)

	r.GET("/health", health.Health)
	return r
}
