package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/Son-VA/ASonBet/backend/internal/config"
	"github.com/Son-VA/ASonBet/backend/internal/database"
	"github.com/Son-VA/ASonBet/backend/internal/game/core"
	"github.com/Son-VA/ASonBet/backend/internal/game/mines"
	"github.com/Son-VA/ASonBet/backend/internal/game/tothemoon"
	"github.com/Son-VA/ASonBet/backend/internal/handler"
	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/Son-VA/ASonBet/backend/internal/service"
	"github.com/Son-VA/ASonBet/backend/internal/ws"
)

// Run : Wire dependencies, start background game loops, and serve HTTP with graceful shutdown.
func Run(parentCtx context.Context, cfg *config.Config) error {
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	// 1. Infrastructure
	pgPool, err := database.NewPostgresPool(ctx, cfg.DBUrl)
	if err != nil {
		return fmt.Errorf("connect postgres failed: %w", err)
	}
	defer pgPool.Close()

	redisClient, err := database.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		return fmt.Errorf("connect redis failed: %w", err)
	}
	defer func() {
		if closeErr := redisClient.Close(); closeErr != nil {
			log.Printf("close redis failed: %v", closeErr)
		}
	}()

	// 2. Repositories
	userRepo := repository.NewUserRepository(pgPool)
	paymentRepo := repository.NewPaymentRepository(pgPool)

	// 3. Core Services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	walletService := service.NewWalletService(userRepo, paymentRepo, cfg.PaymentWebhookSecret)
	settlementService := core.NewSettlementService(userRepo)

	// 4. Game Engines & Rooms
	moonHub := ws.NewHub([]string{"localhost:*", "127.0.0.1:*"})
	moonEngine := tothemoon.NewDefaultCrashEngine()
	moonBotStrategy := tothemoon.NewDefaultBotStrategy()
	moonRoom := tothemoon.NewRoom(moonEngine, moonBotStrategy, settlementService, moonHub)

	minesEngine := mines.NewDefaultEngine()
	minesService := mines.NewService(minesEngine, settlementService, redisClient)

	// 5. Handlers & Router
	handlers := Handlers{
		Auth:      handler.NewAuthHandler(authService, userRepo),
		Wallet:    handler.NewWalletHandler(walletService),
		ToTheMoon: handler.NewToTheMoonHandler(moonRoom, moonHub, userRepo),
		Mines:     handler.NewMinesHandler(minesService),
	}

	requireAuth := middleware.AuthMiddleware(authService)
	mux := NewRouter(handlers, requireAuth)

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           middleware.CORSMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 6. Background workers (tracked so DB/Redis close only after they stop)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		moonHub.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		moonRoom.Run(ctx)
	}()

	// 7. Serve HTTP until fatal error or OS interrupt signal
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("ASonBet API & WS server listening on http://localhost:%s", cfg.ServerPort)
		if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			serverErr <- serveErr
		}
		close(serverErr)
	}()

	select {
	case serveErr := <-serverErr:
		cancel()
		wg.Wait()
		return serveErr
	case <-ctx.Done():
		log.Println("shutting down ASonBet server...")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	shutdownErr := server.Shutdown(shutdownCtx)
	cancel()
	wg.Wait()
	return shutdownErr
}
