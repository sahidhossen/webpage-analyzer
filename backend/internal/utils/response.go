package utils

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// APIResponse is the standard format for all API responses.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError holds detailed error information for clients.
type APIError struct {
	Details string `json:"details,omitempty"`
}

// RespondSuccess sends a success response with optional data.
func RespondSuccess(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// RespondError sends a standardized error response.
func RespondError(c echo.Context, status int, message, details string) error {
	return c.JSON(status, APIResponse{
		Success: false,
		Message: message,
		Error: &APIError{
			Details: details,
		},
	})
}
