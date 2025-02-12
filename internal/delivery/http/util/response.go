package util

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Response represents a standardized API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// SuccessResponse sends a standardized success response
func SuccessResponse(c echo.Context, statusCode int, data interface{}) error {
	return c.JSON(statusCode, Response{
		Success: true,
		Message: "OK",
		Data:    data,
	})
}

// SuccessResponseOK sends a 200 OK success response
func SuccessResponseOK(c echo.Context, data interface{}) error {
	return SuccessResponse(c, http.StatusOK, data)
}

// SuccessResponseCreated sends a 201 Created success response
func SuccessResponseCreated(c echo.Context, data interface{}) error {
	return SuccessResponse(c, http.StatusCreated, data)
}
