package panel

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var errInvalidSession = errors.New("invalid session")

type sessionClaims struct {
	User      User  `json:"user"`
	ExpiresAt int64 `json:"expires_at"`
}

func sessionMAC(secret, payload string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func signSession(secret string, user User, expiresAt time.Time) (string, error) {
	data, err := json.Marshal(sessionClaims{User: user, ExpiresAt: expiresAt.Unix()})
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(data)
	return payload + "." + base64.RawURLEncoding.EncodeToString(sessionMAC(secret, payload)), nil
}

func verifySession(secret, token string, now time.Time) (*User, error) {
	payload, signature, ok := strings.Cut(token, ".")
	if !ok {
		return nil, errInvalidSession
	}
	mac, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(mac, sessionMAC(secret, payload)) {
		return nil, errInvalidSession
	}
	data, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, errInvalidSession
	}
	var claims sessionClaims
	if err := json.Unmarshal(data, &claims); err != nil || now.Unix() >= claims.ExpiresAt {
		return nil, errInvalidSession
	}
	return &claims.User, nil
}
