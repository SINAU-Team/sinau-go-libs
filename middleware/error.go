package middleware

import (
	"github.com/SINAU-Team/sinau/libs/apperr"
	"github.com/SINAU-Team/sinau/libs/response"
	"github.com/gin-gonic/gin"
)

// ErrorHandler converts handler errors into standard JSON responses.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		if ae, ok := apperr.Get(err); ok {
			response.New(c).BuildError(ae)
			return
		}

		response.New(c).Error(err)
	}
}
