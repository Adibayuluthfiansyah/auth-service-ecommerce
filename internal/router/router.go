package router

import (
	"log/slog"

	"github.com/Adibayuluthfiansyah/auth-service/internal/handler"
	"github.com/Adibayuluthfiansyah/auth-service/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, log *slog.Logger) *gin.Engine {
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recovery(log),
	)
	health := handler.NewHealthHandler(db)

	r.GET("/health", health.Health)
	return r
}
