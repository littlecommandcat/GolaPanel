package http

import (
	"context"

	"GolaPanel/internal/config"
)

type Stats struct {
	Players        int         `json:"players"`
	PlayingPlayers int         `json:"playingPlayers"`
	Uptime         int64       `json:"uptime"`
	Memory         MemoryStats `json:"memory"`
	CPU            CPUStats    `json:"cpu"`
}

type MemoryStats struct {
	Free       uint64 `json:"free"`
	Used       uint64 `json:"used"`
	Allocated  uint64 `json:"allocated"`
	Reservable uint64 `json:"reservable"`
}

type CPUStats struct {
	Cores        int     `json:"cores"`
	SystemLoad   float64 `json:"systemLoad"`
	LavalinkLoad float64 `json:"lavalinkLoad"`
}

func GetStats(ctx context.Context, cfg *config.ConfigStruct) (*Stats, error) {
	var stats Stats
	if err := getJSON(ctx, getBaseAPI(cfg)+"/stats", cfg.GolalinkPassword, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}
