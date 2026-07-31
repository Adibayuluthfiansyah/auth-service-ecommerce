package response

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json: "success"`
	Message string      `json: "message"`
	Data    interface{} `data: "data, omitempty"`
	Errors  interface{} `data: "errors, omitempty"`
}

func Success(c *gin.Context, status int, message string, errors interface{}) {
	c.JSON(status, Response{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}

func Error(c *gin.Context, status int, message string, errors interface{}) {
	c.JSON(status, Response{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
