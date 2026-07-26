package router

import (
	"github.com/Adibayuluthfiansyah/auth-service/internal/handler"
	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	r := gin.New()
	health := handler.NewHealthHandler()

	r.GET("/health", health.Health)
	return r
}
