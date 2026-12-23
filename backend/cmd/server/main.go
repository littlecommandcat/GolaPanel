package main

import (
	"log"

	"GolaPanel/internal/config"
	"GolaPanel/internal/panel"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if err := panel.NewServer(cfg).Run(); err != nil {
		log.Fatal(err)
	}
}
