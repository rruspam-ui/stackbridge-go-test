package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"stackbridge-go-test/internal/transport/http/response"
)

// Recovery recovers from panics in downstream handlers, logging the panic
// and responding with the standard JSON error shape instead of gin's
// default plain-text 500 response.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					"panic", r,
					"request_id", c.GetString(ContextKeyRequestID),
				)
				response.InternalError(c)
				c.Abort()
			}
		}()
		c.Next()
	}
}
