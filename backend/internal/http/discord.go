package http

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	discordAPI = "https://discord.com/api/v10"
	discordCDN = "https://cdn.discordapp.com"
	profileTTL = 10 * time.Minute
)

type profile struct {
	name      string
	avatar    string
	expiresAt time.Time
}

var profiles sync.Map

func getProfile(ctx context.Context, token, id string) (profile, error) {
	if cached, ok := profiles.Load(id); ok {
		if p := cached.(profile); time.Now().Before(p.expiresAt) {
			return p, nil
		}
	}

	var user struct {
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Avatar     string `json:"avatar"`
	}
	if err := getJSON(ctx, discordAPI+"/users/"+url.PathEscape(id), "Bot "+token, &user); err != nil {
		return profile{}, fmt.Errorf("fetch discord user %s: %w", id, err)
	}

	p := profile{
		name:      user.GlobalName,
		avatar:    defaultAvatar(id),
		expiresAt: time.Now().Add(profileTTL),
	}
	if p.name == "" {
		p.name = user.Username
	}
	if user.Avatar != "" {
		p.avatar = fmt.Sprintf("%s/avatars/%s/%s.png?size=128", discordCDN, id, user.Avatar)
	}
	profiles.Store(id, p)
	return p, nil
}

func getProfiles(ctx context.Context, token string, ids []string) []profile {
	result := make([]profile, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() {
			p, err := getProfile(ctx, token, id)
			if err != nil {
				log.Print(err)
				p = profile{name: id, avatar: defaultAvatar(id)}
			}
			result[i] = p
		})
	}
	wg.Wait()
	return result
}

func defaultAvatar(id string) string {
	n, _ := strconv.ParseUint(id, 10, 64)
	return fmt.Sprintf("%s/embed/avatars/%d.png", discordCDN, (n>>22)%6)
}
