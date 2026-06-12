package http

import (
	"net/http"
	"strings"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/example/playlab-paud/backend/internal/service"
	"github.com/gin-gonic/gin"
)

const parentContextKey = "authenticated_parent"

func (s *Server) requireParentAuth(c *gin.Context) {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization bearer token is required"})
		return
	}

	parent, err := s.auth.AuthenticateAccessToken(strings.TrimSpace(header[len("Bearer "):]))
	if err != nil {
		if err == service.ErrInvalidAccessToken {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unable to authenticate parent"})
		return
	}

	c.Set(parentContextKey, parent)
	c.Next()
}

func authenticatedParent(c *gin.Context) (models.Parent, bool) {
	value, ok := c.Get(parentContextKey)
	if !ok {
		return models.Parent{}, false
	}

	parent, ok := value.(models.Parent)
	return parent, ok
}
