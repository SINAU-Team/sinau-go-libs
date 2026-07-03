package middleware

import (
	reqctx "github.com/SINAU-Team/sinau/libs/context"
	"github.com/gin-gonic/gin"
)

// RequestContextMiddleware populates tracing context for every request.
func RequestContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rc := reqctx.NewRequestContext(c)
		rc.SetToGin(c)
		c.Request = c.Request.WithContext(rc.ToContext(c.Request.Context()))
		c.Next()
	}
}
