package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Son-VA/ASonBet/backend/internal/config"
	"github.com/Son-VA/ASonBet/backend/internal/database"
	"github.com/Son-VA/ASonBet/backend/internal/game/core"
	"github.com/Son-VA/ASonBet/backend/internal/game/tothemoon"
	"github.com/Son-VA/ASonBet/backend/internal/handler"
	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/Son-VA/ASonBet/backend/internal/service"
	"github.com/Son-VA/ASonBet/backend/internal/ws"
)

func main() {
	// 1. Load environment configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create root context that cancels cleanly on Ctrl+C / SIGTERM
	appCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(appCtx, 10*time.Second)
	defer cancelStartup()

	// 2. Initialize database connections (PostgreSQL & Redis)
	pgPool, err := database.NewPostgresPool(startupCtx, cfg.DBUrl)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pgPool.Close()
	log.Println("Connected to PostgreSQL successfully")

	redisClient, err := database.NewRedisClient(startupCtx, cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer func() {
		_ = redisClient.Close()
	}()
	log.Println("Connected to Redis successfully")

	// 3. Initialize Repositories (Data Access Layer)
	userRepo := repository.NewUserRepository(pgPool)
	paymentRepo := repository.NewPaymentRepository(pgPool)

	// 4. Initialize Core Services (Business Logic Layer)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	walletService := service.NewWalletService(userRepo, paymentRepo, cfg.PaymentWebhookSecret)
	settlementService := core.NewSettlementService(userRepo)

	// 5. Initialize WebSocket Hub & To The Moon game room
	moonHub := ws.NewHub([]string{"localhost:*", "127.0.0.1:*"})
	go moonHub.Run(appCtx)

	moonRoom := tothemoon.NewRoom(
		tothemoon.NewDefaultCrashEngine(),
		tothemoon.NewDefaultBotStrategy(),
		settlementService,
		moonHub,
	)
	go moonRoom.Run(appCtx)

	// 6. Initialize Handlers & Middlewares (Presentation Layer)
	authHandler := handler.NewAuthHandler(authService, userRepo)
	walletHandler := handler.NewWalletHandler(walletService)
	moonHandler := handler.NewToTheMoonHandler(moonRoom, moonHub, userRepo)
	requireAuth := middleware.AuthMiddleware(authService)

	// 7. Register HTTP & WebSocket routes
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Public authentication routes
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	// Protected user & wallet routes
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/wallet/faucet", requireAuth(http.HandlerFunc(walletHandler.ClaimFaucet)))
	mux.Handle("POST /api/wallet/topup", requireAuth(http.HandlerFunc(walletHandler.CreateTopUp)))
	mux.HandleFunc("POST /api/wallet/webhook", walletHandler.HandleWebhook)

	// To The Moon WebSocket stream (public spectator + live feed) & protected action endpoints
	mux.HandleFunc("GET /ws/tothemoon", moonHandler.StreamWS)
	mux.Handle("POST /api/games/tothemoon/bet", requireAuth(http.HandlerFunc(moonHandler.PlaceBet)))
	mux.Handle("POST /api/games/tothemoon/cashout", requireAuth(http.HandlerFunc(moonHandler.CashOut)))

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           middleware.CORSMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Trigger graceful HTTP shutdown when appCtx cancels
	go func() {
		<-appCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("ASonBet API & WS server listening on http://localhost:%s", cfg.ServerPort)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server stopped with error: %v", err)
	}
}
