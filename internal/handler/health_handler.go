package handler

import (
	"net/http"

	"github.com/Adibayuluthfiansyah/auth-service/internal/config"
	"github.com/Adibayuluthfiansyah/auth-service/internal/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewHealthHandler(db *gorm.DB, cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		db:  db,
		cfg: cfg,
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.Ping() != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "down"})
		return
	}
	response.Success(c, http.StatusOK, "Service Healthy", gin.H{
		"service":  h.cfg.App.Name,
		"version":  "1.0.0",
		"database": "up",
	})
}
