package app

import (
	"net/http"

	"github.com/Son-VA/ASonBet/backend/internal/handler"
)

// Handlers : Group all HTTP handlers required by the API router.
type Handlers struct {
	Auth      *handler.AuthHandler
	Wallet    *handler.WalletHandler
	ToTheMoon *handler.ToTheMoonHandler
	Mines     *handler.MinesHandler
}

// NewRouter : Register all API endpoints and apply auth middleware to protected routes.
func NewRouter(h Handlers, requireAuth func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	// 1. System
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// 2. Auth (verify paths/method names against your old main.go)
	mux.HandleFunc("POST /api/auth/register", h.Auth.Register)
	mux.HandleFunc("POST /api/auth/login", h.Auth.Login)
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(h.Auth.Me)))

	// 3. Wallet (verify paths/method names against your old main.go)
	mux.Handle("POST /api/wallet/faucet", requireAuth(http.HandlerFunc(h.Wallet.ClaimFaucet)))
	mux.Handle("POST /api/wallet/topup", requireAuth(http.HandlerFunc(h.Wallet.CreateTopUp)))
	mux.HandleFunc("POST /api/wallet/webhook", h.Wallet.HandleWebhook)

	// 4. To The Moon (verify paths/method names against your old main.go)
	mux.HandleFunc("GET /ws/tothemoon", h.ToTheMoon.StreamWS)
	mux.Handle("POST /api/games/tothemoon/bet", requireAuth(http.HandlerFunc(h.ToTheMoon.PlaceBet)))
	mux.Handle("POST /api/games/tothemoon/cashout", requireAuth(http.HandlerFunc(h.ToTheMoon.CashOut)))

	// 5. Mines (modes are public; gameplay endpoints require JWT)
	mux.HandleFunc("GET /api/games/mines/modes", h.Mines.GetModes)
	mux.Handle("GET /api/games/mines/state", requireAuth(http.HandlerFunc(h.Mines.GetState)))
	mux.Handle("POST /api/games/mines/start", requireAuth(http.HandlerFunc(h.Mines.StartGame)))
	mux.Handle("POST /api/games/mines/reveal", requireAuth(http.HandlerFunc(h.Mines.RevealTile)))
	mux.Handle("POST /api/games/mines/cashout", requireAuth(http.HandlerFunc(h.Mines.CashOut)))

	return mux
}
