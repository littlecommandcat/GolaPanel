package http

import (
	"context"
	"net/http"

	"GolaPanel/internal/config"
)

type Suspension struct {
	UserID    string `json:"userId"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Reason    string `json:"reason"`
	CreatedAt int64  `json:"createdAt"`
	Until     *int64 `json:"until"`
}

type SuspendOptions struct {
	DurationSeconds int64  `json:"durationSeconds"`
	Reason          string `json:"reason"`
}

func SuspendBot(ctx context.Context, cfg *config.ConfigStruct, userID string, options SuspendOptions) error {
	return doJSON(ctx, http.MethodPut, getAPI(cfg)+"/suspensions/"+userID, cfg.GolalinkAdminKey, options, nil)
}

func UnsuspendBot(ctx context.Context, cfg *config.ConfigStruct, userID string) error {
	return doJSON(ctx, http.MethodDelete, getAPI(cfg)+"/suspensions/"+userID, cfg.GolalinkAdminKey, nil, nil)
}

func GetSuspensions(ctx context.Context, cfg *config.ConfigStruct) ([]Suspension, error) {
	suspensions := make([]Suspension, 0)
	if err := getJSON(ctx, getAPI(cfg)+"/suspensions", cfg.GolalinkAdminKey, &suspensions); err != nil {
		return nil, err
	}

	ids := make([]string, len(suspensions))
	for i, suspension := range suspensions {
		ids[i] = suspension.UserID
	}
	for i, p := range getProfiles(ctx, cfg.DiscordBotToken, ids) {
		suspensions[i].Name = p.name
		suspensions[i].Avatar = p.avatar
	}
	return suspensions, nil
}
