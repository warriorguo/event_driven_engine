package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// Recovery returns a middleware that recovers from panics
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{
					Error: "internal_server_error",
				})
			}
		}()
		c.Next()
	}
}

// RespondError sends an error response
func RespondError(c *gin.Context, status int, errorCode, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}

// RespondNotFound sends a 404 response
func RespondNotFound(c *gin.Context, message string) {
	RespondError(c, http.StatusNotFound, "not_found", message)
}

// RespondBadRequest sends a 400 response
func RespondBadRequest(c *gin.Context, message string) {
	RespondError(c, http.StatusBadRequest, "bad_request", message)
}

// RespondInternalError sends a 500 response
func RespondInternalError(c *gin.Context, message string) {
	RespondError(c, http.StatusInternalServerError, "internal_error", message)
}

// RespondConflict sends a 409 response
func RespondConflict(c *gin.Context, message string) {
	RespondError(c, http.StatusConflict, "conflict", message)
}
