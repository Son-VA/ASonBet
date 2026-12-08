package main

import (
	"context"
	"log"
	"time"

	"github.com/Son-VA/ASonBet/backend/internal/config"
	"github.com/Son-VA/ASonBet/backend/internal/database"
)

func main() {
	// 1. Load env config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create a setup ctx w 10s timeout for infra connections
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 2. Initialize db connections (PG & Redis)
	pgPool, err := database.NewPostgresPool(ctx, cfg.DBUrl)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSql: %v", err)
	}
	defer pgPool.Close()
	log.Println("Connected to PostgreSQL successfully")

	redisClient, err := database.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer func() {
		_ = redisClient.Close()
	}()
	log.Println("Connected to Redis successfully")

	// 3. TODO (Next steps): Initialize Repositories (Data Access Layer)
	// userRepo := repository.NewUserRepository(pgPool)

	// 4. TODO (Next steps): Initialize Services (Business Logic Layer)
	// authService := service.NewAuthService(userRepo, cfg.JWTSecret)

	// 5. TODO (Next steps): Initialize WebSocket Hub & Bot Manager
	// wsHub := ws.NewHub()

	// 6. TODO (Next steps): Initialize HTTP Handlers & Router, then start server on cfg.ServerPort
	log.Printf("ASonBet server initialized in [%s] mode on port %s", cfg.AppEnv, cfg.ServerPort)
}
