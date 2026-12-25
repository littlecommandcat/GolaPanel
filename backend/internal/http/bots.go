package http

import (
	"context"

	"GolaPanel/internal/config"
)

type BotSession struct {
	SessionID string `json:"sessionId"`
	Connected bool   `json:"connected"`
	Players   int    `json:"players"`
	Resuming  bool   `json:"resuming"`
	Timeout   int    `json:"timeout"`
}

type Bot struct {
	UserID    string       `json:"userId"`
	Name      string       `json:"name"`
	Avatar    string       `json:"avatar"`
	Suspended bool         `json:"suspended"`
	Sessions  []BotSession `json:"sessions"`
}

func GetBots(ctx context.Context, cfg *config.ConfigStruct) ([]Bot, error) {
	bots := make([]Bot, 0)
	if err := getJSON(ctx, getAPI(cfg)+"/bots", cfg.GolalinkAdminKey, &bots); err != nil {
		return nil, err
	}

	ids := make([]string, len(bots))
	for i, bot := range bots {
		ids[i] = bot.UserID
	}
	for i, p := range getProfiles(ctx, cfg.DiscordBotToken, ids) {
		bots[i].Name = p.name
		bots[i].Avatar = p.avatar
	}
	return bots, nil
}
