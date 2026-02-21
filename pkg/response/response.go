package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// SuccessResponse represents the standard success response format
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents the standard error response format
type ErrorResponse struct {
	Message string            `json:"message"`
	Error   map[string]string `json:"error"`
}

// Success returns a standardized success response
func Success(c echo.Context, statusCode int, message string, data interface{}) error {
	return c.JSON(statusCode, SuccessResponse{
		Message: message,
		Data:    data,
	})
}

// Error returns a standardized error response
func Error(c echo.Context, statusCode int, message string, errorDetail string) error {
	return c.JSON(statusCode, ErrorResponse{
		Message: message,
		Error: map[string]string{
			"message": errorDetail,
		},
	})
}

// BadRequest returns a 400 error response
func BadRequest(c echo.Context, message string, errorDetail string) error {
	return Error(c, http.StatusBadRequest, message, errorDetail)
}

// Unauthorized returns a 401 error response
func Unauthorized(c echo.Context, message string, errorDetail string) error {
	return Error(c, http.StatusUnauthorized, message, errorDetail)
}

// Forbidden returns a 403 error response
func Forbidden(c echo.Context, message string, errorDetail string) error {
	return Error(c, http.StatusForbidden, message, errorDetail)
}

// NotFound returns a 404 error response
func NotFound(c echo.Context, message string, errorDetail string) error {
	return Error(c, http.StatusNotFound, message, errorDetail)
}

// InternalServerError returns a 500 error response
func InternalServerError(c echo.Context, message string, errorDetail string) error {
	return Error(c, http.StatusInternalServerError, message, errorDetail)
}
