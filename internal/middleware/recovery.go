package middleware

import (
	"log/slog"
	"net/http"

	"github.com/Adibayuluthfiansyah/auth-service/internal/response"
	"github.com/gin-gonic/gin"
)

func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error(
					"panic recoverd",
					slog.Any("panic", rec),
					slog.String("path", c.Request.URL.Path),
					slog.String("method", c.Request.Method),
				)
				response.Error(
					c, http.StatusInternalServerError,
					"Internal Server Error",
					nil,
				)
				c.Abort()
			}
		}()
		c.Next()
	}
}
