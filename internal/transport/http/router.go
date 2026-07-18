// Package http assembles the gin engine: middleware, route registration,
// and the Swagger UI mount.
package http

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"stackbridge-go-test/internal/transport/http/handler"
	"stackbridge-go-test/internal/transport/http/middleware"
)

// NewRouter builds the gin.Engine serving the subscriptions API.
func NewRouter(subscriptionHandler *handler.SubscriptionHandler, logger *slog.Logger) *gin.Engine {
	r := gin.New()

	r.Use(middleware.RequestID(), middleware.Logging(logger), middleware.Recovery(logger))

	r.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		subs := v1.Group("/subscriptions")
		{
			subs.POST("", subscriptionHandler.Create)
			subs.GET("", subscriptionHandler.List)
			// Registered before the /:id route, otherwise gin would try to
			// bind "summary" to the :id path param.
			subs.GET("/summary", subscriptionHandler.Summary)
			subs.GET("/:id", subscriptionHandler.Get)
			subs.PUT("/:id", subscriptionHandler.Update)
			subs.DELETE("/:id", subscriptionHandler.Delete)
		}
	}

	return r
}
