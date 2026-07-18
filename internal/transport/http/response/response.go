// Package response holds the shared JSON error-response helpers used by
// handlers. It is a leaf package (depends only on dto) so both the router
// and the handler packages can import it without a cycle.
package response

import (
	"github.com/gin-gonic/gin"

	"stackbridge-go-test/internal/transport/http/dto"
)

// Error codes used in dto.ErrorBody.Code.
const (
	CodeValidationError = "VALIDATION_ERROR"
	CodeNotFound        = "NOT_FOUND"
	CodeInternalError   = "INTERNAL_ERROR"
)

// Error writes a dto.ErrorResponse with the given status/code/message.
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, dto.ErrorResponse{Error: dto.ErrorBody{Code: code, Message: message}})
}

// ValidationError writes a 400 VALIDATION_ERROR response for err.
func ValidationError(c *gin.Context, err error) {
	Error(c, 400, CodeValidationError, err.Error())
}

// NotFound writes a 404 NOT_FOUND response for err.
func NotFound(c *gin.Context, err error) {
	Error(c, 404, CodeNotFound, err.Error())
}

// InternalError writes a generic 500 INTERNAL_ERROR response (the
// underlying error is expected to already have been logged by the caller).
func InternalError(c *gin.Context) {
	Error(c, 500, CodeInternalError, "internal server error")
}
