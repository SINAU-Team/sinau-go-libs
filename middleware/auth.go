package middleware

import (
	"strings"

	"github.com/SINAU-Team/sinau/libs/apperr"
	"github.com/SINAU-Team/sinau/libs/audit"
	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/SINAU-Team/sinau/libs/httpctx"
	"github.com/SINAU-Team/sinau/libs/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuthMiddleware() gin.HandlerFunc {
	return authMiddleware(true)
}

func AnyAuthMiddleware() gin.HandlerFunc {
	return authMiddleware(false)
}

func InternalAPIKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := config.Get().Services.InternalAPIKey
		if key != "" && c.GetHeader("X-Internal-API-Key") != key {
			_ = c.Error(apperr.New("UNAUTHORIZED"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func authMiddleware(strictAudience bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			_ = c.Error(apperr.WithMessage("UNAUTHORIZED", "missing bearer token"))
			c.Abort()
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		var cl security.Claims
		if err := security.Parse(config.GetSecurity().SecretKey, token, &cl); err != nil {
			_ = c.Error(apperr.WithMessage("UNAUTHORIZED", err.Error()))
			c.Abort()
			return
		}
		if strictAudience {
			expected := strings.TrimSpace(config.GetApp().Audience)
			if expected != "" && strings.TrimSpace(cl.Audience) != expected {
				_ = c.Error(apperr.WithMessage("UNAUTHORIZED", "invalid audience"))
				c.Abort()
				return
			}
		}
		c.Set("claims", cl)
		httpctx.SetClaims(c, cl)
		uid, _ := uuid.Parse(cl.UserID)
		actorName := cl.UserSchoolRole
		if actorName == "" {
			actorName = "User"
		}
		c.Request = c.Request.WithContext(audit.WithActor(c.Request.Context(), audit.Actor{
			UserID:   uid,
			UserName: actorName,
		}))
		c.Next()
	}
}
