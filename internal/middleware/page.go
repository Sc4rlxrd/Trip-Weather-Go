package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
)

// PageAuth autentica as páginas pelo cookie de sessão; sem sessão válida, vai para o login.
func PageAuth(tokens TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Request.Cookie(auth.SessionCookieName)
		if err != nil || cookie.Value == "" {
			redirectToLogin(c)
			return
		}
		id, err := tokens.Parse(cookie.Value)
		if err != nil {
			redirectToLogin(c)
			return
		}
		c.Set(identityKey, id)
		c.Next()
	}
}

func redirectToLogin(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/login")
	c.Abort()
}
