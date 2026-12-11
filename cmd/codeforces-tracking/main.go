package main

import (
	"log"
	"time"

	"cfvgtuai/internal/app"
	"cfvgtuai/internal/config"
)

func main() {
	startedAt := time.Now()
	cfg, err := config.Load("configs/config.json")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	app.Run(cfg, startedAt)
}
