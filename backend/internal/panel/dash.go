package panel

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Bot struct {
	name   string
	id     string
	avatar *string
}

type Bots = []Bot

func (s *Server) bots(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	user, err := verifySession(s.cfg.SessionSecret, token, time.Now())
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if !s.isAdmin(user.ID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden user"})
		return
	}
	bots := []Bot{}
	c.JSON(http.StatusOK, struct {
		*Bots
	}{&bots})
}
