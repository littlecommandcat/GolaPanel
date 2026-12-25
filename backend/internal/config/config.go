package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type ConfigStruct struct {
	Port *int
	Host *string

	DiscordBotToken     string
	DiscordClientID     string
	DiscordClientSecret string
	DiscordRedirectURL  string
	SessionSecret       string
	AdminIDs            []string
	GolalinkURL         string
	GolalinkAdminKey    string
	GolalinkPassword    string
}

func createSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func LoadConfig() (*ConfigStruct, error) {
	_ = godotenv.Load()

	var cfg ConfigStruct
	if host := strings.TrimSpace(os.Getenv("HOST")); host != "" {
		cfg.Host = &host
	}
	if raw := strings.TrimSpace(os.Getenv("PORT")); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port <= 0 || port > 65535 {
			return nil, fmt.Errorf("invalid PORT %q", raw)
		}
		cfg.Port = &port
	}

	required := []struct {
		name   string
		target *string
	}{
		{"DISCORD_BOT_TOKEN", &cfg.DiscordBotToken},
		{"DISCORD_CLIENT_ID", &cfg.DiscordClientID},
		{"DISCORD_CLIENT_SECRET", &cfg.DiscordClientSecret},
		{"DISCORD_REDIRECT_URL", &cfg.DiscordRedirectURL},
		{"GOLALINK_URL", &cfg.GolalinkURL},
		{"GOLALINK_ADMIN_KEY", &cfg.GolalinkAdminKey},
	}
	var missing []string
	for _, item := range required {
		*item.target = strings.TrimSpace(os.Getenv(item.name))
		if *item.target == "" {
			missing = append(missing, item.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	if !strings.HasPrefix(cfg.GolalinkURL, "http") || !strings.HasSuffix(strings.TrimRight(cfg.GolalinkURL, "/"), "v4") {
		return nil, fmt.Errorf("GOLALINK_URL must start as http/https end as /v4")
	}
	if cfg.GolalinkAdminKey == "" {
		return nil, fmt.Errorf("GOLALINK_ADMIN_KEY couldn't be empty")
	}
	cfg.GolalinkPassword = strings.TrimSpace(os.Getenv("GOLALINK_PASSWORD"))
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		sessionSecret, err := createSecret()
		if err != nil {
			return nil, fmt.Errorf("SESSION_SECRET generation failed")
		}
		cfg.SessionSecret = sessionSecret
	} else {
		cfg.SessionSecret = sessionSecret
	}
	if len(cfg.SessionSecret) < 32 {
		return nil, fmt.Errorf("SESSION_SECRET must be at least 32 characters")
	}
	admins, err := parseAdmins(os.Getenv("ADMINS"))
	if err != nil {
		return nil, err
	}
	cfg.AdminIDs = admins
	return &cfg, nil
}

func parseAdmins(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var values []json.Number
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, fmt.Errorf(`invalid ADMINS, expected a JSON array like ["123","456"]: %w`, err)
	}
	ids := make([]string, 0, len(values))
	for _, value := range values {
		id := value.String()
		if _, err := strconv.ParseUint(id, 10, 64); err != nil {
			return nil, fmt.Errorf("invalid Discord ID %q in ADMINS", id)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
