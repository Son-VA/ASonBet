package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Son-VA/ASonBet/backend/internal/app"
	"github.com/Son-VA/ASonBet/backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		log.Fatalf("server exited with error: %v", err)
	}
}
