package router

import (
	"github.com/Adibayuluthfiansyah/auth-service/internal/handler"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	health := handler.NewHealthHandler(db)

	r.GET("/health", health.Health)
	return r
}
