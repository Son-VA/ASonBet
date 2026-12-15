package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Son-VA/ASonBet/backend/internal/config"
	"github.com/Son-VA/ASonBet/backend/internal/database"
	"github.com/Son-VA/ASonBet/backend/internal/handler"
	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/Son-VA/ASonBet/backend/internal/service"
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

	// 3. Initialize Repositories (Data Access Layer)
	userRepo := repository.NewUserRepository(pgPool)
	paymentRepo := repository.NewPaymentRepository(pgPool)

	// 4. Initialize Services (Business Logic Layer)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	wallerService := service.NewWalletService(userRepo, paymentRepo, cfg.PaymentWebhookSecret)

	// 5. Initialize Handlers & Middlewares (Presentation Layer)
	authHandler := handler.NewAuthHandler(authService, userRepo)
	walletHandler := handler.NewWalletHandler(wallerService)
	requireAuth := middleware.AuthMiddleware(authService)

	// 6. Register HTTP routes using Go 1.22+ ServeMux
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Public authentication routes
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	// Protected routes (require valid JWT token)
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/wallet/faucet", requireAuth(http.HandlerFunc(walletHandler.ClaimFaucet)))
	mux.Handle("POST /api/wallet/topup", requireAuth(http.HandlerFunc(walletHandler.CreateTopUp)))

	// Simulated payment webhook endpoint (secured via HMAC signature)
	mux.HandleFunc("POST /api/wallet/webhook", walletHandler.HandleWebhook)

	// Wrap router with global CORS middleware
	httpHandler := middleware.CORSMiddleware(mux)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      httpHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("ASonBet API server listening on http://localhost:%s", cfg.ServerPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server stopped with error: %v", err)
	}
}
