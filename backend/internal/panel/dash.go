package panel

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"GolaPanel/internal/config"
	httpclient "GolaPanel/internal/http"

	"github.com/gin-gonic/gin"
)

const userKey = "user"

func (s *Server) requireLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	user, err := verifySession(s.cfg.SessionSecret, token, time.Now())
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.Set(userKey, user)
}

func (s *Server) requireAdmin(c *gin.Context) {
	user := c.MustGet(userKey).(*User)
	if !s.isAdmin(user.ID) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden user"})
	}
}

func (s *Server) status(c *gin.Context) {
	respondGola(c, s.cfg, httpclient.GetStats)
}

func (s *Server) bots(c *gin.Context) {
	respondGola(c, s.cfg, httpclient.GetBots)
}

func (s *Server) suspensions(c *gin.Context) {
	respondGola(c, s.cfg, httpclient.GetSuspensions)
}

func (s *Server) disconnectBot(c *gin.Context) {
	userID, ok := botID(c)
	if !ok {
		return
	}
	respondGola(c, s.cfg, func(ctx context.Context, cfg *config.ConfigStruct) (*httpclient.Disconnection, error) {
		return httpclient.DisconnectBot(ctx, cfg, userID)
	})
}

func (s *Server) suspendBot(c *gin.Context) {
	userID, ok := botID(c)
	if !ok {
		return
	}
	var options httpclient.SuspendOptions
	if err := c.ShouldBindJSON(&options); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	respondGola(c, s.cfg, func(ctx context.Context, cfg *config.ConfigStruct) (gin.H, error) {
		return gin.H{"userId": userID}, httpclient.SuspendBot(ctx, cfg, userID, options)
	})
}

func (s *Server) unsuspendBot(c *gin.Context) {
	userID, ok := botID(c)
	if !ok {
		return
	}
	respondGola(c, s.cfg, func(ctx context.Context, cfg *config.ConfigStruct) (gin.H, error) {
		return gin.H{"userId": userID}, httpclient.UnsuspendBot(ctx, cfg, userID)
	})
}

func botID(c *gin.Context) (string, bool) {
	id := c.Param("userId")
	if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return "", false
	}
	return id, true
}

func respondGola[T any](c *gin.Context, cfg *config.ConfigStruct, call func(context.Context, *config.ConfigStruct) (T, error)) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := call(ctx, cfg)
	if err != nil {
		log.Printf("gola api failed: %v", err)
		var statusErr *httpclient.StatusError
		if errors.As(err, &statusErr) && statusErr.Message != "" &&
			(statusErr.Code == http.StatusBadRequest || statusErr.Code == http.StatusNotFound) {
			c.JSON(statusErr.Code, gin.H{"error": statusErr.Message})
			return
		}
		c.JSON(http.StatusExpectationFailed, gin.H{"error": "gola api failed"})
		return
	}
	c.JSON(http.StatusOK, result)
}
