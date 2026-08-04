package response

import (
	"net/http"

	apperrors "github.com/bimasaktiproject/taskmate/pkg/errors"
	"github.com/gin-gonic/gin"
)

// APIResponse is the standard JSON envelope for all API responses.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// OK sends a 200 success response.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Success: true, Data: data})
}

// Created sends a 201 response.
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, APIResponse{Success: true, Data: data})
}

// NoContent sends a 204 response.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error sends an error response based on AppError type.
func Error(c *gin.Context, err error) {
	_ = c.Error(err)

	appErr, ok := apperrors.IsAppError(err)
	if ok {
		c.JSON(appErr.Code, APIResponse{Success: false, Error: appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, APIResponse{Success: false, Error: "internal server error"})
}

// BadRequest sends a 400 response.
func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, APIResponse{Success: false, Error: message})
}
