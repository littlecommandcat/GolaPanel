package http

import (
	"context"
	"errors"
	"net/http"

	"GolaPanel/internal/config"
)

type Disconnection struct {
	UserID               string `json:"userId"`
	DisconnectedSessions int    `json:"disconnectedSessions"`
}

func DisconnectBot(ctx context.Context, cfg *config.ConfigStruct, userID string) (*Disconnection, error) {
	var result Disconnection
	err := doJSON(ctx, http.MethodPost, getAPI(cfg)+"/bots/"+userID+"/disconnect", cfg.GolalinkAdminKey, nil, &result)
	if err != nil {
		var statusErr *StatusError
		if errors.As(err, &statusErr) && statusErr.Code == http.StatusNotFound && statusErr.Message == "" {
			statusErr.Message = "bot is not connected"
		}
		return nil, err
	}
	return &result, nil
}
