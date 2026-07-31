package errors

import "net/http"

type AppErrors struct {
	Status  int
	Message string
}

var (
	ErrUnauthorized = &AppErrors{
		Status:  http.StatusUnauthorized,
		Message: "Unauthorized",
	}
	ErrForbidden = &AppErrors{
		Status:  http.StatusForbidden,
		Message: "Forbidden",
	}
	ErrNotFound = &AppErrors{
		Status:  http.StatusNotFound,
		Message: "Not Found",
	}
	ErrInternal = &AppErrors{
		Status:  http.StatusInternalServerError,
		Message: "Internal Server Error",
	}
)

func (e *AppErrors) Error() string {
	return e.Message
}
