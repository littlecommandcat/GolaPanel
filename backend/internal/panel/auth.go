package panel

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	stateCookie   = "discord_oauth_state"
	sessionCookie = "session"
	stateTTL      = 10 * time.Minute
	sessionTTL    = 7 * 24 * time.Hour
	authorizeURL  = "https://discord.com/oauth2/authorize"
)

type User struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	GlobalName string `json:"global_name"`
	Avatar     string `json:"avatar"`
}

func (s *Server) setCookie(c *gin.Context, name, value string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	if ttl <= 0 {
		maxAge = -1
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) discordLogin(c *gin.Context) {
	state := rand.Text()
	s.setCookie(c, stateCookie, state, stateTTL)

	query := url.Values{
		"client_id":     {s.cfg.DiscordClientID},
		"redirect_uri":  {s.cfg.DiscordRedirectURL},
		"response_type": {"code"},
		"scope":         {"identify"},
		"state":         {state},
	}
	c.Redirect(http.StatusFound, authorizeURL+"?"+query.Encode())
}

func (s *Server) discordCallback(c *gin.Context) {
	expected, err := c.Cookie(stateCookie)
	s.setCookie(c, stateCookie, "", 0)
	state := c.Query("state")
	if err != nil || expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(state)) != 1 {
		c.Redirect(http.StatusFound, "/?error=invalid_state")
		return
	}
	if c.Query("error") == "access_denied" {
		c.Redirect(http.StatusFound, "/?error=access_denied")
		return
	}
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusFound, "/?error=login_failed")
		return
	}

	user, err := s.fetchDiscordUser(c.Request.Context(), code)
	if err != nil {
		log.Printf("discord login failed: %v", err)
		c.Redirect(http.StatusFound, "/?error=login_failed")
		return
	}
	token, err := signSession(s.cfg.SessionSecret, *user, time.Now().Add(sessionTTL))
	if err != nil {
		log.Printf("session creation failed: %v", err)
		c.Redirect(http.StatusFound, "/?error=login_failed")
		return
	}
	s.setCookie(c, sessionCookie, token, sessionTTL)
	c.Redirect(http.StatusFound, "/")
}

func (s *Server) logout(c *gin.Context) {
	s.setCookie(c, sessionCookie, "", 0)
	c.Status(http.StatusNoContent)
}

func (s *Server) me(c *gin.Context) {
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
	c.JSON(http.StatusOK, struct {
		*User
		IsAdmin bool `json:"is_admin"`
	}{user, s.isAdmin(user.ID)})
}

// isAdmin checks the config rather than the session, so removing an ID
// from ADMINS takes effect after a restart even for existing sessions.
func (s *Server) isAdmin(id string) bool {
	return slices.Contains(s.cfg.AdminIDs, id)
}

func (s *Server) fetchDiscordUser(ctx context.Context, code string) (*User, error) {
	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {s.cfg.DiscordRedirectURL},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.discordAPI+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(s.cfg.DiscordClientID, s.cfg.DiscordClientSecret)

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := s.doJSON(req, &token); err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}
	if token.AccessToken == "" {
		return nil, fmt.Errorf("exchange code: empty access token")
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodGet, s.discordAPI+"/users/@me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	var user User
	if err := s.doJSON(req, &user); err != nil {
		return nil, fmt.Errorf("fetch user: %w", err)
	}
	if user.ID == "" {
		return nil, fmt.Errorf("fetch user: empty user id")
	}
	return &user, nil
}

func (s *Server) doJSON(req *http.Request, target any) error {
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(target)
}
