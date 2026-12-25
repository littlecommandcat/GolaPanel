package panel

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"GolaPanel/internal/config"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg          *config.ConfigStruct
	router       *gin.Engine
	client       *http.Client
	discordAPI   string
	secureCookie bool
}

func NewServer(cfg *config.ConfigStruct) *Server {
	s := &Server{
		cfg:          cfg,
		router:       gin.Default(),
		client:       &http.Client{Timeout: 10 * time.Second},
		discordAPI:   "https://discord.com/api/v10",
		secureCookie: strings.HasPrefix(cfg.DiscordRedirectURL, "https://"),
	}

	api := s.router.Group("/api")
	api.GET("/health", s.health)
	api.GET("/auth/discord/login", s.discordLogin)
	api.GET("/auth/discord/callback", s.discordCallback)
	api.GET("/auth/me", s.me)
	api.POST("/auth/logout", s.logout)

	api.GET("/status", s.requireLogin, s.status)

	dash := api.Group("/dash", s.requireLogin, s.requireAdmin)
	dash.GET("/bots", s.bots)
	dash.POST("/bots/:userId/disconnect", s.disconnectBot)
	dash.GET("/suspensions", s.suspensions)
	dash.PUT("/suspensions/:userId", s.suspendBot)
	dash.DELETE("/suspensions/:userId", s.unsuspendBot)
	return s
}

func (s *Server) Run() error {
	host := "127.0.0.1"
	if s.cfg.Host != nil {
		host = *s.cfg.Host
	}
	port := 8080
	if s.cfg.Port != nil {
		port = *s.cfg.Port
	}
	return s.router.Run(net.JoinHostPort(host, strconv.Itoa(port)))
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
