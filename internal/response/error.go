package response

import (
	"net/http"

	appErrors "github.com/Adibayuluthfiansyah/auth-service/internal/errors"
	"github.com/gin-gonic/gin"
)

func FromError(c *gin.Context, err error) {
	if appErrors, ok := err.(*appErrors.AppErrors); ok {
		Error(
			c, appErrors.Status, appErrors.Message, nil,
		)
		return
	}
	Error(
		c, http.StatusInternalServerError, err.Error(), nil,
	)
}
