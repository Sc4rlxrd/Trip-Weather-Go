package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/dto"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

const identityKey = "identity"

type TokenParser interface {
	Parse(token string) (auth.Identity, error)
}

// Auth exige "Authorization: Bearer <jwt>" e guarda a identidade no contexto.
func Auth(tokens TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			unauthorized(c)
			return
		}
		id, err := tokens.Parse(token)
		if err != nil {
			unauthorized(c)
			return
		}
		c.Set(identityKey, id)
		c.Next()
	}
}

// RequireRole deve vir depois do Auth na cadeia.
func RequireRole(role model.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := IdentityFrom(c); !ok || id.Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "forbidden"})
			return
		}
		c.Next()
	}
}

func IdentityFrom(c *gin.Context) (auth.Identity, bool) {
	v, ok := c.Get(identityKey)
	if !ok {
		return auth.Identity{}, false
	}
	id, ok := v.(auth.Identity)
	return id, ok
}

func unauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", "Bearer")
	c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized"})
}
